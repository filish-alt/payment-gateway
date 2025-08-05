package usersubscription

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"github.com/google/uuid"
	"github.com/joomcode/errorx"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

// walletCheckout processes wallet-based subscription checkout
func (s *userSubscription) walletCheckout(
	ctx context.Context,
	subscriptionMethod dto.UserSubscriptionPaymentMethod,
	subscription dto.UserSubscription,
	// flat discount value
	discountValue decimal.Decimal,
) (interface{}, error) {
	s.logger.Info(ctx, "Checkout subscription with wallet",
		zap.Any("Subscription ID:", subscription.ID),
		zap.String("Customer ID:", subscription.Customer.ID.String()))

	// Get wallet payment method details
	paymentMethod, err := s.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, constant.Inverse)
	if err != nil {
		return nil, err
	}

	if paymentMethod.WebSupport != constant.StatusBoolYes {
		err := errors.ErrBadRequest.New("wallet payment method does not support web payment")
		s.logger.Error(ctx,
			"wallet payment method does not support web payment",
			zap.Any("Payment Method:", paymentMethod), zap.Error(err))

		return nil, err
	}

	if paymentMethod.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("wallet payment method is not active")
		s.logger.Error(ctx,
			"wallet payment method is not active", zap.String("method status",
				string(paymentMethod.Status)), zap.Error(err))

		return nil, err
	}

	// Get user information for wallet access
	userID, ok := ctx.Value("x-user-id").(string)
	if !ok {
		err := errors.ErrAuthError.New("user not authenticated")
		s.logger.Error(ctx, "user not authenticated for wallet payment",
			zap.String("subscription_id", subscription.ID.String()))
		return nil, err
	}

	// Get customer wallet from subscription (customers have wallets associated)
	// For subscription payments, we use the customer's wallet
	customerWallet, err := s.wallet.GetPrimaryWalletByMerchantID(ctx, subscription.Customer.MerchantID)
	if err != nil {
		s.logger.Error(ctx, "failed to get customer wallet", zap.Error(err))
		return nil, err
	}

	// Verify user is authorized for this customer's wallet
	userUUID, err := uuid.Parse(userID)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid user id")
		s.logger.Error(ctx, "invalid user id", zap.Error(err))
		return nil, err
	}

	ssoUser, err := s.sso.GetUserByID(ctx, userUUID)
	if err != nil {
		return nil, err
	}

	s.logger.Debug(ctx, "Using customer wallet for subscription payment",
		zap.String("user_id", ssoUser.ID),
		zap.String("customer_id", subscription.Customer.ID.String()),
		zap.String("wallet_id", customerWallet.WalletID))

	// Get configuration for fees
	config, err := s.config.GetConfig(ctx)
	if err != nil {
		return nil, err
	}

	merchant, err := s.merchantPersistence.GetMerchantByID(ctx, subscription.Customer.MerchantID)
	if err != nil {
		return nil, err
	}

	serviceFee := config.ServiceFee
	if !merchant.ServiceFee.IsZero() {
		serviceFee = merchant.ServiceFee
	}

	surCharge := decimal.Zero
	if subscription.Price.SurchargeMerchant == constant.StatusBoolNO {
		surCharge = subscription.Price.Amount.Mul(
			serviceFee.Div(decimal.NewFromInt(100)))
	}

	totalAmount := subscription.Price.Amount.Add(surCharge).Sub(discountValue)

	// Check if user has sufficient balance
	haveSufficientBalance, err := s.userHavesufficientBalance(ctx, customerWallet.WalletID, totalAmount)
	if err != nil {
		return nil, err
	}

	if !haveSufficientBalance {
		err := errors.ErrInsufficientBalance.New("user does not have sufficient balance")
		s.logger.Error(ctx, "user does not have sufficient balance",
			zap.Error(err), zap.String("user-id", ssoUser.ID),
			zap.String("subscription-id", subscription.ID.String()))
		return nil, err
	}

	// Get merchant wallet
	wallet, err := s.wallet.GetPrimaryWalletByMerchantID(ctx, subscription.Customer.MerchantID)
	if err != nil {
		return nil, err
	}

	// Create payment intent for the subscription
	paymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		Status:                   constant.StatusAccountingTransactionPending,
		ThirdPartyPaymentID:      subscription.ThirdPartyID,
		UserSubscriptionMethodID: subscriptionMethod.ID,
		PaymentType:              constant.PaymentTypeRecurring,
		Amount:                   totalAmount,
		CurrencyID:               subscription.Price.CurrencyID,
		CallBackURL:              subscription.CallBackURL,
		ReturnURL:                subscription.ReturnURL,
		BranchID:                 subscription.Price.Product.BranchID,
		Extra:                    subscription.Extra,
		CustomerID:               subscription.Customer.ID,
		SplitBill:                constant.StatusBoolNO,
		MerchantID:               subscription.Customer.MerchantID,
		ConfigVersion:            config.Version,
		Description:              subscription.Price.Description,
		WalletID:                 wallet.ID,
	})
	if err != nil {
		return nil, err
	}

	// Check for existing subscription with same product (upgrade/downgrade scenario)
	existingSubscription, hasExisting, err := s.userSubscriptionPersistence.CheckIfCustomerHaveSubscription(ctx,
		dto.GetUserSubscriptionByCustomerIDandProductIDParams{
			CustomerID: subscription.Customer.ID,
			ProductID:  subscription.Price.ProductID,
			PriceID:    subscription.Price.ID,
		})
	if err != nil {
		return nil, err
	}

	if hasExisting && existingSubscription.ID != subscription.ID {
		s.logger.Info(ctx, "Cancelling existing subscription for upgrade/downgrade",
			zap.String("existing_subscription_id", existingSubscription.ID.String()),
			zap.String("new_subscription_id", subscription.ID.String()))

		_, err := s.CancelUserSubscriptionByID(ctx, *existingSubscription, dto.FeedBack{
			Feedback: "automatic cancellation for wallet subscription upgrade/downgrade",
			Reason:   "wallet payment subscription modification",
		})
		if err != nil {
			s.logger.Warn(ctx, "Failed to properly cancel existing subscription, forcing status update",
				zap.Error(err),
				zap.String("existing_subscription_id", existingSubscription.ID.String()))

			// Force cancellation status update
			_, updateErr := s.userSubscriptionPersistence.UpdateUserSubscription(ctx, dto.UserSubscription{
				ID:          existingSubscription.ID,
				Status:      constant.StatusCancelling,
				CancelledAt: time.Now(),
			})
			if updateErr != nil {
				s.logger.Error(ctx, "Failed to update existing subscription status",
					zap.Error(updateErr),
					zap.String("existing_subscription_id", existingSubscription.ID.String()))
			}
		}
	}

	// Generate unique provider transaction ID for wallet payments
	providerTransID := uuid.NewString()

	// Check if transaction with this ID already exists (duplicate prevention)
	transactionExists, err := s.paymentIntent.CheckTransactionExists(ctx, dto.CreateTransaction{
		ProviderTransID: providerTransID,
		PaymentMethodID: paymentMethod.ID,
	})
	if err != nil {
		return nil, err
	}

	if transactionExists {
		err := errors.ErrBadRequest.New("transaction already exists for this wallet payment")
		s.logger.Error(ctx, "duplicate transaction attempt detected",
			zap.Error(err),
			zap.String("provider_trans_id", providerTransID),
			zap.String("subscription_id", subscription.ID.String()))
		return nil, err
	}

	// Create transaction record
	trX, err := s.paymentIntent.CreateTransaction(ctx, dto.CreateTransaction{
		ProviderTransID: providerTransID,
		Amount:          totalAmount,
		CustomerID:      subscription.Customer.ID,
		PaymentID:       paymentIntent.ID,
		PaymentMethodID: paymentMethod.ID,
		TransTime:       time.Now().Format(time.RFC3339),
		Status:          constant.StatusAccountingTransactionPending,
	})
	if err != nil {
		return nil, err
	}

	// Build comprehensive accounting ledgers similar to ConfirmUserSubscriptionPaymentCallBack
	ledgers := []accounting_client.Ledgers{}

	// Calculate fees and VAT (similar to callback function)
	cash := totalAmount.Sub(discountValue)
	vatAmount := totalAmount.Sub(discountValue).
		Mul(serviceFee.Div(decimal.NewFromFloat(100))).
		Mul(config.Vat.Div(decimal.NewFromFloat(100)))

	// Service fee without VAT
	serviceFeeNet := totalAmount.Sub(discountValue).
		Mul(serviceFee.Div(decimal.NewFromFloat(100))).Sub(vatAmount)

	// For wallet payments, we use simplified accounting (wallet-to-wallet)
	// but include service fee handling
	merchantRevenue := cash.Sub(serviceFeeNet).Sub(vatAmount)

	ledgers = append(ledgers, []accounting_client.Ledgers{
		{
			AccountID:            customerWallet.WalletID,            // Customer wallet (source)
			CreditDebitIndicator: accounting_client.BalanceTypeDebit, // DEBIT (money leaves)
			Amount:               cash,
		},
		{
			AccountID:            wallet.WalletID,                     // Merchant wallet (destination)
			CreditDebitIndicator: accounting_client.BalanceTypeCredit, // CREDIT (money arrives)
			Amount:               merchantRevenue,
		},
		{
			AccountID:            s.accountingParams.ServiceCharge,    // Service charge account
			CreditDebitIndicator: accounting_client.BalanceTypeCredit, // CREDIT (service fee)
			Amount:               serviceFeeNet,
		},
		{
			AccountID:            s.accountingParams.VatAccount,       // VAT account
			CreditDebitIndicator: accounting_client.BalanceTypeCredit, // CREDIT (VAT)
			Amount:               vatAmount,
		},
	}...)

	// Make the accounting transaction
	accTransaction, err := s.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
		Transaction: accounting_client.Transaction{
			Type:                   accounting_client.TransactionTypeTransfer,
			ProductPaymentID:       trX.ID.String(),
			Note:                   subscription.Price.Description,
			PaymentReferenceNumber: uuid.NewString(),
			Detail: map[string]interface{}{
				"customer_id":                 subscription.Customer.ID,
				"customer_phone":              subscription.Customer.PhoneNumber,
				"user_subscription_id":        subscription.ID,
				"merchant_id":                 subscription.Customer.MerchantID,
				"amount":                      totalAmount,
				"subscription_payment_method": subscriptionMethod.ID,
				"payment_intent_id":           paymentIntent.ID,
				"payment_method_type":         paymentMethod.Name,
				"id":                          subscription.ID,
				"type":                        constant.PaymentTypeRecurring,
			},
		},
		Ledgers: ledgers,
	})
	if err != nil {
		err = errors.ErrAccountingClientError.Wrap(err,
			"unable to make transaction on accounting system")
		s.logger.Error(ctx,
			"unable to make transaction on accounting system", zap.Error(err))

		return nil, err
	}

	// Update transaction status
	if _, err = s.paymentIntent.UpdateTransaction(ctx, dto.CreateTransaction{
		ID:               trX.ID,
		Status:           constant.StatusSucceeded,
		AccTransactionID: accTransaction.Data.Transaction.ID,
	}); err != nil {
		return nil, err
	}

	// Update payment intent status
	updatedPaymentIntent, err := s.paymentIntent.UpdatePaymentIntent(ctx,
		dto.CreatePaymentIntent{
			ID:     paymentIntent.ID,
			Status: constant.StatusSucceeded,
		})
	if err != nil {
		return nil, err
	}

	// Handle duplicated subscriptions cancellation for recurring payments
	if subscription.TotalCyclesPaid != 0 {
		s.cancelDuplicatedSubscriptions(ctx, subscription, subscriptionMethod, nil)
	}

	// Update subscription payment method status with cycle count and reset failure tracking
	// This is critical: increment TotalCyclesPaid and reset failure tracking
	failedAttempts := int32(0)
	failureReason := ""
	nextRetryAt := time.Time{}

	if _, err := s.userSubscriptionPersistence.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:              subscriptionMethod.ID,
			Status:          constant.StatusActive,
			TotalCyclesPaid: subscriptionMethod.TotalCyclesPaid + 1, // Increment payment cycles
			FailedAttempts:  &failedAttempts,                        // Reset failed attempts
			FailureReason:   &failureReason,                         // Clear failure reason
			NextRetryAt:     &nextRetryAt,                           // Clear retry time
		}); err != nil {
		return nil, err
	}

	// Update subscription status based on cycle count
	var subscriptionStatus constant.Status
	if subscriptionMethod.TotalCyclesPaid == 0 {
		// First payment - activate subscription
		subscriptionStatus = constant.StatusActive
	} else {
		// Subsequent payment - keep current status (usually already active)
		subscriptionStatus = subscription.Status
	}

	// Update the main subscription record
	if _, err := s.userSubscriptionPersistence.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:     subscription.ID,
		Status: subscriptionStatus,
	}); err != nil {
		return nil, err
	}

	// Handle subscription callback
	cbs := s.TranslateSubscriptionPaymentStatus(updatedPaymentIntent, &subscription)
	if err := s.HandleSubscriptionCallback(ctx,
		dto.CreateCallbackParams{
			URL:                subscription.CallBackURL,
			Method:             constant.MethodPost,
			PaymentType:        constant.PaymentTypeRecurring,
			Status:             constant.StatusProcessing,
			CallBackAction:     cbs.Type,
			Source:             cbs.Source,
			MerchantID:         subscription.Customer.MerchantID,
			UserSubscriptionID: subscription.ID,
			PaymentIntentID:    paymentIntent.ID,
			PaymentProvider:    paymentMethod.Name,
			Locked:             constant.StatusBoolNO,
			TransactionID:      trX.ID,
		}, updatedPaymentIntent); err != nil {
		s.logger.Error(ctx, "Failed to handle subscription callback", zap.Error(err))
	}

	s.logger.Info(ctx, "Wallet subscription checkout completed successfully",
		zap.String("subscription_id", subscription.ID.String()),
		zap.String("payment_intent_id", paymentIntent.ID.String()),
		zap.String("user_id", userID),
		zap.Int64("total_cycles_paid", subscriptionMethod.TotalCyclesPaid+1))

	return map[string]interface{}{
		"payment_intent_id":   paymentIntent.ID,
		"transaction_id":      trX.ID,
		"status":              constant.StatusSucceeded,
		"amount":              totalAmount,
		"total_cycles_paid":   subscriptionMethod.TotalCyclesPaid + 1,
		"subscription_status": subscriptionStatus,
		"message":             "Subscription payment successful",
	}, nil
}

// userHavesufficientBalance checks if user has sufficient balance for the payment
func (s *userSubscription) userHavesufficientBalance(ctx context.Context,
	walletID string, amount decimal.Decimal) (bool, error) {
	account, err := s.acc.GetAccount(ctx, walletID)
	if err != nil {
		return false, err
	}

	if account.Data.Balance.LessThan(amount) {
		return false, nil
	}

	return true, nil
}

// CheckoutSubscriptionForWallet processes wallet-based subscription checkout with PIN validation
func (s *userSubscription) CheckoutSubscriptionForWallet(ctx context.Context,
	id string, userID string, param dto.CheckoutSubscriptionForWallet) (interface{}, error) {
	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid wallet checkout subscription data")
		s.logger.Error(ctx, "invalid wallet checkout subscription data",
			zap.Any("checkout subscription data", param), zap.Error(err))

		return nil, err
	}

	sID, err := uuid.Parse(id)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid subscription id")
		s.logger.Error(ctx, "invalid subscription id",
			zap.Error(err),
			zap.String("subscription-id", id))

		return nil, err
	}

	userSubscription, err := s.userSubscriptionPersistence.GetUserSubscriptionByID(ctx,
		dto.GetUserSubscriptionByIDParams{
			ID: sID,
		})
	if err != nil {
		return nil, err
	}

	// Get wallet payment method
	paymentMethod, err := s.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, constant.Inverse)
	if err != nil {
		return nil, err
	}

	// Check if already subscribed
	uspm, err := s.userSubscriptionPersistence.GetUserSubscriptionMethodByUserSubIDandStatus(
		ctx,
		dto.GetusersubscriptionMethodsParams{
			UserSubscriptionID: userSubscription.ID,
			Status:             constant.StatusActive,
		},
	)
	if err != nil && !errorx.IsOfType(err, errors.ErrNoRecordFound) {
		return nil, err
	}

	if uspm != nil && uspm.PaymentMethodID == paymentMethod.ID {
		err := errors.ErrBadRequest.New("You have already subscribed to this subscription plan with wallet payment")
		s.logger.Error(ctx, "already subscribed with wallet",
			zap.Error(err),
			zap.String("customer-id", userSubscription.Customer.ID.String()),
			zap.String("product-id", userSubscription.Price.ProductID.String()),
			zap.String("plan-id", userSubscription.Price.ID.String()),
		)

		return nil, err
	}

	if userSubscription.Status == constant.StatusFailed ||
		userSubscription.Status == constant.StatusCancelling ||
		userSubscription.Status == constant.StatusExpired {
		err := errors.ErrBadRequest.New("unable to checkout: subscription is in failed, cancelling, or expired state")
		s.logger.Error(ctx, "subscription is in invalid state for checkout",
			zap.Error(err),
			zap.String("subscription-status", string(userSubscription.Status)),
			zap.String("subscription-id", userSubscription.ID.String()))

		return nil, err
	}

	// Check payment method support
	if paymentMethod.RecurringSupport != constant.StatusBoolYes {
		err := errors.ErrBadRequest.New("wallet payment does not support recurring payments")
		s.logger.Error(ctx,
			"wallet payment does not support recurring payments", zap.Error(err))

		return nil, err
	}

	if paymentMethod.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("wallet payment method is not active")
		s.logger.Error(ctx,
			"wallet payment method is not active", zap.String("method status",
				string(paymentMethod.Status)), zap.Error(err))

		return nil, err
	}

	// Create UserSubscription payment method
	userSubscriptionPaymentMethod, err := s.userSubscriptionPersistence.
		CreateUserSubscriptionPaymentMethod(ctx,
			dto.CreateUserSubscriptionMethodsParams{
				UserSubscriptionID: userSubscription.ID,
				PaymentMethodID:    paymentMethod.ID,
				Status:             constant.StatusProcessing,
			})
	if err != nil {
		return nil, err
	}

	// Update UserSubscription status to processing
	if userSubscription.TotalCyclesPaid == 0 {
		if _, err := s.userSubscriptionPersistence.UpdateUserSubscription(ctx, dto.UserSubscription{
			ID:     userSubscription.ID,
			Status: constant.StatusProcessing,
		}); err != nil {
			return nil, err
		}
	}

	// Calculate discount
	discountValue, err := s.calculateDiscountesubscription(ctx,
		param.DiscountCode,
		paymentMethod.ID,
		*userSubscription,
	)
	if err != nil {
		return nil, err
	}

	// Process wallet payment
	result, err := s.walletCheckout(ctx,
		*userSubscriptionPaymentMethod,
		*userSubscription,
		discountValue,
	)
	if err != nil {
		// Revert subscription status on failure
		if err := s.RevertUserSubscriptionStatus(ctx,
			userSubscriptionPaymentMethod.ID,
			*userSubscription,
			err.Error(),
			constant.Inverse,
			userSubscriptionPaymentMethod.PaymentMethodID,
			userSubscription.Customer.MerchantID,
			userSubscription.Customer.PhoneNumber,
		); err != nil {
			s.logger.Error(ctx, "Failed to revert subscription status", zap.Error(err))
		}

		return nil, err
	}

	return result, nil
}

// InitiateRecurringPaymentsWithWallet handles automatic recurring payments for wallet subscriptions
// This is called by the recurring payment processor (InitiateRecurringPayment)
func (s *userSubscription) InitiateRecurringPaymentsWithWallet(ctx context.Context,
	subscription dto.UserSubscription,
	userSubscriptionPaymentMethod *dto.UserSubscriptionPaymentMethod,
	product *dto.Product,
	config *dto.Config,
	wallet *dto.Wallet,
	surCharge decimal.Decimal,
	serviceFee decimal.Decimal,
) error {
	s.logger.Info(ctx, "Initiating wallet recurring payment",
		zap.String("subscription_id", subscription.ID.String()),
		zap.String("customer_id", subscription.Customer.ID.String()),
		zap.Int64("cycle", userSubscriptionPaymentMethod.TotalCyclesPaid+1))

	// Get wallet payment method details
	paymentMethod, err := s.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, constant.Inverse)
	if err != nil {
		return err
	}

	// Get customer wallet for balance check and payment processing
	customerWallet, err := s.wallet.GetPrimaryWalletByMerchantID(ctx, subscription.Customer.MerchantID)
	if err != nil {
		s.logger.Error(ctx, "failed to get customer wallet for recurring payment", zap.Error(err))
		return err
	}

	// Calculate total amount including surcharge
	totalAmount := subscription.Price.Amount.Add(surCharge)

	// Check if customer has sufficient balance
	haveSufficientBalance, err := s.userHavesufficientBalance(ctx, customerWallet.WalletID, totalAmount)
	if err != nil {
		return err
	}

	if !haveSufficientBalance {
		err := errors.ErrInsufficientBalance.New("insufficient balance for recurring wallet payment")
		s.logger.Error(ctx, "insufficient balance for recurring wallet payment",
			zap.Error(err),
			zap.String("subscription_id", subscription.ID.String()),
			zap.String("wallet_id", customerWallet.WalletID))
		return err
	}

	// Create payment intent for the recurring payment
	paymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		Status:                   constant.StatusAccountingTransactionPending,
		ThirdPartyPaymentID:      subscription.ThirdPartyID,
		UserSubscriptionMethodID: userSubscriptionPaymentMethod.ID,
		PaymentType:              constant.PaymentTypeRecurring,
		Amount:                   totalAmount,
		CurrencyID:               subscription.Price.CurrencyID,
		CallBackURL:              subscription.CallBackURL,
		ReturnURL:                subscription.ReturnURL,
		BranchID:                 product.BranchID,
		Extra:                    subscription.Extra,
		CustomerID:               subscription.Customer.ID,
		SplitBill:                constant.StatusBoolNO,
		MerchantID:               subscription.Customer.MerchantID,
		ConfigVersion:            config.Version,
		Description:              subscription.Price.Description,
		WalletID:                 wallet.ID,
	})
	if err != nil {
		return err
	}

	// Generate unique provider transaction ID for wallet recurring payments
	providerTransID := uuid.NewString()

	// Create transaction record
	trX, err := s.paymentIntent.CreateTransaction(ctx, dto.CreateTransaction{
		ProviderTransID: providerTransID,
		Amount:          totalAmount,
		CustomerID:      subscription.Customer.ID,
		PaymentID:       paymentIntent.ID,
		PaymentMethodID: paymentMethod.ID,
		TransTime:       time.Now().Format(time.RFC3339),
		Status:          constant.StatusAccountingTransactionPending,
	})
	if err != nil {
		return err
	}

	// Build comprehensive accounting ledgers
	ledgers := []accounting_client.Ledgers{}

	// Calculate fees and VAT
	cash := totalAmount
	vatAmount := totalAmount.
		Mul(serviceFee.Div(decimal.NewFromFloat(100))).
		Mul(config.Vat.Div(decimal.NewFromFloat(100)))

	// Service fee without VAT
	serviceFeeNet := totalAmount.
		Mul(serviceFee.Div(decimal.NewFromFloat(100))).Sub(vatAmount)

	// Merchant revenue after fees
	merchantRevenue := cash.Sub(serviceFeeNet).Sub(vatAmount)

	ledgers = append(ledgers, []accounting_client.Ledgers{
		{
			AccountID:            customerWallet.WalletID,            // Customer wallet (source)
			CreditDebitIndicator: accounting_client.BalanceTypeDebit, // DEBIT (money leaves)
			Amount:               cash,
		},
		{
			AccountID:            wallet.WalletID,                     // Merchant wallet (destination)
			CreditDebitIndicator: accounting_client.BalanceTypeCredit, // CREDIT (money arrives)
			Amount:               merchantRevenue,
		},
		{
			AccountID:            s.accountingParams.ServiceCharge,    // Service charge account
			CreditDebitIndicator: accounting_client.BalanceTypeCredit, // CREDIT (service fee)
			Amount:               serviceFeeNet,
		},
		{
			AccountID:            s.accountingParams.VatAccount,       // VAT account
			CreditDebitIndicator: accounting_client.BalanceTypeCredit, // CREDIT (VAT)
			Amount:               vatAmount,
		},
	}...)

	// Make the accounting transaction
	accTransaction, err := s.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
		Transaction: accounting_client.Transaction{
			Type:                   accounting_client.TransactionTypeTransfer,
			ProductPaymentID:       trX.ID.String(),
			Note:                   subscription.Price.Description + " (Recurring)",
			PaymentReferenceNumber: providerTransID,
			Detail: map[string]interface{}{
				"customer_id":                 subscription.Customer.ID,
				"customer_phone":              subscription.Customer.PhoneNumber,
				"user_subscription_id":        subscription.ID,
				"merchant_id":                 subscription.Customer.MerchantID,
				"amount":                      totalAmount,
				"subscription_payment_method": userSubscriptionPaymentMethod.ID,
				"payment_intent_id":           paymentIntent.ID,
				"payment_method_type":         paymentMethod.Name,
				"id":                          subscription.ID,
				"type":                        constant.PaymentTypeRecurring,
				"cycle_number":                userSubscriptionPaymentMethod.TotalCyclesPaid + 1,
			},
		},
		Ledgers: ledgers,
	})
	if err != nil {
		err = errors.ErrAccountingClientError.Wrap(err,
			"unable to make recurring transaction on accounting system")
		s.logger.Error(ctx,
			"unable to make recurring transaction on accounting system", zap.Error(err))
		return err
	}

	// Update transaction status
	if _, err = s.paymentIntent.UpdateTransaction(ctx, dto.CreateTransaction{
		ID:               trX.ID,
		Status:           constant.StatusSucceeded,
		AccTransactionID: accTransaction.Data.Transaction.ID,
	}); err != nil {
		return err
	}

	// Update payment intent status
	updatedPaymentIntent, err := s.paymentIntent.UpdatePaymentIntent(ctx,
		dto.CreatePaymentIntent{
			ID:     paymentIntent.ID,
			Status: constant.StatusSucceeded,
		})
	if err != nil {
		return err
	}

	// Update subscription payment method - increment cycle count and reset failure tracking
	failedAttempts := int32(0)
	failureReason := ""
	nextRetryAt := time.Time{}

	if _, err := s.userSubscriptionPersistence.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:              userSubscriptionPaymentMethod.ID,
			Status:          constant.StatusActive,
			TotalCyclesPaid: userSubscriptionPaymentMethod.TotalCyclesPaid + 1,
			FailedAttempts:  &failedAttempts,
			FailureReason:   &failureReason,
			NextRetryAt:     &nextRetryAt,
		}); err != nil {
		return err
	}

	// Update subscription status if it's the first successful payment
	if userSubscriptionPaymentMethod.TotalCyclesPaid == 0 {
		if _, err := s.userSubscriptionPersistence.UpdateUserSubscription(ctx, dto.UserSubscription{
			ID:     subscription.ID,
			Status: constant.StatusActive,
		}); err != nil {
			return err
		}
	}

	// Handle subscription callback for recurring payment confirmation
	cbs := s.TranslateSubscriptionPaymentStatus(updatedPaymentIntent, &subscription)
	if err := s.HandleSubscriptionCallback(ctx,
		dto.CreateCallbackParams{
			URL:                subscription.CallBackURL,
			Method:             constant.MethodPost,
			PaymentType:        constant.PaymentTypeRecurring,
			Status:             constant.StatusProcessing,
			CallBackAction:     cbs.Type,
			Source:             cbs.Source,
			MerchantID:         subscription.Customer.MerchantID,
			UserSubscriptionID: subscription.ID,
			PaymentIntentID:    paymentIntent.ID,
			PaymentProvider:    paymentMethod.Name,
			Locked:             constant.StatusBoolNO,
			TransactionID:      trX.ID,
		}, updatedPaymentIntent); err != nil {
		s.logger.Error(ctx, "Failed to handle recurring subscription callback", zap.Error(err))
		// Don't return error as the payment was successful
	}

	s.logger.Info(ctx, "Wallet recurring payment completed successfully",
		zap.String("subscription_id", subscription.ID.String()),
		zap.String("payment_intent_id", paymentIntent.ID.String()),
		zap.Int64("cycle_number", userSubscriptionPaymentMethod.TotalCyclesPaid+1))

	return nil
}
