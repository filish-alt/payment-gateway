package usersubscription

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	paymentproviderconfig "paymentgateway/internal/constant/model/dto/BankIntegration/paymentProviderConfig"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (s *userSubscription) ConfirmCreateDDMCallback(ctx context.Context, cDDM telebirr.Result) error {
	ddmID, err := uuid.Parse(cDDM.Header.OriginatorConversationID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "error parsing Originator ConversationID")
		s.logger.Error(ctx, "error parsing Originator ConversationID", zap.Any("OriginatorConversation_id",
			cDDM.Header.OriginatorConversationID), zap.Error(err))
		return err
	}

	mandate, err := s.userSubscriptionPersistance.GetUserMandateByID(ctx, ddmID)
	if err != nil {
		return err
	}

	if mandate.Status == constant.StatusActive {
		s.logger.Error(ctx, "received create DDM notification for active user mandate",
			zap.String("mandate_id", mandate.ID.String()))
		return nil
	}

	us, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx, mandate.PaymentMethodID)
	if err != nil {
		return err
	}

	if cDDM.Body.ResultCode != "0" {
		/*
			************************************************************************************************
			When create DDM callBack notification from telebirr failed
			************************************************************************************************
		*/

		if _, err := s.userSubscriptionPersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
			ID:     mandate.ID,
			Status: constant.StatusFailed,
		}); err != nil {
			return err
		}

		if err := s.RevertUserSubscriptionStatus(ctx, mandate.PaymentMethodID,
			*us, cDDM.Body.ResultDesc); err != nil {
			return err
		}
		// err = errors.ErrTelebirrError.New(cDDM.Body.ResultDesc)
		// s.logger.Error(ctx,
		// 	cDDM.Body.ResultDesc,
		// 	zap.Error(err),
		// 	zap.String("subscription-method-id", mandate.PaymentMethodID.String()))
		return nil
	}
	/*
		************************************************************************************************
		When create DDM callBack notification from telebirr sent successfully
		************************************************************************************************
	*/

	config, err := s.config.GetConfig(ctx)
	if err != nil {
		return err
	}

	surCharge := decimal.Zero
	if us.Price.SurchargeMerchant == constant.StatusBoolNO {
		surCharge = us.Price.Amount.Mul(
			config.ServiceFee.Div(decimal.NewFromInt(100)),
		)
	}
	tlconfig := s.teleBirrConfig
	paymentMethod, err := s.paymentMethodPersistance.GetPaymentMethodByDetail(ctx, constant.Telebirr)
	if err != nil {
		return err
	}
	tleconfig, Ok, err := s.paymentProvider.CheckPaymentProvider(ctx, paymentproviderconfig.CheckMerchantProviderConfig{
		MerchantID:      us.Customer.MerchantID,
		PaymentMethodID: paymentMethod.ID,
	})
	if err != nil {
		return err
	}
	var pconfig *telebirr.TLConfig
	if Ok {
		configCheck, Ok := tleconfig.Config.(telebirr.TLConfig)
		if Ok {
			pconfig = &configCheck
		} else {
			err = errors.ErrBadRequest.New(
				"invalid payment provider configuration")
			return err
		}
	}
	if pconfig != nil {
		tlconfig = *pconfig
	}
	//Create payment intent with pending status
	paymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ThirdPartyPaymentID:      us.ThirdPartyID,
		UserSubscriptionMethodID: mandate.PaymentMethodID,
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
		ProviderCut:              decimal.NewFromInt(tlconfig.RecurringCut),
		ConfigVersion:            config.Version,
	})
	if err != nil {
		return err
	}

	discountvalue := decimal.NewFromInt(0)
	if us.DiscountID != uuid.Nil {
		discount, err := s.Discount.GetDiscountByID(ctx, us.Customer.MerchantID, us.DiscountID)
		if err != nil {
			return err
		}
		discountvalue = discount.Amount
		if discount.DiscountType == constant.DiscountTypePERCENT {
			discountvalue = us.Price.Amount.Mul(
				discount.Amount.Div(decimal.NewFromInt(100)))
		}
	}
	//Send InitTransaction request to telebirr
	if _, errT := s.telebirrPlatform.InitTransDDMRequest(ctx, telebirr.DDMInitTransDDMRequest{
		ID:         paymentIntent.ID,
		PayerRefNo: mandate.PayerRefID.String(),
		Amount:     paymentIntent.Amount.Sub(discountvalue),
		Remark:     us.Price.Description,
	}, pconfig); errT != nil {

		if _, err := s.userSubscriptionPersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
			ID:     ddmID,
			Status: constant.StatusFailed,
		}); err != nil {
			return err
		}
		if _, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:           paymentIntent.ID,
			Status:       constant.StatusFailed,
			ReasonFailed: errT.Error(),
		}); err != nil {
			return err
		}

		if err := s.RevertUserSubscriptionStatus(ctx, mandate.PaymentMethodID,
			*us, cDDM.Body.ResultDesc); err != nil {
			return err
		}
		return errT
	}

	if _, err = s.userSubscriptionPersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
		ID:     ddmID,
		Status: constant.StatusActive,
	}); err != nil {
		return err
	}

	promise.PushJobWithLimitedCount[*telebirr.Response](ctx, s.logger, promise.RetryParams{
		InitialInterval:     time.Second * 2,
		RandomizationFactor: 0,
		Multiplier:          5,
		MaxInterval:         time.Hour * 1,
		MaxElapsedTime:      time.Hour * 24,
	},
		promise.Job[*telebirr.Response]{
			Name: fmt.Sprintf("send-DDM-query-request:%v", ddmID),
			Operation: func(ctx context.Context) (*telebirr.Response, error) {
				return s.telebirrPlatform.QueryDDMSubscription(ctx, telebirr.QueryDDMRequest{
					ID:            ddmID,
					ReceiverParty: us.Customer.PhoneNumber,
				}, &tlconfig)
			},
			OnSuccess: func(ctx context.Context, result *telebirr.Response) error {
				return nil
			},
		}, 3)

	return nil
}
func (s *userSubscription) ConfirmInitTransDDMCallback(ctx context.Context, res *telebirr.InitTransactionResult) error {
	paymentIntentID, err := uuid.Parse(res.Header.OriginatorConversationID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "error parsing Originator ConversationID")
		s.logger.Error(ctx, "error parsing Originator ConversationID", zap.Any("OriginatorConversation_id",
			res.Header.OriginatorConversationID), zap.Error(err))
		return err
	}

	pi, err := s.paymentIntent.GetPaymentIntentDetail(ctx, paymentIntentID, uuid.Nil)
	if err != nil {
		return err
	}

	sc := dto.SubscriptionPaymentConfirmation{
		Payment:                *pi,
		PaymentMethodName:      constant.Telebirr,
		UniqueRefNo:            res.Body.TransactionResult.TransactionID,
		PaymentProviderAccount: s.accountingParams.TelebirrCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}

	if res.Body.ResultCode != "0" {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = res.Body.ResultDesc
	}

	if _, err = s.ConfirmUserSubscriptionPaymentCallBack(ctx, sc); err != nil {
		return err
	}

	return nil
}

func (s *userSubscription) ConfirmCancelDDMCallback(ctx context.Context, req telebirr.Result) error {
	subscriptionPaymentMethodID, err := uuid.Parse(req.Header.OriginatorConversationID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "error parsing Originator ConversationID")
		s.logger.Error(ctx, "error parsing Originator ConversationID", zap.Any("OriginatorConversation_id",
			req.Header.OriginatorConversationID), zap.Error(err))
		return err
	}
	// TODO: What We should do if cancel request is failed
	if req.Body.ResultCode != "0" {
		err := errors.ErrTelebirrError.New("canceled subscription request failed")
		s.logger.Error(ctx, "canceled subscription request failed", zap.Error(err))
		return err
	}
	mandate, err := s.userSubscriptionPersistance.GetUserMandateBySubscriptionPaymnetMethodID(ctx,
		subscriptionPaymentMethodID)
	if err != nil {
		return err
	}

	if _, err = s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:     subscriptionPaymentMethodID,
			Status: constant.StatusCancelled,
		}); err != nil {
		return err
	}

	_, err = s.userSubscriptionPersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
		ID:     mandate.ID,
		Status: constant.StatusCancelled,
	})

	return err
}
func (s *userSubscription) ConfirmQueryDDMCallBack(ctx context.Context, req telebirr.DDMQueryResult) error {
	mandateID, err := uuid.Parse(req.Header.OriginatorConversationID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "error parsing Originator ConversationID")
		s.logger.Error(ctx, "error parsing Originator ConversationID", zap.Any("OriginatorConversation_id",
			req.Header.OriginatorConversationID), zap.Error(err))
		return err
	}
	var ddms []telebirr.DDMDirectDebitMandates
	if req.Body != nil && req.Body.QueryDirectDebitMandateResult != nil {
		ddms = req.Body.QueryDirectDebitMandateResult.DirectDebitMandateInfo
	} else {
		s.logger.Error(ctx, "invalid ddm query request received", zap.Any("payload", req))
	}
	mandate, err := s.userSubscriptionPersistance.GetUserMandateByID(ctx, mandateID)
	if err != nil {
		return err
	}
	tlconfig := s.teleBirrConfig
	paymentMethod, err := s.paymentMethodPersistance.GetPaymentMethodByDetail(ctx, constant.Telebirr)
	if err != nil {
		return err
	}
	us, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx, mandate.PaymentMethodID)
	if err != nil {
		return err
	}
	tleconfig, Ok, err := s.paymentProvider.CheckPaymentProvider(ctx, paymentproviderconfig.CheckMerchantProviderConfig{
		MerchantID:      us.Customer.MerchantID,
		PaymentMethodID: paymentMethod.ID,
	})
	if err != nil {
		return err
	}
	var pconfig *telebirr.TLConfig
	if Ok {
		configCheck, Ok := tleconfig.Config.(telebirr.TLConfig)
		if Ok {
			pconfig = &configCheck
		} else {
			err = errors.ErrBadRequest.New(
				"invalid payment provider configuration")
			return err
		}
	}
	if pconfig != nil {
		tlconfig = *pconfig
	}
	payeeName := tlconfig.Payee.PayeeName

	for i := 0; i < len(ddms); i++ {
		if ddms[i].PayeeName == payeeName {
			payerRefID, err := uuid.Parse(ddms[i].DirectDebitMandateInfo.PayerReferenceNumber)
			if err != nil {
				s.logger.Error(ctx, "unable to parse uuid for telebirr ddm query callback", zap.Error(err))
				continue
			}
			if mandate.PayerRefID == payerRefID {
				_, err := s.userSubscriptionPersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
					ID:                       mandate.ID,
					PaymentProviderMandateID: ddms[i].DirectDebitMandateInfo.MandateID,
				})
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}

func (s *userSubscription) InitiateRecurringPaymentsWithTeleBirr(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	mandate dto.Mandate,
	subscription dto.UserSubscription,
	tlconfig *telebirr.TLConfig,
) {
	promise.ExecuteRoutine(ctx, promise.Routine{
		Name: paymentIntent.ID.String(),
		Operation: func(ctx context.Context, log logit.Logger) {
			if _, err := s.telebirrPlatform.InitTransDDMRequest(ctx, telebirr.DDMInitTransDDMRequest{
				ID:         paymentIntent.ID,
				PayerRefNo: mandate.PayerRefID.String(),
				Amount:     paymentIntent.Amount,
				Remark:     subscription.Remark,
			}, tlconfig); err != nil {
				if _, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
					ID:           paymentIntent.ID,
					Status:       constant.StatusFailed,
					ReasonFailed: err.Error(),
				}); err != nil {
					log.Error(ctx, "unsuccessful update of payment intent")
				}
				log.Error(ctx, "unsuccessful sending inittransaction to telebirr")
			}
		},
		OnCancelled: func(ctx context.Context, log logit.Logger) {
			_, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
				ID:           paymentIntent.ID,
				Status:       constant.StatusFailed,
				ReasonFailed: "job cancelled",
			})
			if err != nil {
				log.Error(ctx, "unsuccessful update of payment intent")
			}
		},
	}, s.logger)

}

func (s *userSubscription) telebirrCancelUserSubscription(
	ctx context.Context,
	uspm *dto.UserSubscriptionPaymentMethod,
	us dto.UserSubscription,
	tlconfig *telebirr.TLConfig) error {
	mandate, err := s.userSubscriptionPersistance.GetUserMandateBySubscriptionPaymnetMethodID(ctx,
		uspm.ID)
	if err != nil {
		return err
	}

	if mandate.PaymentProviderMandateID == "" {
		err = errors.ErrUnableToGet.New("unable to cancel user subscription")
		s.logger.Error(ctx, "unable to cancel user subscription", zap.Any("user-mandate-id", mandate.ID), zap.Error(err))
		return err
	}

	if _, err = s.telebirrPlatform.CancelDDMSubscription(ctx, telebirr.CancelDDMRequest{
		ID:            uspm.ID,
		ReceiverParty: us.Customer.PhoneNumber,
		MandateID:     mandate.PaymentProviderMandateID,
	}, tlconfig); err != nil {
		return err
	}

	return nil
}
