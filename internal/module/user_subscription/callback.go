package usersubscription

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/platform/utils"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (s *userSubscription) ConfirmCallBack(ctx context.Context,
	param enatbank.SubscriptionConfirmationResponse) (*enatbank.EBSubscriptionConfirmationForSystem, error) {

	if err := param.Validate(); err != nil {
		// error_code Validation required error code is required
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		s.logger.Error(ctx,
			"Invalid Input", zap.Error(err))
		return nil, err
	}
	// just incase if the error code is not 0 then send error message to the banks
	if param.ErrorCode != "0" {
		err := errors.ErrEnatBankInvalidRequest.New("invalid error code provided")
		s.logger.Error(ctx, "invalid error code provided", zap.Error(err))
		return nil, err
	}

	//get user subscription
	subscriptionMethodID, err := uuid.Parse(param.SubscriptionID)
	if err != nil {
		err = errors.ErrEnatBankInvalidRequest.Wrap(err, "unable to parse subscription method id")
		s.logger.Error(ctx, "unable to parse subscription method id", zap.Error(err))
		return nil, err
	}

	paymentID, err := uuid.Parse(param.ConversationID)
	if err != nil {
		err = errors.ErrEnatBankInvalidRequest.Wrap(err, "unable to parse payment id")
		s.logger.Error(ctx, "unable to parse payment id", zap.Error(err))
		return nil, err
	}

	//get user subscription payment methods
	subscription, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx, subscriptionMethodID)
	if err != nil {
		return nil, err
	}

	nextPaymentExpected, err := CalculatePaymentDate(subscription.Price.Frequency,
		int(subscription.Price.FrequencyInterval),
		subscription.NextPaymentExpected,
	)
	if err != nil {
		return nil, err
	}

	//check if there is active payment method
	if _, err := s.userSubscriptionPersistance.CancelleActiveUserSubscriptionMethods(ctx,
		subscriptionMethodID, string(constant.StatusCancelling)); err != nil {
		return nil, err
	}

	// TODO: Call cancel subscription to banks

	// update subscription method
	updatedMethod, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:     subscriptionMethodID,
			Status: constant.StatusActive,
		})

	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to get user subscription")
		s.logger.Error(ctx, "unable to get user subscription", zap.Error(err))
		return nil, err
	}

	// update subscription
	updatedUserSubscription, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:                  updatedMethod.UserSubscriptionID,
		Status:              constant.StatusActive,
		TotalCyclesPaid:     subscription.TotalCyclesPaid + 1,
		NextPaymentExpected: nextPaymentExpected,
		LastPaid:            time.Now(),
		CurrentPeriodStart:  time.Now(),
		CurrentPeriodEnd:    nextPaymentExpected,
	})

	if err != nil {
		return nil, err
	}

	product, err := s.productPersistance.GetProductByID(ctx, subscription.Price.ProductID)
	if err != nil {
		return nil, err
	}
	merchant, err := s.merchantPersistance.GetMerchantByID(ctx, product.MerchantID)
	if err != nil {
		return nil, err
	}
	// Generate BillReference
	ref, err := utils.GenerateHash(updatedUserSubscription.ID.String(), 8)
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "error generating BillReference")
		s.logger.Error(ctx, "error generating bill reference number", zap.Error(err))
		return nil, err
	}

	// this payment is the first payment then get the payment intent
	newPaymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:                       paymentID,
		StatusCode:               string(constant.StatusSucceeded),
		ThirdPartyPaymentID:      updatedUserSubscription.ThirdPartyID,
		UserSubscriptionMethodID: updatedMethod.ID,
		PaymentType:              string(dto.PaymentTypeRecurring),
		Amount:                   subscription.Price.Amount,
		CurrencyID:               subscription.Price.CurrencyID,
		CallBackURL:              merchant.CallbackURL,
		BranchID:                 product.BranchID,
		Description:              subscription.Price.Description,
		Extra: map[string]interface{}{
			"Extra": "checkout subscription with enat bank",
		},
		CustomerID: subscription.Customer.ID,
		BillRefNO:  ref,
		SplitBill:  constant.StatusBoolNO,
	})
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to create payment intent for user subscription")
		s.logger.Error(ctx, "unable to create payment intent for user subscription", zap.Error(err))
		return nil, err
	}

	//make the transaction
	_, err = s.paymentIntent.CreateTransaction(ctx, dto.CreateTransaction{
		ProviderTransID: subscription.UserSubscription.ThirdPartyID,
		Amount:          newPaymentIntent.Amount,
		CustomerID:      subscription.UserSubscription.Customer.ID,
		PaymentID:       newPaymentIntent.ID,
		PaymentMethod:   updatedMethod.PaymentMethodID,
		TransTime:       param.SubscriptionRequest.RequestDateTime,
		Status:          dto.PaymentStatusSUCCEEDED,
	})
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to create transaction for user subscription")
		s.logger.Error(ctx, "unable to create transaction for user subscription", zap.Error(err))
		return nil, err
	}

	return &enatbank.EBSubscriptionConfirmationForSystem{
		AcknowledgementID: newPaymentIntent.ID,
	}, nil

}

func CalculatePaymentDate(frequency constant.Frequency,
	FrequencyInterval int, currentExpectedTime time.Time) (time.Time, error) {

	switch frequency {
	case constant.FrequencyDaily:
		return currentExpectedTime.AddDate(0, 0, FrequencyInterval), nil
	case constant.FrequencyWeekly:
		return currentExpectedTime.AddDate(0, 0, 7*FrequencyInterval), nil
	case constant.FrequencyMonthly:
		return currentExpectedTime.AddDate(0, FrequencyInterval, 0), nil
	case constant.FrequencyYearly:
		return currentExpectedTime.AddDate(FrequencyInterval, 0, 0), nil

	}
	err := errors.ErrBadRequest.New("invalid payment duration provided")
	return time.Time{}, err

}
