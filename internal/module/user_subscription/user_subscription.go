package usersubscription

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"strconv"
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
	if paymentMethod.Status != dto.StatusActive {
		err := errors.ErrBadRequest.New("the payment method is not active")
		s.logger.Error(ctx,
			"the payment method is not active", zap.String("method status", string(paymentMethod.Status)), zap.Error(err))
		return nil, err
	}

	return map[string]func(
		ctx context.Context,
		param dto.CheckoutSubscription,
		subscription dto.UserSubscription,
	) (interface{}, error){
		"ENAT_BANK": s.enatBankCheckout,
		"TELEBIRR":  s.telebirrCheckout,
	}[paymentMethod.Name](ctx, param, *userSubscription)
}

func (s *userSubscription) enatBankCheckout(
	_ context.Context,
	_ dto.CheckoutSubscription,
	_ dto.UserSubscription,
) (interface{}, error) {
	return true, nil
}

func (s *userSubscription) telebirrCheckout(
	ctx context.Context,
	req dto.CheckoutSubscription,
	usersubscription dto.UserSubscription,
) (interface{}, error) {
	if err := req.Validate(); err != nil {
		err := errors.ErrBadRequest.Wrap(err, "Checkout request Data is invalid")
		s.logger.Info(ctx, "Checkout request Data is invalid", zap.Error(err))
		return false, err
	}
	//Check UserSubscription Status if Processing return error already on processes
	userSubscriptionget, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx, usersubscription.ID)
	if err != nil {
		s.logger.Error(ctx, "unable to Get userSubscription By ID", zap.Error(err))
		return false, err
	}
	if userSubscriptionget.Status == dto.SubscriptionStatusFAILED {
		err = errors.ErrBadRequest.Wrap(fmt.Errorf("Error userSubscription is Failed:%v",
			userSubscriptionget.ID), "userSubscription status is Faile")
		s.logger.Error(ctx, "Error userSubscription status is not Active",
			zap.Any("subscriptionID", userSubscriptionget.ID))
		return false, err
	}
	if userSubscriptionget.Status == dto.SubscriptionStatusProcessing {
		err = errors.ErrBadRequest.Wrap(fmt.Errorf("Error userSubscription is on process:%v",
			userSubscriptionget.ID), "userSubscription is on process")
		s.logger.Error(ctx, "userSubscription is on process",
			zap.Any("subscriptionID", userSubscriptionget.ID))
		return false, err
	}
	//TODO: update UserSubscription status to processing
	_, err = s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:                       usersubscription.ID,
		Status:                   dto.SubscriptionStatusProcessing,
		RequirePaymentInitiation: dto.StatusBoolYes,
	})
	if err != nil {
		s.logger.Error(ctx, "unable to Update userSubscription", zap.Error(err))
		return nil, err
	}
	// ToDo: Create UserSubscription payment method
	userSubscriptionPaymentMethod, err := s.userSubscriptionPaymentMethodPersistance.
		CreateUserSubscriptionPaymentMethod(ctx,
			dto.CreateUserSubscriptionMethodsParams{
				UserSubscriptionID: usersubscription.ID,
				PaymentMethodID:    req.PaymentMethod,
			})
	if err != nil {
		s.logger.Error(ctx, "unable to Create userSubscription Payment Method", zap.Error(err))
		return nil, err
	}
	// TODO: Create mandate
	mandate, err := s.mandatePersistance.CreateUserMandate(ctx, userSubscriptionPaymentMethod.ID)
	if err != nil {
		s.logger.Error(ctx, "unable to Create user mandat", zap.Error(err))
		return nil, err
	}
	//TODO: Send CreateMandate Request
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
		err = errors.ErrTelebirrConn.Wrap(err, "telebirr failed to create customer mandate")
		s.logger.Error(ctx, "telebirr failed to create customer mandate", zap.Error(err))
		return false, err
	}
	/*
	   ***************************************************
	   check create mandate Statuses
	   ******************************************************
	*/
	statusCode, err := strconv.Atoi(cm.Body.ResponseCode)
	if err != nil {
		err = errors.ErrParsingError.Wrap(err, "Status code parsing error")
		s.logger.Error(ctx, "Status code parsing error", zap.Error(err))
		return false, err
	}

	if statusCode != 0 {
		err := errors.ErrTelebirrConn.Wrap(err, "Unable to create mandate")
		s.logger.Error(ctx, fmt.Sprintf("response error when creating ddm: description %s", cm.Body.ResponseDesc))

		_, errupdate := s.mandatePersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
			ID:     mandate.ID,
			Status: dto.SubscriptionStatusFAILED,
		})
		if err != nil {
			s.logger.Error(ctx, "unable to Update Mandate Status to Failed", zap.Error(err))
			return false, errupdate
		}
		_, errupdate = s.userSubscriptionPaymentMethodPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:     userSubscriptionPaymentMethod.ID,
				Status: dto.SubscriptionStatusFAILED,
			})
		if err != nil {
			s.logger.Error(ctx, "unable to Update user subscription payment method Status to Failed", zap.Error(err))
			return false, errupdate
		}
		_, errnew := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
			ID:     usersubscription.ID,
			Status: dto.SubscriptionStatusFAILED,
		})
		if errnew != nil {
			return nil, errnew
		}
		return false, err
	}
	//TODO: if imediate response fails update mandate and user subscription payment method status to failed
	//TODO: if successful update mandate and user subscription payment method status to processing
	return cm.Body, nil
}
