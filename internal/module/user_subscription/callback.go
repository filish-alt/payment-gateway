package usersubscription

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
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
		s.logger.Error(ctx, "unable to get user subscription", zap.Error(err))
		return nil, err
	}

	//get user subscription
	subscriptionID, err := uuid.Parse(param.SubscriptionID)
	if err != nil {
		err = errors.ErrEnatBankInvalidRequest.Wrap(err, "unable to parse subscription id")
		s.logger.Error(ctx, "unable to parse subscription id", zap.Error(err))
		return nil, err
	}

	paymentID, err := uuid.Parse(param.ConversationID)
	if err != nil {
		s.logger.Error(ctx, "unable to parse payment id", zap.Error(err))
		return nil, err
	}

	//TODO: get user subscription methods
	subscription, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx, subscriptionID)

	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to get user subscription")
		s.logger.Error(ctx, "unable to get user subscription", zap.Error(err))
		return nil, err
	}

	nextPaymentExpected, err := CalculatePaymentDate(subscription.Subscription.Frequency,
		int(subscription.Subscription.FrequencyInterval),
		subscription.NextPaymentExpected,
	)
	if err != nil {
		s.logger.Error(ctx, "unable to get user subscription", zap.Error(err))
		return nil, err
	}

	// update subscription
	updatedUserSubscription, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:                  subscriptionID,
		Status:              dto.SubscriptionStatusActive,
		TotalCyclesPaid:     subscription.TotalCyclesPaid + 1,
		NextPaymentExpected: nextPaymentExpected,
		LastPaid:            time.Now(),
		CurrentPeriodStart:  time.Now(),
		CurrentPeriodEnd:    subscription.NextPaymentExpected,
	})

	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to get user subscription")
		s.logger.Error(ctx, "unable to get user subscription", zap.Error(err))
		return nil, err
	}

	var branchID uuid.UUID
	if subscription.Subscription.Branch.ID != uuid.Nil {
		branchID = subscription.Subscription.Branch.ID
	}
	// this payment is the first payment then get the payment intent
	newPaymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.PaymentIntent{
		ID:                  paymentID,
		Status:              dto.PaymentStatusSucceeded,
		ThirdPartyPaymentID: uuid.NewString(),
		UserSubscriptionID:  updatedUserSubscription.ID,
		PaymentType:         dto.PaymentTypeRecurring,
		Amount:              subscription.Subscription.Amount,
		CurrencyID:          subscription.Subscription.CurrencyID,
		CallBackURL:         "enatbank call back url",
		ReturnURL:           "checkout page",
		RecurringCycle:      int(subscription.Subscription.RecurringCycle),
		BranchID:            branchID,
		Description:         subscription.Subscription.Description,
		Extra:               "checkout subscription with enat bank",
		Customer:            subscription.Customer,
		BillRefNO:           uuid.NewString(),
		SplitBill:           dto.StatusBoolNO,
	})
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to create payment intent for user subscription")
		s.logger.Error(ctx, "unable to create payment intent for user subscription", zap.Error(err))
		return nil, err
	}

	return &enatbank.EBSubscriptionConfirmationForSystem{
		AcknowledgementID: newPaymentIntent.ID,
	}, nil

}

func CalculatePaymentDate(frequency dto.Frequency, FrequencyInterval int, currentExpectedTime time.Time) (time.Time, error) {

	switch frequency {
	case dto.FrequencyDaily:
		return currentExpectedTime.AddDate(0, 0, FrequencyInterval), nil
	case dto.FrequencyWeekly:
		return currentExpectedTime.AddDate(0, 0, 7*FrequencyInterval), nil
	case dto.FrequencyMonthly:
		return currentExpectedTime.AddDate(0, FrequencyInterval, 0), nil
	case dto.FrequencyYearly:
		return currentExpectedTime.AddDate(FrequencyInterval, 0, 0), nil

	}
	err := errors.ErrBadRequest.New("invalid payment duration provided")
	return time.Time{}, err

}
