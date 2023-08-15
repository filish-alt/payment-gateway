package usersubscription

import (
	"context"
	"paymentgateway/initiator/foundation"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type userSubscription struct {
	userSubscriptionPersistance storage.UserSubscription
	pricePersistance            storage.Price
	customerPersistance         storage.Customer
	paymentMethodPersistance    storage.PaymentMethod
	state                       foundation.State
	logger                      logit.Logger
}

func InitUserSubscription(
	pricePersistance storage.Price,
	customerPersistance storage.Customer,
	userSubscriptionPersistance storage.UserSubscription,
	paymentMethodPersistance storage.PaymentMethod,
	state foundation.State,
	logger logit.Logger) module.UserSubscription {
	return &userSubscription{
		userSubscriptionPersistance: userSubscriptionPersistance,
		pricePersistance:            pricePersistance,
		customerPersistance:         customerPersistance,
		paymentMethodPersistance:    paymentMethodPersistance,
		state:                       state,
		logger:                      logger,
	}
}

func (s *userSubscription) CreateUserSubscription(ctx context.Context,
	param *dto.CreateUserSubscription) (*dto.UserSubscription, error) {

	if err := param.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		s.logger.Named("Create User Subscription Module").Error(ctx,
			"Invalid Input", zap.Any("Create User Subscription", "Validation"), zap.Error(err))
		return nil, err
	}

	if err := dto.ValidatePhone(param.Customer.PhoneNumber); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		s.logger.Named("Create User Subscription Module").Error(ctx,
			"Invalid Input Customer Phone Number", zap.Any("Create User Subscription",
				"Validation"), zap.Error(err))
		return nil, err
	}

	//check it the price exist and its status
	s.logger.Info(ctx, "PriceID:", zap.Any("PriceID", param.PriceID))
	price, err := s.pricePersistance.GetPriceByID(ctx, param.PriceID)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to get price")
		s.logger.Named("Create User Subscription Module").Error(ctx, "unable to get price", zap.Error(err))
		return nil, err
	}

	if price.Status != dto.StatusActive {
		err = errors.ErrBadRequest.Wrap(err, "the selected subscription plan is not active")
		s.logger.Named("Create User Subscription Module").Error(ctx,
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
		s.logger.Named("Create User Subscription Module").Error(ctx,
			"unable to create customer", zap.Error(err))
		return nil, err
	}
	param.Customer = customer
	return s.userSubscriptionPersistance.CreateUserSubscription(ctx, param)
}

func (s *userSubscription) CheckoutSubscription(ctx context.Context,
	param *dto.CheckoutSubscription) (interface{}, error) {

	if err := param.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		s.logger.Named("Checkout User Subscription Module").Error(ctx,
			"Invalid Input", zap.Any("Checkout User Subscription", "Validation"), zap.Error(err))
		return nil, err
	}

	userSubscription, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx, param.UserSubscriptionID)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to get user subscription")
		s.logger.Named("Checkout User Subscription Module").Error(ctx,
			"unable to get user subscription", zap.Error(err))
		return nil, err
	}

	// Check if the price plan is not active
	if userSubscription.Subscription.Status != dto.StatusActive {
		err := errors.ErrBadRequest.New("the subscription plan is not active")
		s.logger.Named("Checkout User Subscription Module").Error(ctx,
			"the subscription plan is not active", zap.Error(err))
		return nil, err
	}

	// Check the payment method
	paymentMethod, err := s.paymentMethodPersistance.GetPaymentMethodByID(ctx, param.PaymentMethod)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to get the payment method")
		s.logger.Named("Checkout User Subscription Module").Error(ctx,
			"unable to get the payment method", zap.Error(err))
		return nil, err
	}

	switch paymentMethod.Name {
	case "ENAT_BANK":
		return s.enatBankCheckout(ctx, param)
	case "TELEBIRR":
		s.telebirrCheckout(ctx, param)
	case "AMHARA_BANK":
		s.telebirrCheckout(ctx, param)

	}
	return nil, nil

}

func (s *userSubscription) enatBankCheckout(ctx context.Context, param *dto.CheckoutSubscription) (interface{}, error) {
	return nil, nil
}

func (s *userSubscription) telebirrCheckout(ctx context.Context, param *dto.CheckoutSubscription) (interface{}, error) {
	return nil, nil
}
func (s *userSubscription) amharaBankCheckout(ctx context.Context, param *dto.CheckoutSubscription) (interface{}, error) {
	return nil, nil
}
