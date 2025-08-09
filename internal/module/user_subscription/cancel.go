package usersubscription

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform/utils"
	"time"

	"github.com/dongri/phonenumber"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (s *userSubscription) CancelUserSubscriptionByID(
	ctx context.Context,
	userSub dto.UserSubscription,
	feedback dto.FeedBack,
) (
	*dto.UserSubscription, error) {
	userPaymentMethod, err := s.userSubscriptionPersistence.GetUserSubscriptionMethodByUserSubIDandStatus(ctx,
		dto.GetusersubscriptionMethodsParams{
			UserSubscriptionID: userSub.ID,
			Status:             constant.StatusActive,
		})
	if err != nil {
		return nil, err
	}

	paymentMethod, err := s.paymentMethodPersistence.GetPaymentMethodByID(ctx,
		userPaymentMethod.PaymentMethodID)
	if err != nil {
		return nil, err
	}

	paymentProviderConfig, ok, err := s.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        userSub.Customer.MerchantID,
		PaymentMethodID:   paymentMethod.ID,
		PaymentMethodName: paymentMethod.Name,
	})
	if err != nil {
		return nil, err
	}

	switch paymentMethod.Name {
	case constant.Inverse:
		// For wallet subscriptions, no provider configuration or API calls needed
		s.logger.Info(ctx, "Cancelling wallet subscription",
			zap.String("subscription_id", userSub.ID.String()),
			zap.String("payment_method_id", userPaymentMethod.ID.String()))

		if _, err := s.userSubscriptionPersistence.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:     userPaymentMethod.ID,
				Status: constant.StatusCancelled,
			}); err != nil {
			return nil, err
		}
	case constant.Telebirr:
		c := &s.teleBirrConfig
		if ok {
			c, ok = paymentProviderConfig.Config.(*state.TLConfig)
			if !ok {
				err = errors.ErrBadRequest.New("invalid payment provider configuration")
				s.logger.Error(ctx,
					"invalid payment provider configuration",
					zap.String("payment_method", string(paymentMethod.Name)),
					zap.String("merchant_id", userSub.Customer.MerchantID.String()),
					zap.Error(err),
				)

				return nil, err
			}
		}

		if err := s.telebirrCancelUserSubscription(ctx, userPaymentMethod, userSub, c); err != nil {
			return nil, err
		}
	case constant.EnatBank:
		c := &s.enatBankParams
		if ok {
			c, ok = paymentProviderConfig.Config.(*state.EnatBankConfig)
			if !ok {
				err = errors.ErrBadRequest.New("invalid payment provider configuration")
				s.logger.Error(ctx,
					"invalid payment provider configuration",
					zap.String("payment_method", string(paymentMethod.Name)),
					zap.String("merchant_id", userSub.Customer.MerchantID.String()),
					zap.Error(err),
				)

				return nil, err
			}
		}

		if err := s.enatBankCancelUserSubscription(ctx, userPaymentMethod, userSub, feedback, c); err != nil {
			return nil, err
		}
	case constant.EtSwitch:
		c := &s.etSwitchConfig
		if ok {
			c, ok = paymentProviderConfig.Config.(*state.EtSwitchConfig)
			if !ok {
				err = errors.ErrBadRequest.New("invalid payment provider configuration")
				s.logger.Error(ctx,
					"invalid payment provider configuration",
					zap.String("payment_method", string(paymentMethod.Name)),
					zap.String("merchant_id", userSub.Customer.MerchantID.String()),
					zap.Error(err),
				)

				return nil, err
			}
		}

		if err := s.etSwitchCancelUserSubscription(ctx, userPaymentMethod, c); err != nil {
			return nil, err
		}
	}

	if userSub.Price.ImmediateCancelRequire == constant.StatusBoolNO && userSub.Status == constant.StatusActive {
		return s.userSubscriptionPersistence.UpdateUserSubscription(ctx,
			dto.UserSubscription{
				ID:                 userSub.ID,
				CancelAtPeriodEnd:  constant.StatusBoolYes,
				CancelledAt:        time.Now(),
				CancellationDetail: feedback,
			})
	}

	us, err := s.userSubscriptionPersistence.UpdateUserSubscription(ctx,
		dto.UserSubscription{
			ID:                 userSub.ID,
			Status:             constant.StatusCancelled,
			CancelledAt:        time.Now(),
			CancellationDetail: feedback,
		})
	if err != nil {
		return nil, err
	}

	cbs := s.TranslateSubscriptionStatus(us)
	if err := s.HandleCancelCallback(ctx, dto.CreateCallbackParams{
		URL:                us.CallBackURL,
		Method:             constant.MethodPost,
		PaymentType:        constant.PaymentTypeCancel,
		Status:             constant.StatusProcessing,
		CallBackAction:     cbs.Type,
		Source:             cbs.Source,
		MerchantID:         userSub.Customer.MerchantID,
		UserSubscriptionID: us.ID,
		PaymentProvider:    paymentMethod.Name,
		Locked:             constant.StatusBoolNO,
	}); err != nil {
		return nil, err
	}

	return us, nil
}

func (s *userSubscription) CancelSubscription(
	ctx context.Context,
	req dto.CancelUserSubscriptions,
	id string,
	mID string,
	domain string,
) (*dto.UserSubscription, error) {
	var err error
	if err := req.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid Cancel subscription request data")
		s.logger.Error(ctx, "invalid Cancel subscription request data", zap.Any("cancel-subscription-Request-Body",
			req), zap.Error(err))

		return nil, err
	}

	param := dto.GetUserSubscriptionByIDParams{}
	if req.IDType == constant.IDTypeSubscriptionID {
		param.ID, err = uuid.Parse(id)
		if err != nil {
			err = errors.ErrInvalidUserInput.Wrap(err, "invalid user subscription-id")
			s.logger.Error(ctx, "invalid user subscription_id", zap.Error(err))

			return nil, err
		}
	} else {
		param.ThirdPartyID = id
	}

	userSub, err := s.userSubscriptionPersistence.GetUserSubscriptionByID(ctx,
		param)
	if err != nil {
		return nil, err
	}

	switch constant.Domain(domain) {
	case constant.Merchant, constant.Internal:
		merchantID, err := uuid.Parse(mID)
		if err != nil {
			err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
			s.logger.Error(ctx, "invalid merchant id", zap.Any("merchant-id", mID), zap.Error(err))

			return nil, err
		}

		if userSub.Customer.MerchantID != merchantID {
			err = errors.ErrAuthError.New("the merchant is not authorized to cancel this subscription")
			s.logger.Error(ctx, "the merchant is not authorized to cancel this subscription", zap.Error(err))

			return nil, err
		}
	case constant.User:
		ssoID, ok := ctx.Value("x-user-id").(string)
		if !ok {
			err := errors.ErrAuthError.New("user sso id not found")
			s.logger.Error(ctx, "user sso id not found", zap.Error(err))

			return nil, err
		}

		ssoUUID, err := uuid.Parse(ssoID)
		if err != nil {
			err = errors.ErrAuthError.Wrap(err, "invalid sso id")
			s.logger.Error(ctx, "invalid sso id", zap.Error(err))

			return nil, err
		}

		ssoUserInfo, err := s.sso.GetUserByID(ctx, ssoUUID)
		if err != nil {
			err = errors.ErrInternalServerError.Wrap(err, "unable to get sso user info")
			s.logger.Error(ctx, "unable to get sso user info", zap.Error(err))

			return nil, err
		}

		if phonenumber.Parse(userSub.Customer.PhoneNumber, "ET") != phonenumber.Parse(ssoUserInfo.Phone, "ET") {
			err = errors.ErrAuthError.New("the user or customer is not authorized to cancel this subscription")
			s.logger.Error(ctx, "the user or customer is not authorized to cancel this subscription", zap.Error(err))

			return nil, err
		}

	default:
		err = errors.ErrAuthError.New("unsupported domain: " + domain)
		s.logger.Error(ctx, "unsupported domain: "+domain, zap.Error(err))

		return nil, err
	}

	return s.CancelUserSubscriptionByID(ctx, *userSub, dto.FeedBack{
		Feedback: req.FeedBack,
		Reason:   req.CancellationReason,
	})
}

func (s *userSubscription) cancelDuplicatedSubscriptions(
	ctx context.Context,
	userSubscription dto.UserSubscription,
	subPaymentMethod dto.UserSubscriptionPaymentMethod,
	providerConfig any,
) {
	uspm, err := s.userSubscriptionPersistence.GetUserSubscriptionMethodByUserSubIDandStatus(
		ctx, dto.GetusersubscriptionMethodsParams{
			UserSubscriptionID: userSubscription.ID,
			Status:             constant.StatusActive,
		},
	)
	if err != nil {
		return
	}

	if uspm.ID == subPaymentMethod.ID {
		return
	}

	paymentMethod, err := s.paymentMethodPersistence.GetPaymentMethodByID(ctx, uspm.PaymentMethodID)
	if err != nil {
		return
	}

	if _, err = s.userSubscriptionPersistence.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:     uspm.ID,
			Status: constant.StatusCancelling,
		}); err != nil {
		return
	}

	if subPaymentMethod.PaymentMethodID != uspm.PaymentMethodID {
		switch paymentMethod.Name {
		case constant.Telebirr:
			providerConfig = &s.teleBirrConfig
		case constant.EnatBank:
			providerConfig = &s.enatBankParams
		case constant.EtSwitch:
			providerConfig = &s.etSwitchConfig
		}

		paymentProviderConfig, ok, err := s.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
			MerchantID:        userSubscription.Customer.MerchantID,
			PaymentMethodID:   paymentMethod.ID,
			PaymentMethodName: paymentMethod.Name,
		})
		if err != nil {
			return
		}

		if ok {
			providerConfig = paymentProviderConfig.Config
		}
	}

	switch paymentMethod.Name {
	case constant.Telebirr:
		userMandate, err := s.userSubscriptionPersistence.GetUserMandateBySubscriptionPaymnetMethodID(
			ctx,
			uspm.ID)
		if err != nil {
			return
		}

		if userMandate.PaymentProviderMandateID == "" {
			err := errors.ErrBadRequest.New("unable to cancel user subscription")
			s.logger.Error(ctx,
				"unable to cancel user subscription",
				zap.String("user-mandate-id", userMandate.ID.String()),
				zap.Error(err),
			)

			return
		}

		config, ok := providerConfig.(*state.TLConfig)
		if !ok {
			err = errors.ErrBadRequest.New("invalid payment provider configuration")
			s.logger.Error(ctx,
				"invalid payment provider configuration",
				zap.String("payment_method", string(paymentMethod.Name)),
				zap.String("merchant_id", userSubscription.Customer.MerchantID.String()),
				zap.Error(err),
			)

			return
		}

		if _, err = s.telebirrPlatform.CancelDDMSubscription(ctx, telebirr.CancelDDMRequest{
			ID:            uspm.ID,
			ReceiverParty: userSubscription.Customer.PhoneNumber,
			MandateID:     userMandate.PaymentProviderMandateID,
		}, config); err != nil {
			return
		}

	case constant.EnatBank:
		pConfig, ok := providerConfig.(*state.EnatBankConfig)
		if !ok {
			err = errors.ErrBadRequest.New("invalid payment provider configuration")
			s.logger.Error(ctx,
				"invalid payment provider configuration",
				zap.String("payment_method", string(paymentMethod.Name)),
				zap.String("merchant_id", userSubscription.Customer.MerchantID.String()),
				zap.Error(err),
			)

			return
		}

		if _, err := s.enatBankPlatform.CancelSubscriptionEnatBank(ctx, enatbank.EBcancelSubscriptionRequest{
			PhoneNumber:       userSubscription.Customer.PhoneNumber,
			SubscriptionID:    uspm.ID.String(),
			ConversationID:    utils.GenerateConversationID(),
			TerminationRemark: userSubscription.Remark,
			TerminationDate:   time.Now(),
		}, pConfig); err != nil {
			return
		}

		if _, err = s.userSubscriptionPersistence.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:     uspm.ID,
				Status: constant.StatusCancelled,
			}); err != nil {
			return
		}

	case constant.EtSwitch:
		userMandate, err := s.userSubscriptionPersistence.GetUserMandateBySubscriptionPaymnetMethodID(
			ctx,
			uspm.ID)
		if err != nil {
			return
		}

		if userMandate.PaymentProviderMandateID == "" {
			err := errors.ErrBadRequest.New("unable to cancel user subscription")
			s.logger.Error(ctx,
				"unable to cancel user subscription",
				zap.String("user-mandate-id", userMandate.ID.String()),
				zap.Error(err),
			)

			return
		}

		config, ok := providerConfig.(*state.EtSwitchConfig)
		if !ok {
			err = errors.ErrBadRequest.New("invalid payment provider configuration")
			s.logger.Error(ctx,
				"invalid payment provider configuration",
				zap.String("payment_method", string(paymentMethod.Name)),
				zap.String("merchant_id", userSubscription.Customer.MerchantID.String()),
				zap.Error(err),
			)

			return
		}

		if err := s.etswitch.Cancel(ctx, userMandate.PaymentProviderMandateID, config); err != nil {
			return
		}
	case constant.Inverse:
		// Handle wallet subscription cancellation
		s.logger.Info(ctx, "Cancelling wallet subscription",
			zap.String("subscription_id", userSubscription.ID.String()),
			zap.String("customer_id", userSubscription.Customer.ID.String()),
			zap.String("payment_method_id", uspm.ID.String()))

		// For wallet subscriptions, we simply update the payment method status to cancelled
		// No external provider call needed since it's an internal wallet system
		if _, err = s.userSubscriptionPersistence.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:     uspm.ID,
				Status: constant.StatusCancelled,
			}); err != nil {
			s.logger.Error(ctx, "Failed to cancel wallet subscription payment method",
				zap.Error(err),
				zap.String("subscription_payment_method_id", uspm.ID.String()))

			return
		}

		s.logger.Info(ctx, "Wallet subscription cancelled successfully",
			zap.String("subscription_id", userSubscription.ID.String()),
			zap.String("payment_method_id", uspm.ID.String()))
	}
}

func (s *userSubscription) HandleCancelCallback(ctx context.Context,
	callback dto.CreateCallbackParams) error {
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
