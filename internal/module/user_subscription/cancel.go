package usersubscription

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	paymentproviderconfig "paymentgateway/internal/constant/model/dto/BankIntegration/paymentProviderConfig"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/platform/utils"
	"time"

	"github.com/google/uuid"
	"github.com/joomcode/errorx"
	"go.uber.org/zap"
)

func (s *userSubscription) CancelUserSubscriptionByID(
	ctx context.Context,
	userSub dto.UserSubscription,
	feedback dto.FeedBack,
) (
	*dto.UserSubscription, error) {
	userPaymentMethod, err := s.userSubscriptionPersistance.GetUserSubscriptionMethodByUserSubIDandStatus(ctx,
		dto.GetusersubscriptionMethodsParams{
			UserSubscriptionID: userSub.ID,
			Status:             constant.StatusActive,
		})
	if err != nil {
		return nil, err
	}
	paymentMethod, err := s.paymentMethodPersistance.GetPaymentMethodByID(ctx,
		userPaymentMethod.PaymentMethodID)
	if err != nil {
		return nil, err
	}
	tlconfig := s.teleBirrConfig
	tleconfig, Ok, err := s.paymentProvider.CheckPaymentProvider(ctx, paymentproviderconfig.CheckMerchantProviderConfig{
		MerchantID:      userSub.Customer.MerchantID,
		PaymentMethodID: paymentMethod.ID,
	})
	if err != nil {
		return nil, err
	}
	//nolint:all
	if paymentMethod.Name == constant.Telebirr {
		var pconfig *telebirr.TLConfig
		if Ok {
			configCheck, Ok := tleconfig.Config.(telebirr.TLConfig)
			if Ok {
				pconfig = &configCheck
			} else {
				err = errors.ErrBadRequest.New(
					"invalid payment provider configuration")
				s.logger.Error(ctx, "invalid payment provider configuration",
					zap.Error(err))
			}
		}
		if pconfig != nil {
			tlconfig = *pconfig
		}
	}
	switch paymentMethod.Name {
	case constant.Telebirr:
		if err := s.telebirrCancelUserSubscription(ctx, userPaymentMethod, userSub, &tlconfig); err != nil {
			return nil, err
		}
	case constant.EnatBank:
		if err := s.enatBankCancelUserSubscription(ctx, userPaymentMethod, userSub, feedback); err != nil {
			return nil, err
		}
	case constant.EtSwitch:
		if err := s.etSwitchCancelUserSubscription(ctx, userPaymentMethod); err != nil {
			return nil, err
		}
	}

	if userSub.Price.ImmediateCancelRequire == constant.StatusBoolNO && userSub.Status == constant.StatusActive {
		return s.userSubscriptionPersistance.UpdateUserSubscription(ctx,
			dto.UserSubscription{
				ID:                 userSub.ID,
				CancelAtPeriodEnd:  constant.StatusBoolYes,
				CancelledAt:        time.Now(),
				CancellationDetail: feedback,
			})
	}

	us, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx,
		dto.UserSubscription{
			ID:                 userSub.ID,
			Status:             constant.StatusCancelled,
			CancelledAt:        time.Now(),
			CancellationDetail: feedback,
		})
	if err != nil {
		return nil, err
	}

	err = s.AddCancelUserSubscriptionWebhook(ctx, userSub.ID)
	if err != nil {
		return nil, err
	}

	return us, nil
}

func (s *userSubscription) CancelSubscription(
	ctx context.Context,
	req dto.CancelUserSubscriptions,
	id string,
) (interface{}, error) {
	var err error
	if err := req.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid Cancel subscription request data")
		s.logger.Error(ctx, "invalid Cancel subscription request data", zap.Any("cancel-subscription-Request-Body",
			req), zap.Error(err))
		return nil, err
	}

	merchantID := uuid.Nil
	if domain, ok := ctx.Value("x-domain").(string); ok {
		switch domain {
		case string(constant.Merchant):
			if merchantID, err = uuid.Parse(ctx.Value("x-tenant").(string)); err != nil {
				err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
				s.logger.Error(ctx, "invalid merchant id", zap.Any("merchant-id", ctx.Value("x-tenant")), zap.Error(err))
				return nil, err
			}
		case string(constant.User):
			if merchant, ok := ctx.Value("x-merchant").(dto.Merchant); ok {
				merchantID = merchant.ID
			}
		}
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

	userSub, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx,
		param)
	if err != nil {
		return nil, err
	}

	if userSub.Customer.MerchantID != merchantID {
		err = errors.ErrAuthError.New("the merchant is not authorized to cancel this subscription")
		s.logger.Error(ctx, "the merchant is not authorized to cancel this subscription", zap.Error(err))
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
	tlconfig *telebirr.TLConfig,
) {
	uspm, err := s.userSubscriptionPersistance.GetUserSubscriptionMethodByUserSubIDandStatus(
		ctx, dto.GetusersubscriptionMethodsParams{
			UserSubscriptionID: userSubscription.ID,
			Status:             constant.StatusActive,
		},
	)
	if err != nil {
		if errorx.IsOfType(err, errors.ErrNoRecordFound) {
			s.logger.Error(ctx,
				"no other active user subscription payment found",
				zap.String("user_subscription_payment_id", subPaymentMethod.ID.String()),
			)
		}
		return
	}

	paymentMethod, err := s.paymentMethodPersistance.GetPaymentMethodByID(ctx, uspm.PaymentMethodID)
	if err != nil {
		return
	}

	if _, err = s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:     uspm.ID,
			Status: constant.StatusCancelling,
		}); err != nil {
		return
	}

	switch paymentMethod.Name {
	case constant.Telebirr:
		if uspm.ID != subPaymentMethod.ID {
			userMandate, err := s.userSubscriptionPersistance.GetUserMandateBySubscriptionPaymnetMethodID(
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
			if _, err = s.telebirrPlatform.CancelDDMSubscription(ctx, telebirr.CancelDDMRequest{
				ID:            uspm.ID,
				ReceiverParty: userSubscription.Customer.PhoneNumber,
				MandateID:     userMandate.PaymentProviderMandateID,
			}, tlconfig); err != nil {
				return
			}

		}

	case constant.EnatBank:
		if uspm.ID != subPaymentMethod.ID {
			if _, err := s.enatBankPlatform.CancelSubscriptionEnatBank(ctx, enatbank.EBcancelSubscriptionRequest{
				PhoneNumber:       userSubscription.Customer.PhoneNumber,
				SubscriptionID:    uspm.ID.String(),
				ConversationID:    utils.GenerateConversationID(),
				TerminationRemark: userSubscription.Remark,
				TerminationDate:   time.Now(),
			}); err != nil {
				return
			}
			if _, err = s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
				dto.UpdateUserSubscriptionMethodsParams{
					ID:     uspm.ID,
					Status: constant.StatusCancelled,
				}); err != nil {
				return
			}
		}
	}
}
