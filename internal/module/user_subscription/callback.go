package usersubscription

import (
	"context"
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

	//get user subscription payment methods
	subscription, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx, subscriptionID)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to get user subscription")
		s.logger.Error(ctx, "unable to get user subscription", zap.Error(err))
		return nil, err
	}

	//check if there is active payment method
	activeMethods, err := s.userSubscriptionPersistance.GetActiveUserSubscriptionMethods(ctx,
		subscription.UserSubscription.ID)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to get active user subscription methods")
		s.logger.Error(ctx, "unable to get active user subscription methods", zap.Error(err))
		return nil, err
	}

	for _, v := range activeMethods {
		//check if there is active payment method
		_, err := s.userSubscriptionPersistance.UpdateActiveMethod(ctx, v.ID)
		if err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to update active user subscription methods")
			s.logger.Error(ctx, "unable to update active user subscription methods", zap.Error(err))
			return nil, err
		}

	}
	// TODO: Call cancel subscription to banks

	// update subscription method
	updatedMethod, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:     subscriptionID,
			Status: dto.SubscriptionStatusActive,
		})

	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to get user subscription")
		s.logger.Error(ctx, "unable to get user subscription", zap.Error(err))
		return nil, err
	}

	//calculate nxt payment expected time
	if time.Since(subscription.UserSubscription.NextPaymentExpected).Hours() > 24 {
		subscription.UserSubscription.NextPaymentExpected = time.Now()
	}
	duration, err := CalculateDurationInHour(subscription.UserSubscription.Subscription.Frequency,
		subscription.UserSubscription.Subscription.FrequencyInterval,
	)
	if err != nil {
		s.logger.Error(ctx, "unable to calculate next expected time", zap.Error(err))
		return nil, err
	}

	// update subscription
	updatedUserSubscription, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:                  updatedMethod.UserSubscriptionID,
		Status:              dto.SubscriptionStatusActive,
		TotalCyclesPaid:     subscription.UserSubscription.TotalCyclesPaid + 1,
		NextPaymentExpected: subscription.UserSubscription.NextPaymentExpected.Add(duration),
		LastPaid:            time.Now(),
		CurrentPeriodStart:  time.Now(),
		CurrentPeriodEnd:    subscription.UserSubscription.NextPaymentExpected,
	})

	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to get user subscription")
		s.logger.Error(ctx, "unable to get user subscription", zap.Error(err))
		return nil, err
	}

	var branchID uuid.UUID
	if subscription.UserSubscription.Subscription.Branch.ID != uuid.Nil {
		branchID = subscription.UserSubscription.Subscription.Branch.ID
	}
	// this payment is the first payment then get the payment intent
	newPaymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:                       paymentID,
		StatusCode:               string(dto.PaymentStatusSUCCEEDED),
		ThirdPartyPaymentID:      updatedUserSubscription.ThirdPartyID,
		UserSubscriptionMethodID: updatedMethod.ID,
		PaymentType:              string(dto.PaymentTypeRecurring),
		Amount:                   subscription.UserSubscription.Subscription.Amount,
		CurrencyID:               subscription.UserSubscription.Subscription.CurrencyID,
		CallBackURL:              subscription.UserSubscription.Subscription.Merchant.CallbackURL,
		RecurringCycle:           int(subscription.UserSubscription.Subscription.RecurringCycle),
		BranchID:                 branchID,
		Description:              subscription.UserSubscription.Subscription.Description,
		Extra: map[string]interface{}{
			"Extra": "checkout subscription with enat bank",
		},
		CustomerID: subscription.UserSubscription.Customer.ID,
		BillRefNO:  utils.GenerateCustomRandomString("abcdefghijk", 8),
		SplitBill:  dto.StatusBoolNO,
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
