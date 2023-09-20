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

func (s *userSubscription) ConfirmCallBack(
	ctx context.Context,
	param enatbank.SubscriptionConfirmationResponse) (*enatbank.EBSubscriptionConfirmationForSystem, error) {
	// get user subscription
	subscriptionMethodID, err := uuid.Parse(param.SubscriptionID)
	if err != nil {
		err = errors.ErrEnatBankInvalidRequest.Wrap(err, "unable to parse subscription method id")
		s.logger.Error(ctx, "unable to parse subscription method id", zap.Error(err))
		return nil, err
	}

	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		s.logger.Error(ctx,
			"Invalid Input", zap.Error(err))
		return nil, err
	}

	subscription, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx, subscriptionMethodID)
	if err != nil {
		return nil, err
	}

	product, err := s.productPersistance.GetProductByID(ctx, subscription.Price.ProductID)
	if err != nil {
		return nil, err
	}

	paymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		StatusCode:               string(constant.StatusProcessing),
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

	sc := dto.SubscriptionPaymentConfirmation{
		Payment:                *paymentIntent,
		PaymentMethodName:      constant.EnatBank,
		UniqueRefNo:            param.BillRefNo,
		TransTime:              param.SubscriptionRequest.RequestDateTime,
		PaymentProviderAccount: s.accountingParams.EnatBankCashInAccount,
		PaymentSucceeded:       constant.StatusBoolNO,
		ReasonFailed:           param.ErrorDescription,
	}

	if param.ErrorCode == "0" {
		sc.PaymentSucceeded = constant.StatusBoolYes
	}

	p, err := s.ConfirmUserSubscriptionPaymentCallBack(ctx, sc)
	if err != nil {
		return nil, err
	}

	return &enatbank.EBSubscriptionConfirmationForSystem{
		AcknowledgementID: p.ID,
	}, nil
}

func (s *userSubscription) ConfirmUserSubscriptionPaymentCallBack(
	ctx context.Context,
	sc dto.SubscriptionPaymentConfirmation) (*dto.PaymentIntent, error) {

	// Get user subscription
	us, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx,
		sc.Payment.UserSubscriptionMethodID)
	if err != nil {
		return nil, err
	}

	uspm, err := s.userSubscriptionPersistance.
		GetUserSubscriptionPaymentMethodByID(ctx, sc.Payment.UserSubscriptionMethodID)
	if err != nil {
		return nil, err
	}

	// failure payment path
	if sc.PaymentSucceeded != constant.StatusBoolYes {
		s.logger.Warn(ctx,
			"subscription payment failed",
			zap.String("user_subscription_id", us.ID.String()),
			zap.String("user_subscription_payment_method_id", sc.Payment.UserSubscriptionMethodID.String()))

		p, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:           sc.Payment.ID,
			StatusCode:   string(constant.StatusFailed),
			ReasonFailed: sc.ReasonFailed,
		})

		if err != nil {
			return nil, err
		}

		if us.TotalCyclesPaid == 0 {
			err = s.RevertUserSubscriptionStatus(ctx, sc.Payment.UserSubscriptionMethodID, us.ID, sc.ReasonFailed)
			if err != nil {
				return nil, err
			}
		}

		return p, nil
	}

	//check if transaction already exist
	exist, err := s.paymentIntent.CheckTransactionExists(ctx, dto.CreateTransaction{
		ProviderTransID: sc.UniqueRefNo,
		PaymentID:       uspm.PaymentMethodID,
	})

	if err != nil {
		return nil, err
	}

	if exist {
		err := errors.ErrBadRequest.New("transaction already exist by the given bill reference number")
		s.logger.Error(ctx,
			"transaction already exist",
			zap.Error(err),
			zap.String("user_subscription_id", us.ID.String()),
			zap.String("user_subscription_payment_method_id", uspm.ID.String()),
			zap.String("bill_ref_no", sc.UniqueRefNo),
		)
		return nil, err
	}

	// check if the customer have active subscription with the same productID
	existingSubscription, ok, err := s.userSubscriptionPersistance.CheckIfCustomerHaveActiveSubscription(ctx,
		dto.GetUserSubscriptionByCustomerIDandProductIDParams{
			CustomerID: us.Customer.ID,
			ProductID:  us.Price.ProductID,
			PriceID:    us.Price.ID,
		})
	if err != nil {
		return nil, err
	}

	if ok {
		_, err := s.CancelUserSubscriptionByID(ctx, *existingSubscription, dto.CancellationDetailsFromUser{
			Feedback: "request a subscription modification",
			Reason:   "upgrade or downgrade user subscription",
		})
		if err != nil {
			s.logger.Error(ctx,
				"cancel user subscription for upgrade or downgrade failed",
				zap.String("existing-subscription", existingSubscription.ID.String()),
			)
		}
	}

	paymentIntent, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:         sc.Payment.ID,
		StatusCode: string(constant.StatusAccountingTransactionPending),
	})

	if err != nil {
		return nil, err
	}

	if us.TotalCyclesPaid != 0 {
		s.cancelDuplicatedSubscriptions(ctx, *us, string(sc.PaymentMethodName))
	}

	// Update user SubscriptionMethod to Active After first payment
	if _, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:     paymentIntent.UserSubscriptionMethodID,
			Status: constant.StatusActive,
		}); err != nil {
		return nil, err
	}

	updateSubscriptionParam := dto.UserSubscription{
		ID:                 us.ID,
		TotalCyclesPaid:    us.TotalCyclesPaid + 1,
		Status:             constant.StatusActive,
		LastPaid:           time.Now(),
		CurrentPeriodStart: time.Now(),
		CurrentPeriodEnd: time.Now().Add(CalculateDurationInHour(
			us.Price.Frequency, us.Price.FrequencyInterval)),
	}

	updateSubscriptionParam.NextPaymentExpected = time.Now().Add(CalculateDurationInHour(
		us.Price.Frequency, us.Price.FrequencyInterval))

	if us.TotalCyclesPaid != 0 && time.Since(us.NextPaymentExpected).Hours() < 24 {
		updateSubscriptionParam.NextPaymentExpected = us.NextPaymentExpected.Add(CalculateDurationInHour(
			us.Price.Frequency, us.Price.FrequencyInterval))
	}

	product, err := s.productPersistance.GetProductByID(ctx, us.Price.ProductID)
	if err != nil {
		return nil, err
	}

	if product.UpgradePolicy == constant.UpgradePolicyAdded && ok {
		updateSubscriptionParam.CurrentPeriodEnd = time.Now().Add(CalculateDurationInHour(
			us.Price.Frequency, us.Price.FrequencyInterval)).
			Add(time.Until(existingSubscription.CurrentPeriodEnd))
		updateSubscriptionParam.NextPaymentExpected = time.Now().Add(CalculateDurationInHour(
			us.Price.Frequency, us.Price.FrequencyInterval)).
			Add(time.Until(existingSubscription.NextPaymentExpected))
	}

	//Update User subscription status
	_, err = s.userSubscriptionPersistance.UpdateUserSubscription(ctx, updateSubscriptionParam)
	if err != nil {
		return nil, err
	}

	merchant, err := s.merchantPersistance.GetMerchantByID(ctx, product.MerchantID)
	if err != nil {
		return nil, err
	}

	//make local the transaction
	trx, err := s.paymentIntent.CreateTransaction(ctx, dto.CreateTransaction{
		ProviderTransID: sc.UniqueRefNo,
		Amount:          paymentIntent.Amount,
		CustomerID:      us.Customer.ID,
		PaymentID:       paymentIntent.ID,
		PaymentMethod:   uspm.PaymentMethodID,
		TransTime:       sc.TransTime,
		Status:          constant.StatusAccountingTransactionPending,
	})

	if err != nil {
		return nil, err
	}

	// make transaction
	accTransaction, err := s.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
		Transaction: accounting_client.Transaction{
			Type:                   accounting_client.TransactionTypeTransfer,
			ProductPaymentID:       paymentIntent.ID.String(),
			Note:                   us.Price.Description,
			PaymentReferenceNumber: trx.ID.String(),
			Detail: map[string]interface{}{
				"customer_id":          us.Customer.ID,
				"customer_phone":       us.Customer.PhoneNumber,
				"user_subscription_id": us.ID,
				"merchant_id":          merchant.ID,
				"amount":               paymentIntent.Amount,
				"payment_method":       uspm.ID,
			},
		},
		Ledgers: []accounting_client.Ledgers{
			{
				AccountID:            merchant.WalletID,
				CreditDebitIndicator: accounting_client.BalanceTypeCredit,
				Amount:               paymentIntent.Amount,
			},
			{
				AccountID:            sc.PaymentProviderAccount,
				CreditDebitIndicator: accounting_client.BalanceTypeDebit,
				Amount:               paymentIntent.Amount,
			},
		},
	})

	if err != nil {
		err = errors.ErrAccountingClientError.Wrap(err, "unable to make transaction on accounting system")
		s.logger.Error(ctx, "unable to make transaction on accounting system", zap.Error(err))
		return nil, err
	}

	// update local the transaction
	_, err = s.paymentIntent.UpdateTransaction(ctx, dto.CreateTransaction{
		ID:              trx.ID,
		ProviderTransID: sc.UniqueRefNo,
		Amount:          paymentIntent.Amount,
		CustomerID:      us.Customer.ID,
		PaymentID:       paymentIntent.ID,
		PaymentMethod:   uspm.PaymentMethodID,
		TransTime:       sc.TransTime,
		Status:          constant.StatusSucceeded,
	})

	if err != nil {
		return nil, err
	}

	paymentIntent, err = s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:                      paymentIntent.ID,
		StatusCode:              string(constant.StatusSucceeded),
		AccountingTransactionID: accTransaction.Data.Transaction.ID,
	})

	if err != nil {
		return nil, err
	}

	err = s.AddUserSubscriptionPaymentEvent(ctx, paymentIntent.ID)
	if err != nil {
		return nil, err
	}

	return paymentIntent, nil
}

func (s *userSubscription) RevertUserSubscriptionStatus(
	ctx context.Context,
	usmID, usID uuid.UUID, reasonFailed string) error {

	_, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:           usmID,
			Status:       constant.StatusFailed,
			ReasonFailed: reasonFailed,
		})
	if err != nil {
		return err
	}

	_, err = s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:     usID,
		Status: constant.StatusPending,
	})

	if err != nil {
		return err
	}

	return nil
}
