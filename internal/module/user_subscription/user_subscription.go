package usersubscription

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (s *userSubscription) CreateUserSubscription(ctx context.Context,
	param dto.CreateUserSubscription) (*dto.UserSubscription, error) {

	if err := param.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		s.logger.Error(ctx,
			"Invalid Input", zap.Any("Create User Subscription", "Validation"), zap.Error(err))
		return nil, err
	}

	//check it the price exist and its status
	s.logger.Info(ctx, "PriceID:", zap.Any("PriceID", param.PriceID))
	price, err := s.pricePersistance.GetPriceByID(ctx, param.PriceID)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to get price")
		s.logger.Error(ctx, "unable to get price", zap.Error(err))
		return nil, err
	}

	if price.Status != dto.StatusActive {
		err = errors.ErrBadRequest.Wrap(err, "the selected subscription plan is not active")
		s.logger.Error(ctx,
			"the selected subscription plan is not active", zap.Error(err))
		return nil, err
	}

	//check joined merchant id on price and pass to customers dto
	if price.Product.MerchantID != uuid.Nil {
		param.Customer.MerchantID = price.Product.MerchantID
	} else {
		param.Customer.MerchantID = price.Branch.MerchantID
	}

	//check if the customer exist this function make update or insert
	customer, err := s.customerPersistance.CreateCustomer(ctx, param.Customer)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to create customer")
		s.logger.Error(ctx,
			"unable to create customer", zap.Error(err))
		return nil, err
	}
	param.Customer = *customer
	return s.userSubscriptionPersistance.CreateUserSubscription(ctx, param)
}
func (s *userSubscription) ConfirmCallBack(_ context.Context) (*enatbank.EBSubscriptionConfirmationForSystem, error) {
	//TODO: to be implemented
	return nil, fmt.Errorf("Incomplete:%v", "Incomplete")
}
func (s *userSubscription) CheckoutSubscription(ctx context.Context,
	id string, param dto.CheckoutSubscription) (interface{}, error) {

	sID, err := uuid.Parse(id)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid subscription id")
		s.logger.Info(ctx, "invalid subscription id",
			zap.Error(err),
			zap.String("subscription-id", id))
		return nil, err
	}

	userSubscription, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx, sID)
	if err != nil {
		return nil, err
	}

	// Check if the price plan is not active
	if userSubscription.Subscription.Status != dto.StatusActive {
		err := errors.ErrBadRequest.New("the subscription plan is not active")
		s.logger.Error(ctx,
			"the subscription plan is not active", zap.Error(err))
		return nil, err
	}

	// Check the payment method
	paymentMethod, err := s.paymentMethodPersistance.GetPaymentMethodByID(ctx, param.PaymentMethod)
	if err != nil {
		return nil, err
	}

	// Check if the payment method is not active
	if dto.Status(paymentMethod.RecurringSupport) != dto.Status(dto.StatusBoolYes) {
		err := errors.ErrBadRequest.New("the payment method is not active")
		s.logger.Error(ctx,
			"the payment method is not active", zap.String("method status", string(paymentMethod.Status)), zap.Error(err))
		return nil, err
	}

	// Check if the payment method is not active
	if paymentMethod.Status != dto.StatusActive {
		err := errors.ErrBadRequest.New("the payment method is not active")
		s.logger.Error(ctx,
			"the payment method is not active", zap.String("method status", string(paymentMethod.Status)), zap.Error(err))
		return nil, err
	}

	method := map[string]func(
		ctx context.Context,
		param dto.CheckoutSubscription,
		subscription dto.UserSubscription,
		method dto.PaymentMethod,
	) (interface{}, error){
		"ENAT_BANK": s.enatBankCheckout,
		"TELEBIRR":  s.telebirrCheckout,
	}
	py, ok := method[paymentMethod.Name]
	if !ok {
		err := errors.ErrBadRequest.New("unsupported payment method provided")
		s.logger.Error(ctx,
			"unsupported payment method provided", zap.Error(err))
		return nil, err
	}
	return py(ctx, param, *userSubscription, *paymentMethod)
}

func (s *userSubscription) enatBankCheckout(
	ctx context.Context,
	_ dto.CheckoutSubscription,
	subscriptionParam dto.UserSubscription,
	method dto.PaymentMethod,
) (interface{}, error) {

	s.logger.Info(ctx, "Checkout subscription with enat bank",
		zap.Any("Subscription Data:", subscriptionParam))
	// get price config
	price, err := s.pricePersistance.GetPriceByID(ctx, subscriptionParam.Subscription.ID)
	if err != nil {
		return nil, err
	}
	//create user subscription method
	subscriptionMethod, err := s.userSubscriptionPersistance.CreateUserSubscriptionPaymentMethod(ctx,
		dto.CreateUserSubscriptionMethodsParams{
			UserSubscriptionID: subscriptionParam.ID,
			PaymentMethodID:    method.ID,
		})
	if err != nil {
		return nil, err
	}
	return s.enatbank.CreateMandate(ctx, enatbank.SubscriptionRequest{
		PhoneNumber:       subscriptionParam.Customer.PhoneNumber,
		SubscriptionID:    subscriptionMethod.ID.String(),
		Frequency:         string(subscriptionParam.Subscription.Frequency),
		Amount:            subscriptionParam.Subscription.Amount,
		Currency:          price.Currency.Code,
		RequestDateTime:   time.Now().String(),
		Remark:            subscriptionParam.Remark,
		SubscriptionType:  constant.NEWSUBSCRIPTION,
		EffectiveDate:     time.Now(),
		NumberOfCycles:    int(subscriptionParam.Subscription.RecurringCycle),
		ConversationID:    subscriptionMethod.ID.String(),
		FrequencyInterval: subscriptionParam.Subscription.FrequencyInterval,
	})
}

func (s *userSubscription) telebirrCheckout(
	ctx context.Context,
	req dto.CheckoutSubscription,
	usersubscription dto.UserSubscription,
	_ dto.PaymentMethod,
) (interface{}, error) {
	if err := req.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid checkout subscription data")
		s.logger.Info(ctx, "invalid checkout subscription data", zap.Any("checkout subscription data", req), zap.Error(err))
		return nil, err
	}
	if usersubscription.Status == dto.SubscriptionStatusFAILED {
		err := errors.ErrBadRequest.New("your subscription is failed")
		s.logger.Error(ctx, "failed user subscription",
			zap.Any("subscription_id", usersubscription.ID), zap.Error(err))
		return nil, err
	}
	if usersubscription.Status == dto.SubscriptionStatusProcessing {
		err := errors.ErrBadRequest.New("your request is being processed")
		s.logger.Error(ctx, "userSubscription is on process",
			zap.Any("subscriptionID", usersubscription.ID), zap.Error(err))
		return nil, err
	}
	//update UserSubscription status to processing
	_, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:                       usersubscription.ID,
		Status:                   dto.SubscriptionStatusProcessing,
		RequirePaymentInitiation: dto.StatusBoolYes,
	})
	if err != nil {
		return nil, err
	}
	//Create UserSubscription payment method
	userSubscriptionPaymentMethod, err := s.userSubscriptionPersistance.
		CreateUserSubscriptionPaymentMethod(ctx,
			dto.CreateUserSubscriptionMethodsParams{
				UserSubscriptionID: usersubscription.ID,
				PaymentMethodID:    req.PaymentMethod,
			})
	if err != nil {
		return nil, err
	}
	//Create mandate
	mandate, err := s.userSubscriptionPersistance.CreateUserMandate(ctx, userSubscriptionPaymentMethod.ID)
	if err != nil {
		return nil, err
	}
	//Send CreateMandate Request
	timestamp := constant.DateString(time.Now())
	cm, err := s.telebirrPlatform.CreateDDM(ctx, telebirr.CreateDDMRequest{
		ID:                   mandate.ID,
		TimeStamp:            timestamp,
		ReceiverParty:        usersubscription.Customer.PhoneNumber,
		PayerReferenceNumber: mandate.PayerRefID.String(),
		FirstPaymentDate:     timestamp[:8],
		Frequency:            string(usersubscription.Subscription.Frequency),
		ExpiredDate:          constant.DateString(time.Now().AddDate(20, 0, 0))[:8],
	})
	if err != nil {
		if _, err := s.userSubscriptionPersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
			ID:     mandate.ID,
			Status: dto.SubscriptionStatusFAILED,
		}); err != nil {
			return nil, err
		}

		if _, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:     userSubscriptionPaymentMethod.ID,
				Status: dto.SubscriptionStatusFAILED,
			}); err != nil {
			return nil, err
		}

		if _, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
			ID:     usersubscription.ID,
			Status: dto.SubscriptionStatusPending,
		}); err != nil {
			return nil, err
		}

		return nil, err
	}

	return cm.Body, nil
}
