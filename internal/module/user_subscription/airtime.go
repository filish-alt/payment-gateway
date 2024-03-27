package usersubscription

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/airtime"
	"paymentgateway/internal/constant/state"
	"time"

	"github.com/dongri/phonenumber"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (s *userSubscription) AirtimeDataSync(ctx context.Context,
	req airtime.Envelope) error {
	//check if it is subscription or unsubscription
	if req.Body.SyncOrderRelation.UpdateType == 1 {
		//subscription
		return s.AirtimeSubscribe(ctx, req)
	} else if req.Body.SyncOrderRelation.UpdateType == 2 {
		//unsubscription
		return s.AirtimeUnsubscribe(ctx, req)
	}
	return fmt.Errorf("not implemented")
}
func (s *userSubscription) AirtimeSubscribe(ctx context.Context,
	req airtime.Envelope) error {
	pr, err := s.pricePersistance.GetPriceByID(ctx, dto.GetPriceParams{
		ServiceID: req.Body.SyncOrderRelation.ServiceID,
	})
	if err != nil {
		return err
	}
	cu := dto.Customer{}
	cu.MerchantID = pr.Product.MerchantID
	if req.Body.SyncOrderRelation.UserID.Type == 0 {
		phoneNum := phonenumber.Parse(req.Body.SyncOrderRelation.UserID.ID, "ET")
		if phoneNum == "" {
			return errors.ErrInvalidUserInput.New("Please provide a valid phone number")
		}
		cu.PhoneNumber = phoneNum
	} else if req.Body.SyncOrderRelation.UserID.Type == 11 {
		cu.Email = req.Body.SyncOrderRelation.UserID.ID
	}
	cust, err := s.customerPersistance.CreateCustomer(ctx, cu)
	if err != nil {
		return err
	}
	merchant, err := s.merchantPersistance.GetMerchantByID(ctx, pr.Product.MerchantID)
	if err != nil {
		return err
	}
	us, err := s.userSubscriptionPersistance.CreateUserSubscription(ctx,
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
	paymentMethod, err := s.paymentMethodPersistance.GetPaymentMethodByDetail(ctx, constant.Airtime)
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

	uspm, err := s.userSubscriptionPersistance.CreateUserSubscriptionPaymentMethod(ctx,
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
		account, err := s.accounting.GetAccount(ctx, paymentIntent.MerchantID)
		if err != nil {
			return err
		}
		sc.MerchantProviderAccount = account.AirtimeAccountIn
	}

	MSISDN := cu.PhoneNumber
	if MSISDN == "" {
		MSISDN = cust.Email
	}

	res, err := s.airtimeplatform.AirtimeChargeRequest(ctx,
		airtime.ChargeRequestparam{
			ServiceID:        pr.ServiceID,
			MSISDN:           MSISDN,
			Currency:         pr.Currency.Code,
			Amount:           pr.Amount,
			AcknowledgmentID: us.ThirdPartyID,
		}, providerConfig)
	if err != nil {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = err.Error()
		sms := dto.Message{
			To: us.Customer.PhoneNumber,
			Text: fmt.Sprintf(`Dear Customer, your payment is not successful for %s`,
				pr.Name),
			Description: constant.AIRTIMEFailedPaymentSMS,
		}
		err = s.sms.Send(ctx, sms, nil)
		if err != nil {
			s.logger.Warn(ctx, "failed to send sms", zap.Error(err))
		}
	}

	fmt.Println("response body", res)
	sc.UniqueRefNo = uuid.NewString()

	if _, err = s.ConfirmUserSubscriptionPaymentCallBack(ctx, sc); err != nil {
		return err
	}
	sms := dto.Message{
		To: us.Customer.PhoneNumber,
		Text: fmt.Sprintf(`Dear Customer, you have successfully subscribed to %s, 
		effective from %s. The price of the service will be %s birr`,
			pr.Name, us.TrialStart, pr.Amount),
		Description: constant.AIRTIMEFirstPaymentSMSNotification,
	}
	//nolint:all
	if err := s.sms.Send(ctx, sms, nil); err != nil {
		s.logger.Warn(ctx, "failed to send sms", zap.Error(err))
	}
	return nil
}
func (s *userSubscription) AirtimeUnsubscribe(ctx context.Context, req airtime.Envelope) error {
	pr, err := s.pricePersistance.GetPriceByID(ctx, dto.GetPriceParams{
		ServiceID: req.Body.SyncOrderRelation.ServiceID,
	})
	if err != nil {
		return err
	}
	cu, err := s.customerPersistance.GetCustomerByPhoneNum(ctx, req.Body.SyncOrderRelation.UserID.ID,
		pr.Product.MerchantID)
	if err != nil {
		return err
	}
	us, ok, err := s.userSubscriptionPersistance.CheckIfCustomerHaveSubscription(ctx,
		dto.GetUserSubscriptionByCustomerIDandProductIDParams{
			CustomerID: cu.ID,
			ProductID:  pr.ProductID,
			PriceID:    pr.ID,
		})
	if err != nil {
		return err
	}
	if !ok {
		return errors.ErrBadRequest.New("customer does not have subscription")
	}

	uspm, err := s.userSubscriptionPersistance.GetUserSubscriptionMethodByUserSubIDandStatus(ctx,
		dto.GetusersubscriptionMethodsParams{
			UserSubscriptionID: us.ID,
			Status:             constant.StatusActive,
		})
	if err != nil {
		return err
	}
	if pr.ImmediateCancelRequire == constant.StatusBoolNO &&
		us.Status == constant.StatusActive {
		_, err = s.userSubscriptionPersistance.UpdateUserSubscription(ctx,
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
		_, err = s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:     uspm.ID,
				Status: constant.StatusCancelled,
			})
		return err
	}
	_, err = s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:           uspm.ID,
			Status:       constant.StatusCancelled,
			ReasonFailed: req.Body.SyncOrderRelation.Text,
		})
	if err != nil {
		return err
	}
	_, err = s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:     us.ID,
		Status: constant.StatusCancelled,
	})
	if err != nil {
		return err
	}
	sms := dto.Message{
		To: cu.PhoneNumber,
		Text: fmt.Sprintf(`Dear Customer, you have successfully unsubscribed from %s.
		 No more service will be delivered via our portal. Thank You!`, pr.Name),
		Description: constant.AIRTIMEUnsubscriptionSMS,
	}
	err = s.sms.Send(ctx, sms, nil)
	if err != nil {
		s.logger.Error(ctx, "failed to send sms", zap.Error(err))
	}
	return s.AddCancelUserSubscriptionWebhook(ctx, us.ID)
}
func (s *userSubscription) InitiateRecurringPaymentsWithAirtime(
	ctx context.Context,
	us dto.UserSubscription,
	paymentIntent dto.PaymentIntent,
	config *state.AirtimeConfig,
) {
	// initiate payment with airtime
	sc := dto.SubscriptionPaymentConfirmation{
		Payment:                paymentIntent,
		PaymentMethodName:      constant.Telebirr,
		PaymentProviderAccount: s.accountingParams.TelebirrCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}
	paymentMethod, err := s.paymentMethodPersistance.GetPaymentMethodByDetail(ctx, constant.Airtime)
	if err != nil {
		s.logger.Error(ctx, "failed to get payment method", zap.Error(err))
		return
	}
	MSISDN := us.Customer.PhoneNumber
	if MSISDN == "" {
		MSISDN = us.Customer.Email
	}

	res, err := s.airtimeplatform.AirtimeChargeRequest(ctx,
		airtime.ChargeRequestparam{
			ServiceID:        us.Price.ServiceID,
			MSISDN:           MSISDN,
			Currency:         us.Price.Currency.Code,
			Amount:           us.Price.Amount,
			AcknowledgmentID: us.ThirdPartyID,
		}, config)
	if err != nil {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = err.Error()
		sms := dto.Message{
			To: us.Customer.PhoneNumber,
			Text: fmt.Sprintf(`Dear Customer, your payment is not successful for %s`,
				us.Price.Name),
			Description: constant.AIRTIMEFailedPaymentSMS,
		}
		err = s.sms.Send(ctx, sms, nil)
		if err != nil {
			s.logger.Error(ctx, "failed to send sms", zap.Error(err))
		}
	}
	fmt.Println("response body", res)
	sc.UniqueRefNo = uuid.NewString()
	_, Ok, err := s.paymentProvider.CheckPaymentProvider(ctx,
		dto.CheckMerchantProviderConfig{
			MerchantID:        us.Customer.MerchantID,
			PaymentMethodID:   paymentMethod.ID,
			PaymentMethodName: paymentMethod.Name,
		})
	if err != nil {
		s.logger.Error(ctx, "failed to check payment provider", zap.Error(err))
		return
	}

	if Ok {
		account, err := s.accounting.GetAccount(ctx, paymentIntent.MerchantID)
		if err != nil {
			s.logger.Error(ctx, "failed to get account", zap.Error(err))
			return
		}
		sc.MerchantProviderAccount = account.AirtimeAccountIn
	}

	if _, err = s.ConfirmUserSubscriptionPaymentCallBack(ctx, sc); err != nil {
		s.logger.Error(ctx, "failed to confirm user subscription payment callback", zap.Error(err))
		return
	}
	sms := dto.Message{
		To: us.Customer.PhoneNumber,
		Text: fmt.Sprintf(`Dear Customer, you have successfully subscribed to %s, 
		effective from %s. The price of the service will be %s birr`,
			us.Price.Name, us.TrialStart, us.Price.Amount),
		Description: constant.AIRTIMERecurringPaymentSMSNotification,
	}
	err = s.sms.Send(ctx, sms, nil)
	if err != nil {
		s.logger.Error(ctx, "failed to send sms", zap.Error(err))
	}
}
