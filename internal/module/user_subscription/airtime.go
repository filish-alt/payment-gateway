package usersubscription

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/airtime"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/dongri/phonenumber"
	"github.com/google/uuid"
	"github.com/joomcode/errorx"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (s *userSubscription) AirtimeDataSync(ctx context.Context,
	req airtime.Envelope) error {
	//check if it is subscription or unsubscription
	switch req.Body.SyncOrderRelation.UpdateType {
	case 1:
		//subscription
		return s.AirtimeSubscribe(ctx, req)
	case 2:
		//unsubscription
		return s.AirtimeUnsubscribe(ctx, req)
	}

	return fmt.Errorf("not implemented")
}
func (s *userSubscription) AirtimeSubscribe(ctx context.Context,
	req airtime.Envelope) error {
	pr, err := s.pricePersistence.GetPriceByID(ctx, dto.GetPriceParams{
		ServiceID: req.Body.SyncOrderRelation.ServiceID,
	})
	if err != nil {
		return err
	}

	cu := dto.Customer{}
	cu.MerchantID = pr.Product.MerchantID

	switch req.Body.SyncOrderRelation.UserID.Type {
	case 0:
		phoneNum := phonenumber.Parse(req.Body.SyncOrderRelation.UserID.ID, "ET")
		if phoneNum == "" {
			return errors.ErrInvalidUserInput.New("Please provide a valid phone number")
		}

		cu.PhoneNumber = phoneNum
	case 11:
		cu.Email = req.Body.SyncOrderRelation.UserID.ID
	}

	cust, err := s.customerPersistence.CreateCustomer(ctx, cu)
	if err != nil {
		return err
	}
	//check if there is existing subscripition
	activeUs, exist, err := s.userSubscriptionPersistence.CheckIfCustomerHaveActiveSubscription(ctx, cust.ID)
	if err != nil {
		return err
	}

	if exist {
		err := errors.ErrBadRequest.New("you have active subscription")
		s.logger.Error(ctx, "Already have subscription",
			zap.Any("customer-id", cu.ID), zap.Error(err))

		sms := dto.Message{
			To: cu.PhoneNumber,
			Body: fmt.Sprintf(`Sorry, you have already subscribed for %v.
			 To subscribe other plan, please unsubscribe first.
			`, activeUs.Price.Name),
			SmsType: "Unicode",
		}
		if err := s.sms.Send(ctx, sms); err != nil {
			s.logger.Error(ctx, "failed to send sms", zap.Error(err))
		}

		return err
	}

	exists, err := s.userSubscriptionPersistence.CheckIfCustomerHaveInProcessSubscriptions(ctx, cu.ID)
	if err != nil {
		return err
	}

	if exists {
		err := errors.ErrBadRequest.New("you have a subscription in progress")
		s.logger.Error(ctx, "userSubscription is on process",
			zap.Any("customer-id", cu.ID), zap.Error(err))

		sms := dto.Message{
			To: cu.PhoneNumber,
			Body: `Sorry, you have subscription in process.
			 To subscribe other plan, please unsubscribe first.
			`,
			SmsType: "Unicode",
		}
		if err := s.sms.Send(ctx, sms); err != nil {
			s.logger.Error(ctx, "failed to send sms", zap.Error(err))
		}

		return err
	}

	merchant, err := s.merchantPersistence.GetMerchantByID(ctx, pr.Product.MerchantID)
	if err != nil {
		return err
	}

	us, err := s.userSubscriptionPersistence.CreateUserSubscription(ctx,
		dto.CreateUserSubscription{
			Customer:     *cust,
			PriceID:      pr.ID,
			ThirdPartyID: uuid.NewString(),
			ReturnURL:    merchant.ReturnURL,
			CallBackURL:  merchant.CallbackURL,
		})
	if err != nil {
		return err
	}

	us.Price = *pr

	return s.AirtimeFirstPaymentInitiator(ctx, *us)
}
func (s *userSubscription) AirtimeUnsubscribe(ctx context.Context, req airtime.Envelope) error {
	pr, err := s.pricePersistence.GetPriceByID(ctx, dto.GetPriceParams{
		ServiceID: req.Body.SyncOrderRelation.ServiceID,
	})
	if err != nil {
		return err
	}

	cu, err := s.customerPersistence.GetCustomerByPhoneNum(ctx,
		req.Body.SyncOrderRelation.UserID.ID,
		pr.Product.MerchantID)
	if err != nil {
		return err
	}

	us, err := s.userSubscriptionPersistence.GetUserSubscriptionByStatus(ctx,
		dto.GetUserSubscriptionsStatus{
			CustomerID: cu.ID,
			PriceID:    pr.ID,
		})
	if err != nil {
		if errorx.IsOfType(err, errors.ErrNoRecordFound) {
			sms := dto.Message{
				To: cu.PhoneNumber,
				Body: fmt.Sprintf(`Dear Customer, 
				you do not have subscription on %v. Thank You!`, pr.Name),
				SmsType: "Unicode",
			}
			if err := s.sms.Send(ctx, sms); err != nil {
				s.logger.Error(ctx, "failed to send sms",
					zap.Error(err), zap.Any("sms", sms))
			}
		}

		return err
	}
	// haveUSPM := true
	uspm, err := s.userSubscriptionPersistence.GetUserSubscriptionMethodByUserSubIDandStatus(ctx,
		dto.GetusersubscriptionMethodsParams{
			UserSubscriptionID: us.ID,
			Status:             constant.StatusActive,
		})
	if err != nil {
		if errorx.IsOfType(err, errors.ErrNoRecordFound) {
			s.logger.Info(ctx, "User Subscription Method not found", zap.Error(err))
		} else {
			return err
		}
	} else {
		if _, err := s.userSubscriptionPersistence.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:            uspm.ID,
				Status:        constant.StatusCanceled,
				FailureReason: &req.Body.SyncOrderRelation.Text,
			}); err != nil {
			return err
		}
	}

	if pr.ImmediateCancelRequire == constant.StatusBoolNO &&
		us.Status == constant.StatusActive {
		_, err = s.userSubscriptionPersistence.UpdateUserSubscription(ctx,
			dto.UserSubscription{
				ID:                us.ID,
				CancelAtPeriodEnd: constant.StatusBoolYes,
				CancelledAt:       time.Now(),
				CancellationDetail: dto.FeedBack{
					Feedback: req.Body.SyncOrderRelation.Text,
					Reason:   "User Unsubscribed",
				},
			})
		if err != nil {
			return err
		}
	} else {
		_, err = s.userSubscriptionPersistence.UpdateUserSubscription(ctx, dto.UserSubscription{
			ID:          us.ID,
			Status:      constant.StatusCanceled,
			CancelledAt: time.Now(),
			CancellationDetail: dto.FeedBack{
				Feedback: req.Body.SyncOrderRelation.Text,
				Reason:   "User Unsubscribed",
			},
		})
		if err != nil {
			return err
		}

		cbs := s.TranslateSubscriptionStatus(us)
		if err := s.HandleAirtimeCallback(ctx, dto.CreateCallbackParams{
			URL:                us.CallBackURL,
			Method:             constant.MethodPost,
			PaymentType:        constant.PaymentTypeCancel,
			Status:             constant.StatusProcessing,
			CallBackAction:     cbs.Type,
			Source:             cbs.Source,
			MerchantID:         us.Customer.MerchantID,
			UserSubscriptionID: us.ID,
			PaymentProvider:    constant.Airtime,
			Locked:             constant.StatusBoolNO,
		}); err != nil {
			return err
		}
	}

	sms := dto.Message{
		To: cu.PhoneNumber,
		Body: fmt.Sprintf(`Dear Customer, you have successfully unsubscribed from %s.
		 No more service will be delivered via our portal. Thank You!`, pr.Name),
		SmsType: "Unicode",
	}

	return s.sms.Send(ctx, sms)
}
func (s *userSubscription) AirtimeFirstPaymentInitiator(ctx context.Context,
	us dto.UserSubscription) error {
	merchant, err := s.merchantPersistence.GetMerchantByID(ctx,
		us.Customer.MerchantID)
	if err != nil {
		return err
	}

	pr, err := s.pricePersistence.GetPriceByID(ctx, dto.GetPriceParams{
		ID:         us.Price.ID,
		ServiceID:  "",
		MerchantID: merchant.ID,
	})
	if err != nil {
		return err
	}

	paymentMethod, err := s.paymentMethodPersistence.GetPaymentMethodByDetail(ctx,
		constant.Airtime)
	if err != nil {
		return err
	}

	custom := false

	paymentProviderConfig, ok, err := s.paymentProvider.CheckPaymentProvider(ctx,
		dto.CheckMerchantProviderConfig{
			MerchantID:        merchant.ID,
			PaymentMethodID:   paymentMethod.ID,
			PaymentMethodName: paymentMethod.Name,
		})
	if err != nil {
		return err
	}

	providerConfig := &s.airtimeConfig
	if ok {
		providerConfig, ok = paymentProviderConfig.Config.(*state.AirtimeConfig)
		if !ok {
			err := errors.ErrBadRequest.New(
				"invalid payment provider configuration")
			s.logger.Error(ctx,
				"invalid payment provider configuration",
				zap.String("payment_method", string(constant.Telebirr)),
				zap.String("merchant_id", us.Customer.MerchantID.String()),
				zap.Error(err),
			)

			return err
		}

		custom = true
	}

	if err := s.checkServiceHealth(ctx, providerConfig.SDPChargeURL); err != nil {
		return err
	}

	uspm, err := s.userSubscriptionPersistence.CreateUserSubscriptionPaymentMethod(ctx,
		dto.CreateUserSubscriptionMethodsParams{
			UserSubscriptionID: us.ID,
			PaymentMethodID:    paymentMethod.ID,
			Status:             constant.StatusProcessing,
		})
	if err != nil {
		return err
	}

	config, err := s.config.GetConfig(ctx)
	if err != nil {
		return err
	}

	serviceFee := config.ServiceFee
	if !merchant.ServiceFee.IsZero() {
		serviceFee = merchant.ServiceFee
	}

	surCharge := decimal.Zero
	if us.Price.SurchargeMerchant == constant.StatusBoolNO {
		surCharge = us.Price.Amount.Mul(
			serviceFee.Div(decimal.NewFromInt(100)),
		)
	}

	wallet, err := s.wallet.GetPrimaryWalletByMerchantID(ctx, us.Customer.MerchantID)
	if err != nil {
		return err
	}

	// Generate unique bill reference
	ref, err := utils.GenerateHash(uuid.NewString()+uspm.ID.String()+time.Now().String(), 8)
	if err != nil {
		s.logger.Error(ctx, "failed to generate payment reference", zap.Error(err))
		return errors.ErrInternalServerError.Wrap(err, "failed to generate payment reference")
	}

	paymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx,
		dto.CreatePaymentIntent{
			ThirdPartyPaymentID:      us.ThirdPartyID,
			UserSubscriptionMethodID: uspm.ID,
			PaymentType:              constant.PaymentTypeRecurring,
			Amount:                   us.Price.Amount.Add(surCharge),
			CallBackURL:              us.CallBackURL,
			ReturnURL:                us.ReturnURL,
			CurrencyID:               us.Price.CurrencyID,
			Status:                   constant.StatusProcessing,
			CustomerID:               us.Customer.ID,
			SplitBill:                constant.StatusBoolNO,
			Extra:                    us.Extra,
			MerchantID:               us.Customer.MerchantID,
			Description:              us.Price.Description,
			ProviderCut:              decimal.NewFromInt(providerConfig.RecurringCut),
			ConfigVersion:            config.Version,
			WalletID:                 wallet.ID,
			BillRefNO:                ref,
		})
	if err != nil {
		return err
	}

	sc := dto.SubscriptionPaymentConfirmation{
		Payment:                *paymentIntent,
		PaymentMethodName:      constant.Airtime,
		PaymentProviderAccount: s.accountingParams.AirtimeCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}

	if custom {
		account, _, err := s.accounting.GetAccount(ctx, paymentIntent.MerchantID, "")
		if err != nil {
			return err
		}

		sc.MerchantProviderAccount = account.AirtimeAccountIn
	}

	cust, err := s.customerPersistence.GetCustomerByID(ctx, us.Customer.ID)
	if err != nil {
		return err
	}

	MSISDN := cust.PhoneNumber
	if MSISDN == "" {
		MSISDN = cust.Email
	}
	if _, errA := s.airtimeplatform.AirtimeChargeRequest(ctx, //nolint:all
		airtime.ChargeRequestparam{
			ServiceID:        pr.ServiceID,
			MSISDN:           MSISDN,
			Currency:         pr.Currency.Code,
			Amount:           pr.Amount,
			AcknowledgmentID: us.ThirdPartyID,
		}, providerConfig); errA != nil {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = errA.Error()

		exist, err := s.userSubscriptionPersistence.CheckExistedUSPMToday(ctx, us.ID)
		if err != nil {
			return err
		}

		if !exist {
			sms := dto.Message{
				To: us.Customer.PhoneNumber,
				Body: fmt.Sprintf(`Dear Customer, your payment is not successful for %s`,
					pr.Name),
				SmsType: "Unicode",
			}
			if errorx.Cast(errA).Message() == constant.NoBalance {
				sms.Body = fmt.Sprintf(`Dear customer Your balance is insufficient to subscribe the 
					service %v, when you recharge the balance, we will notify 
					your subscription information.`, pr.Name)
			}

			err = s.sms.Send(ctx, sms)
			if err != nil {
				s.logger.Error(ctx, "failed to send sms", zap.Error(err))
			}
		}
	}

	sc.UniqueRefNo = uuid.NewString()

	if _, err = s.ConfirmUserSubscriptionPaymentCallBack(ctx, sc, providerConfig, custom); err != nil {
		return err
	}

	effectiveTime, err := utils.EATTime()
	if err != nil {
		return errors.ErrInternalServerError.New("failed to get effective time")
	}

	if sc.PaymentSucceeded == constant.StatusBoolYes {
		sms := dto.Message{
			To: us.Customer.PhoneNumber,
			Body: fmt.Sprintf(`Dear Customer, you have successfully subscribed to %s, 
		effective from %s. The price of the service will be %s birr.
		`,
				pr.Name, effectiveTime, pr.Amount),
			SmsType: "Unicode",
		}
		if err = s.sms.Send(ctx, sms); err != nil {
			s.logger.Error(ctx, "failed to send sms", zap.Error(err))
		}
	}

	return nil
}
func (s *userSubscription) AirtimeRecurringFirstPayment(ctx context.Context) {
	us, err := s.userSubscriptionPersistence.GetUserSubscriptionsWithStatusPending(ctx)
	if err != nil {
		s.logger.Error(ctx, "failed to get user subscriptions with status pending", zap.Error(err))
		return
	}

	for i := range us {
		err := s.AirtimeFirstPaymentInitiator(ctx, us[i])
		if err != nil {
			s.logger.Warn(ctx, "Airtime first time recurring failed", zap.Error(err))
		}
	}
}

func (s *userSubscription) InitiateRecurringPaymentsWithAirtime(
	ctx context.Context,
	us dto.UserSubscription,
	paymentIntent dto.PaymentIntent,
	config *state.AirtimeConfig,
	custom bool,
	logger logit.Logger,
) {
	// initiate payment with airtime
	sc := dto.SubscriptionPaymentConfirmation{
		Payment:                paymentIntent,
		PaymentMethodName:      constant.Airtime,
		PaymentProviderAccount: s.accountingParams.AirtimeCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}

	MSISDN := us.Customer.PhoneNumber
	if MSISDN == "" {
		MSISDN = us.Customer.Email
	}

	price, err := s.pricePersistence.GetPriceByID(ctx, dto.GetPriceParams{
		ID:         us.Price.ID,
		MerchantID: us.Customer.MerchantID,
	})
	if err != nil {
		return
	}

	if _, err := s.airtimeplatform.AirtimeChargeRequest(ctx,
		airtime.ChargeRequestparam{
			ServiceID:        price.ServiceID,
			MSISDN:           MSISDN,
			Currency:         price.Currency.Code,
			Amount:           us.Price.Amount,
			AcknowledgmentID: us.ThirdPartyID,
		}, config); err != nil {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = err.Error()
	}

	sc.UniqueRefNo = uuid.NewString()

	if custom {
		account, _, err := s.accounting.GetAccount(ctx, paymentIntent.MerchantID, "")
		if err != nil {
			logger.Error(ctx, "failed to get account", zap.Error(err))
			return
		}

		sc.MerchantProviderAccount = account.AirtimeAccountIn
	}

	if _, err := s.ConfirmUserSubscriptionPaymentCallBack(ctx, sc, config, custom); err != nil {
		s.logger.Error(ctx, "failed to confirm user subscription payment callback", zap.Error(err))
		return
	}
}

func (s *userSubscription) HandleAirtimeCallback(ctx context.Context, callback dto.CreateCallbackParams) error {
	if err := callback.Validate(nil); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		s.logger.Error(ctx, "invalid input", zap.Error(err))

		return err
	}

	cb, err := s.callBack.AddCallBack(ctx, callback)
	if err != nil {
		return err
	}

	// publish callback id
	_, err = s.pubsub.SendMessage(ctx, dto.PubSubEvent{
		Type: string(constant.PubSubCallbackNotify),
		Data: []byte(cb.ID.String()),
	})
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "Error while writing to redis server")
		s.logger.Error(ctx, "Error while writing to redis server",
			zap.Error(err),
			zap.String("channel", string(constant.PubSubCallbackNotify)),
			zap.String("callback-id", cb.ID.String()))

		return err
	}

	return nil
}
