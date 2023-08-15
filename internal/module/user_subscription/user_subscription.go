package usersubscription

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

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
func (s *userSubscription) ConfirmCallBack(ctx context.Context) (*enatbank.EBSubscriptionConfirmationForSystem, error) {
	return nil, fmt.Errorf("Incomplete:%v", "Incomplete")
}
