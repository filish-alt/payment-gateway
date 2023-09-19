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
	// just incase if the error code is not 0 then send error message to the banks
	if param.ErrorCode != "0" {
		if _, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:           subscriptionMethodID,
				Status:       constant.StatusFailed,
				ReasonFailed: param.ErrorDescription,
			}); err != nil {
			return nil, err
		}
		err := errors.ErrEnatBankInvalidRequest.New("invalid error code provided")
		s.logger.Error(ctx, "invalid error code provided", zap.Error(err))
		return nil, err
	}

	//get user subscription payment methods
	subscription, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx, subscriptionMethodID)
	if err != nil {
		return nil, err
	}
	ExistingSubscription, Ok, err := s.userSubscriptionPersistance.CheckIfCustomerHaveActiveSubscription(ctx, dto.GetUserSubscriptionByCustomerIDandProductIDParams{
		CustomerID: subscription.Customer.ID,
		ProductID:  subscription.Price.ProductID,
		PriceID:    subscription.Price.ID,
	})
	if err != nil {
		return nil, err
	}
	if Ok {
		s.CancelUserSubscriptionByID(ctx, *ExistingSubscription)
		//cancell the subscription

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
		ID:              updatedMethod.UserSubscriptionID,
		Status:          constant.StatusActive,
		TotalCyclesPaid: subscription.TotalCyclesPaid + 1,
		NextPaymentExpected: subscription.NextPaymentExpected.Add(CalculateDurationInHour(
			subscription.Price.Frequency, subscription.Price.FrequencyInterval)),
		LastPaid:           time.Now(),
		CurrentPeriodStart: time.Now(),
		CurrentPeriodEnd: subscription.NextPaymentExpected.Add(CalculateDurationInHour(
			subscription.Price.Frequency, subscription.Price.FrequencyInterval)),
	}
	updateSubscriptionParam.NextPaymentExpected = time.Now().Add(CalculateDurationInHour(
		subscription.Price.Frequency, subscription.Price.FrequencyInterval))

	if subscription.TotalCyclesPaid != 0 && time.Since(subscription.NextPaymentExpected).Hours() < 24 {
		updateSubscriptionParam.NextPaymentExpected = subscription.NextPaymentExpected.Add(CalculateDurationInHour(
			subscription.Price.Frequency, subscription.Price.FrequencyInterval))
	}
	product, err := s.productPersistance.GetProductByID(ctx, subscription.Price.ProductID)
	if err != nil {
		return nil, err
	}
	if product.UpgradePolicy == constant.UpgradePolicyAdded && Ok {
		updateSubscriptionParam.CurrentPeriodEnd = time.Now().Add(CalculateDurationInHour(
			subscription.Price.Frequency, subscription.Price.FrequencyInterval) + time.Duration(time.Since(ExistingSubscription.CurrentPeriodEnd).Hours()))
		updateSubscriptionParam.NextPaymentExpected = time.Now().Add(CalculateDurationInHour(
			subscription.Price.Frequency, subscription.Price.FrequencyInterval) + time.Duration(time.Since(ExistingSubscription.CurrentPeriodEnd).Hours()))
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
	merchantAccount, err := s.acc.GetAccount(ctx, merchant.WalletID)
	if err != nil {
		err = errors.ErrAccountingClientError.Wrap(err, "unable to get merchant account")
		s.logger.Error(ctx, "unable to get merchant account", zap.Error(err))
		return &enatbank.EBSubscriptionConfirmationForSystem{
			AcknowledgementID: newPaymentIntent.ID,
		}, nil

	}

	// get enatbank account
	enatBankAccount, err := s.acc.GetAccount(ctx, s.accountingParams.EnatBankCashInAccount)
	if err != nil {
		err = errors.ErrAccountingClientError.Wrap(err, "unable to get merchant account")
		s.logger.Error(ctx, "unable to get merchant account", zap.Error(err))
		return &enatbank.EBSubscriptionConfirmationForSystem{
			AcknowledgementID: newPaymentIntent.ID,
		}, nil
	}
	// get merchant account
	accTransaction, err := s.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
		Transaction: accounting_client.Transaction{
			Type:                   accounting_client.TransactionTypeTransfer,
			ProductPaymentID:       newPaymentIntent.ID.String(),
			Note:                   subscription.Price.Description,
			PaymentReferenceNumber: newPaymentIntent.ThirdPartyPaymentID,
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
				AccountID:            merchantAccount.Data.ID,
				CreditDebitIndicator: accounting_client.BalanceTypeCredit,
				Amount:               param.Amount,
			},
			{
				AccountID:            enatBankAccount.Data.ID,
				CreditDebitIndicator: accounting_client.BalanceTypeDebit,
				Amount:               param.Amount,
			},
		},
	})
	if err != nil {
		err = errors.ErrAccountingClientError.Wrap(err, "unable to get merchant account")
		s.logger.Error(ctx, "unable to get merchant account", zap.Error(err))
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
		ProviderTransID: subscription.ThirdPartyID,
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
