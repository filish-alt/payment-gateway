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

	if price.Status != constant.StatusActive {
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
	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid checkout subscription data")
		s.logger.Info(ctx, "invalid checkout subscription data", zap.Any("checkout subscription data", param), zap.Error(err))
		return nil, err
	}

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

	if userSubscription.Status == constant.StatusFailed ||
		userSubscription.Status == constant.StatusExpired ||
		userSubscription.Status == constant.StatusCancelled {
		err := errors.ErrBadRequest.New("the request has already been processed, cancelled, or has expired")
		s.logger.Error(ctx, "the request has already been processed, cancelled, or has expired",
			zap.Any("subscription-id", userSubscription.ID), zap.Error(err))
		return nil, err
	}

	if userSubscription.Status == constant.StatusProcessing {
		err := errors.ErrBadRequest.New("your request is being processed")
		s.logger.Error(ctx, "userSubscription is on process",
			zap.Any("subscription-id", userSubscription.ID), zap.Error(err))
		return nil, err
	}

	// Check if the price plan is not active
	if userSubscription.Price.Status != constant.StatusActive {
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

	// Check if recurring is supported with the chosen payment method
	if paymentMethod.RecurringSupport != constant.StatusBoolYes {
		err := errors.ErrBadRequest.New("recurring is not supported with the chosen payment method")
		s.logger.Error(ctx,
			"recurring is supported with the chosen payment method", zap.Error(err))
		return nil, err
	}

	// Check if the payment method is not active
	if paymentMethod.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("the payment method is not active")
		s.logger.Error(ctx,
			"the payment method is not active", zap.String("method status", string(paymentMethod.Status)), zap.Error(err))
		return nil, err
	}

	// Create UserSubscription payment method
	userSubscriptionPaymentMethod, err := s.userSubscriptionPersistance.
		CreateUserSubscriptionPaymentMethod(ctx,
			dto.CreateUserSubscriptionMethodsParams{
				UserSubscriptionID: userSubscription.ID,
				PaymentMethodID:    param.PaymentMethod,
			})
	if err != nil {
		return nil, err
	}

	method := map[string]func(
		ctx context.Context,
		param dto.UserSubscriptionPaymentMethod,
		subscription dto.UserSubscription,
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
	return py(ctx, *userSubscriptionPaymentMethod, *userSubscription)
}

func (s *userSubscription) enatBankCheckout(
	ctx context.Context,
	subscriptionMethod dto.UserSubscriptionPaymentMethod,
	subscription dto.UserSubscription,
) (interface{}, error) {

	s.logger.Info(ctx, "Checkout subscription with enat bank",
		zap.Any("Subscription Data:", subscription))
	// get price config
	price, err := s.pricePersistance.GetPriceByID(ctx, subscription.Price.ID)
	if err != nil {
		return nil, err
	}

	//update UserSubscription status to processing
	if _, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:                       subscription.ID,
		Status:                   constant.StatusProcessing,
		RequirePaymentInitiation: constant.StatusBoolNO,
	}); err != nil {
		return nil, err
	}

	result, err := s.enatbank.CreateMandate(ctx, enatbank.SubscriptionRequest{
		PhoneNumber:       subscription.Customer.PhoneNumber,
		SubscriptionID:    subscriptionMethod.ID.String(),
		Frequency:         string(subscription.Price.Frequency),
		Amount:            subscription.Price.Amount,
		Currency:          price.Currency.Code,
		RequestDateTime:   time.Now().String(),
		Remark:            subscription.Remark,
		SubscriptionType:  constant.NEWSUBSCRIPTION,
		EffectiveDate:     time.Now(),
		NumberOfCycles:    int(subscription.Price.RecurringCycle),
		ConversationID:    subscriptionMethod.ID.String(),
		FrequencyInterval: subscription.Price.FrequencyInterval,
	})
	if err != nil {
		if _, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:     subscriptionMethod.ID,
				Status: constant.StatusFailed,
			}); err != nil {
			return nil, err
		}

		if _, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
			ID:     subscription.ID,
			Status: constant.StatusPending,
		}); err != nil {
			return nil, err
		}
	}

	return result, nil
}

func (s *userSubscription) telebirrCheckout(
	ctx context.Context,
	subscriptionMethod dto.UserSubscriptionPaymentMethod,
	subscription dto.UserSubscription,
) (interface{}, error) {

	//update UserSubscription status to processing
	if _, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:                       subscription.ID,
		Status:                   constant.StatusProcessing,
		RequirePaymentInitiation: constant.StatusBoolYes,
	}); err != nil {
		return nil, err
	}

	//Create mandate
	mandate, err := s.userSubscriptionPersistance.CreateUserMandate(ctx, subscriptionMethod.ID)
	if err != nil {
		return nil, err
	}
	//Send CreateMandate Request
	timestamp := constant.DateString(time.Now())
	cm, err := s.telebirrPlatform.CreateDDM(ctx, telebirr.CreateDDMRequest{
		ID:                   mandate.ID,
		TimeStamp:            timestamp,
		ReceiverParty:        subscription.Customer.PhoneNumber,
		PayerReferenceNumber: mandate.PayerRefID.String(),
		FirstPaymentDate:     timestamp[:8],
		Frequency:            string(subscription.Price.Frequency),
		ExpiredDate:          constant.DateString(time.Now().AddDate(20, 0, 0))[:8],
	})
	if err != nil {
		if _, err := s.userSubscriptionPersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
			ID:     mandate.ID,
			Status: constant.StatusFailed,
		}); err != nil {
			return nil, err
		}

		if _, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:     subscriptionMethod.ID,
				Status: constant.StatusFailed,
			}); err != nil {
			return nil, err
		}

		if _, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
			ID:     subscription.ID,
			Status: constant.StatusPending,
		}); err != nil {
			return nil, err
		}

		return nil, err
	}

	return cm.Body, nil
}
func (s *userSubscription) CancelUserSubscriptionByThirdPartyID(ctx context.Context,
	req dto.GetUserSubscriptionsByID, id string) (
	interface{}, error) {
	var err error
	if err := req.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid Cancel subscription request data")
		s.logger.Info(ctx, "invalid Cancel subscription request data", zap.Any("Cancel subscription request data",
			req), zap.Error(err))
		return nil, err
	}
	param := dto.GetUserSubscriptionsByThirdPartyIDParams{}
	if req.PaymentType == dto.PaymentTypeSubscriptionID {
		param.ID, err = uuid.Parse(id)
		if err != nil {
			err = errors.ErrParsingError.Wrap(err, "invalid user subscription-id")
			s.logger.Error(ctx, "invalid user subscription_id", zap.Error(err))
			return nil, err
		}
	} else {
		param.ThirdPartyID = id
	}
	userSubscriptionDetail, err := s.userSubscriptionPersistance.GetUserSubscriptionDetailsByThirdPartyID(ctx,
		param)
	if err != nil {
		return nil, err
	}
	// receive termination remark from user
	if userSubscriptionDetail.PaymentMethod.Name == "TELEBIRR" {
		userMandate, err := s.userSubscriptionPersistance.GetUserMandateBySubscriptionPaymnetMethodID(ctx,
			userSubscriptionDetail.UserPaymentMethod.ID)
		if err != nil {
			return nil, err
		}
		if userMandate.PaymentProviderMandateID == "" {
			return nil, fmt.Errorf("unable to cancel user subscription")
		}
		_, err = s.telebirrPlatform.CancelDDMSubscription(ctx, telebirr.CancelDDMRequest{
			ID:            userSubscriptionDetail.UserPaymentMethod.ID,
			ReceiverParty: userSubscriptionDetail.Customer.PhoneNumber,
			MandateID:     userMandate.PaymentProviderMandateID,
		})
		if err != nil {
			return nil, err
		}
	}
	if userSubscriptionDetail.PaymentMethod.Name == "ENAT BANK" {
		_, err = s.enatBankPlatform.CancelSubscriptionEnatBank(ctx, enatbank.EBcancelSubscriptionRequest{
			PhoneNumber:       userSubscriptionDetail.Customer.PhoneNumber,
			SubscriptionID:    userSubscriptionDetail.UserPaymentMethod.ID.String(),
			ConversationID:    userSubscriptionDetail.UserPaymentMethod.ID.String(),
			TerminationRemark: userSubscriptionDetail.Remark,
			TerminationDate:   time.Now(),
		})
		if err != nil {
			return nil, err
		}
	}
	_, err = s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:     userSubscriptionDetail.UserPaymentMethod.ID,
			Status: constant.StatusCancelled,
		})
	if err != nil {
		return nil, err
	}
	return s.userSubscriptionPersistance.UpdateUserSubscription(ctx,
		dto.UserSubscription{
			ID:          userSubscriptionDetail.ID,
			Status:      constant.StatusCancelled,
			CancelledAt: time.Now(),
		})
}
func (s *userSubscription) GetUserSubscription(ctx context.Context, id string) (*dto.UserSubscription, error) {
	userSubsID, err := uuid.Parse(id)
	if err != nil {
		err = errors.ErrParsingError.Wrap(err, "invalid user-subscription-id")
		s.logger.Error(ctx, "invalid user-subscription-id", zap.Error(err))
		return nil, err
	}
	return s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx, userSubsID)
}
