package usersubscription

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (s *userSubscription) ConfirmCallBack(ctx context.Context,
	param enatbank.SubscriptionConfirmationResponse) (*enatbank.EBSubscriptionConfirmationForSystem, error) {
	// get user subscription
	subscriptionMethodID, err := uuid.Parse(param.SubscriptionID)
	if err != nil {
		err = errors.ErrEnatBankInvalidRequest.Wrap(err, "unable to parse subscription method id")
		s.logger.Error(ctx, "unable to parse subscription method id", zap.Error(err))
		return nil, err
	}

	if err := param.Validate(); err != nil {
		// error_code Validation required error code is required
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		s.logger.Error(ctx,
			"Invalid Input", zap.Error(err))
		return nil, err
	}

	method, err := s.userSubscriptionPersistance.GetUserSubscriptionPaymentMethodByID(ctx, subscriptionMethodID)
	if err != nil {
		return nil, err
	}

	//check if transaction already exist
	exist, err := s.paymentIntent.CheckTransactionExists(ctx, dto.CreateTransaction{
		ProviderTransID: param.BillRefNo,
		PaymentID:       method.PaymentMethodID,
	})
	if err != nil {
		return nil, err
	}
	if exist {
		err := errors.ErrBadRequest.New("transaction already exist by the given bill reference number")
		s.logger.Error(ctx, "transaction already exist", zap.Error(err), zap.Any("Bil Reference Number:", param.BillRefNo))
		return nil, err
	}

	//get user subscription payment methods
	subscription, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx, subscriptionMethodID)
	if err != nil {
		return nil, err
	}
	existingSubscription, Ok, err := s.userSubscriptionPersistance.CheckIfCustomerHaveActiveSubscription(ctx,
		dto.GetUserSubscriptionByCustomerIDandProductIDParams{
			CustomerID: subscription.Customer.ID,
			ProductID:  subscription.Price.ProductID,
			PriceID:    subscription.Price.ID,
		})
	if err != nil {
		return nil, err
	}
	if Ok {
		_, err := s.CancelUserSubscriptionByID(ctx, *existingSubscription, dto.CancellationDetailsFromUser{
			Feedback: "Good Job",
			Reason:   "Upgrade or Downgrade user subscription",
		})
		if err != nil {
			s.logger.Error(ctx, "cancel user subscription for upgrade failed")
		}
		//cancell the subscription
	}
	product, err := s.productPersistance.GetProductByID(ctx, subscription.Price.ProductID)
	if err != nil {
		return nil, err
	}
	// just incase if the error code is not 0 then send error message to the banks
	if param.ErrorCode != "0" { //nolint:nestif
		// this if condition is nolint because it is complex to reduce nestif lint
		paymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
			StatusCode:               string(constant.StatusFailed),
			ThirdPartyPaymentID:      subscription.ThirdPartyID,
			UserSubscriptionMethodID: subscriptionMethodID,
			PaymentType:              string(dto.PaymentTypeRecurring),
			Amount:                   subscription.Price.Amount,
			CurrencyID:               subscription.Price.CurrencyID,
			CallBackURL:              subscription.CallBackURL,
			ReturnURL:                subscription.ReturnURL,
			BranchID:                 product.BranchID,
			Extra:                    subscription.Extra,
			CustomerID:               subscription.Customer.ID,
			SplitBill:                constant.StatusBoolNO,
			ReasonFailed:             param.ErrorDescription,
		})
		if err != nil {
			return nil, err
		}
		if subscription.TotalCyclesPaid == 0 {
			updateUserSubPaymentMethod, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
				dto.UpdateUserSubscriptionMethodsParams{
					ID:           subscriptionMethodID,
					Status:       constant.StatusFailed,
					ReasonFailed: param.ErrorDescription,
				})
			if err != nil {
				return nil, err
			}
			if _, err = s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
				ID:     updateUserSubPaymentMethod.UserSubscriptionID,
				Status: constant.StatusPending,
			}); err != nil {
				return nil, err
			}

		}

		err = errors.ErrAccountingClientError.New(param.ErrorDescription)
		s.logger.Error(ctx, param.ErrorDescription,
			zap.Error(err),
			zap.String("subscription-method-id", subscriptionMethodID.String()))
		return &enatbank.EBSubscriptionConfirmationForSystem{
			AcknowledgementID: paymentIntent.ID,
		}, nil
	}
	if subscription.TotalCyclesPaid != 0 {
		s.cancelDuplicatedSubscriptions(ctx, *subscription, constant.EnatBank)
	}

	// update subscription method
	updatedMethod, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:     subscriptionMethodID,
			Status: constant.StatusActive,
		})

	if err != nil {
		return nil, err
	}

	updateSubscriptionParam := dto.UserSubscription{
		ID:                 updatedMethod.UserSubscriptionID,
		Status:             constant.StatusActive,
		TotalCyclesPaid:    subscription.TotalCyclesPaid + 1,
		LastPaid:           time.Now(),
		CurrentPeriodStart: time.Now(),
		CurrentPeriodEnd: time.Now().Add(CalculateDurationInHour(
			subscription.Price.Frequency, subscription.Price.FrequencyInterval)),
	}
	updateSubscriptionParam.NextPaymentExpected = time.Now().Add(CalculateDurationInHour(
		subscription.Price.Frequency, subscription.Price.FrequencyInterval))

	if subscription.TotalCyclesPaid != 0 && time.Since(subscription.NextPaymentExpected).Hours() < 24 {
		updateSubscriptionParam.NextPaymentExpected = subscription.NextPaymentExpected.Add(CalculateDurationInHour(
			subscription.Price.Frequency, subscription.Price.FrequencyInterval))
	}
	if product.UpgradePolicy == constant.UpgradePolicyAdded && Ok {
		updateSubscriptionParam.CurrentPeriodEnd = time.Now().Add(CalculateDurationInHour(
			subscription.Price.Frequency, subscription.Price.FrequencyInterval) +
			time.Duration(time.Since(existingSubscription.CurrentPeriodEnd).Hours()))
		updateSubscriptionParam.NextPaymentExpected = time.Now().Add(CalculateDurationInHour(
			subscription.Price.Frequency, subscription.Price.FrequencyInterval) +
			time.Duration(time.Since(existingSubscription.CurrentPeriodEnd).Hours()))
	}
	// update subscription
	updatedUserSubscription, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, updateSubscriptionParam)

	if err != nil {
		return nil, err
	}
	merchant, err := s.merchantPersistance.GetMerchantByID(ctx, product.MerchantID)
	if err != nil {
		return nil, err
	}

	// this payment is the first payment then get the payment intent
	newPaymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		StatusCode:               string(constant.StatusAccountingTransactionPending),
		ThirdPartyPaymentID:      updatedUserSubscription.ThirdPartyID,
		UserSubscriptionMethodID: updatedMethod.ID,
		PaymentType:              string(dto.PaymentTypeRecurring),
		Amount:                   subscription.Price.Amount,
		CurrencyID:               subscription.Price.CurrencyID,
		CallBackURL:              subscription.CallBackURL,
		ReturnURL:                subscription.ReturnURL,
		BranchID:                 product.BranchID,
		Extra:                    subscription.Extra,
		CustomerID:               subscription.Customer.ID,
		SplitBill:                constant.StatusBoolNO,
	})
	if err != nil {
		return nil, err
	}

	// get merchant account
	accTransaction, err := s.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
		Transaction: accounting_client.Transaction{
			Type:                   accounting_client.TransactionTypeTransfer,
			ProductPaymentID:       newPaymentIntent.ID.String(),
			Note:                   subscription.Price.Description,
			PaymentReferenceNumber: param.BillRefNo,
			Detail: map[string]interface{}{
				"customer_id":          subscription.Customer.ID,
				"customer_phone":       subscription.Customer.PhoneNumber,
				"user_subscription_id": subscription.ID,
				"merchant_id":          merchant.ID,
				"amount":               newPaymentIntent.Amount,
				"payment_method":       subscriptionMethodID,
			},
		},
		Ledgers: []accounting_client.Ledgers{
			{
				AccountID:            merchant.WalletID,
				CreditDebitIndicator: accounting_client.BalanceTypeCredit,
				Amount:               param.Amount,
			},
			{
				AccountID:            s.accountingParams.EnatBankCashInAccount,
				CreditDebitIndicator: accounting_client.BalanceTypeDebit,
				Amount:               param.Amount,
			},
		},
	})
	if err != nil {
		err = errors.ErrAccountingClientError.Wrap(err, err.Error())
		s.logger.Error(ctx, err.Error(), zap.Error(err))
		return &enatbank.EBSubscriptionConfirmationForSystem{
			AcknowledgementID: newPaymentIntent.ID,
		}, nil
	}

	//update local the transaction
	updatedPaymentIntent, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:                      newPaymentIntent.ID,
		StatusCode:              string(constant.StatusSucceeded),
		AccountingTransactionID: accTransaction.Data.Transaction.ID,
	})
	if err != nil {
		return nil, err
	}

	//make local the transaction
	_, err = s.paymentIntent.CreateTransaction(ctx, dto.CreateTransaction{
		ProviderTransID: param.BillRefNo,
		Amount:          updatedPaymentIntent.Amount,
		CustomerID:      subscription.Customer.ID,
		PaymentID:       updatedPaymentIntent.ID,
		PaymentMethod:   updatedMethod.PaymentMethodID,
		TransTime:       param.SubscriptionRequest.RequestDateTime,
		Status:          constant.StatusSucceeded,
	})
	if err != nil {
		return nil, err
	}

	return &enatbank.EBSubscriptionConfirmationForSystem{
		AcknowledgementID: newPaymentIntent.ID,
	}, nil

}
