package usersubscription

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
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

	if err := dto.ValidatePhone(param.Customer.PhoneNumber); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		s.logger.Error(ctx,
			"Invalid Input Customer Phone Number", zap.Any("Create User Subscription",
				"Validation"), zap.Error(err))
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
	param.Customer = customer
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
	subscriptionMethod, err := s.userSubscriptionPersistance.CreateUserSubscriptionPaymentMethods(ctx,
		dto.UserSubscriptionPaymentMethod{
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
		ConversationID:    uuid.NewString(),
		FrequencyInterval: subscriptionParam.Subscription.FrequencyInterval,
	})
}

func (s *userSubscription) telebirrCheckout(
	_ context.Context,
	_ dto.CheckoutSubscription,
	_ dto.UserSubscription,
	_ dto.PaymentMethod,
) (interface{}, error) {
	return true, nil
}
