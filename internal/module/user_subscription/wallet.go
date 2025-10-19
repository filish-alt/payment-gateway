package usersubscription

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/utils"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (s *userSubscription) walletCheckout(
	ctx context.Context,
	subscriptionMethod dto.UserSubscriptionPaymentMethod,
	subscription dto.UserSubscription,
	// flat discount value
	_ decimal.Decimal,
) (*dto.SubscriptionProcessResponse, error) {
	s.logger.Info(ctx, "Checkout subscription with wallet",
		zap.Any("Subscription ID:", subscription.ID),
		zap.String("Customer ID:", subscription.Customer.ID.String()))

	user, exists := utils.GetUserFromContext(ctx)
	if !exists {
		err := errors.ErrAuthError.New("user not authenticated")

		s.logger.Error(ctx, "user not authenticated for wallet subscription checkout")

		return nil, err
	}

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
		surCharge = subscription.Price.Amount.
			Mul(serviceFee.
				Div(decimal.NewFromInt(100)),
			)
	}

	if user.WalletID == "" {
		err := errors.ErrBadRequest.New("user wallet not found")
		s.logger.Error(ctx, "user wallet not found", zap.Error(err))

		return nil, err
	}

	// Check if user has sufficient balance
	if err := s.userHavesufficientBalance(
		ctx,
		user.WalletID,
		subscription.Price.Amount.Add(surCharge),
	); err != nil {
		return nil, err
	}

	// Get merchant wallet for receiving payments
	merchantWallet, err := s.wallet.GetPrimaryWalletByMerchantID(ctx, subscription.Customer.MerchantID)
	if err != nil {
		return nil, err
	}

	// Generate unique bill reference
	ref, err := utils.GenerateHash(uuid.NewString()+subscriptionMethod.ID.String()+time.Now().String(), 8)
	if err != nil {
		s.logger.Error(ctx, "failed to generate payment reference", zap.Error(err))
		return nil, errors.ErrInternalServerError.Wrap(err, "failed to generate payment reference")
	}

	// Create payment intent for the subscription
	paymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		Status:                   constant.StatusProcessing,
		ThirdPartyPaymentID:      subscription.ThirdPartyID,
		UserSubscriptionMethodID: subscriptionMethod.ID,
		PaymentType:              constant.PaymentTypeRecurring,
		Amount:                   subscription.Price.Amount.Add(surCharge),
		CurrencyID:               subscription.Price.CurrencyID,
		CallBackURL:              subscription.CallBackURL,
		ReturnURL:                subscription.ReturnURL,
		Extra:                    subscription.Extra,
		CustomerID:               subscription.Customer.ID,
		SplitBill:                constant.StatusBoolNO,
		MerchantID:               subscription.Customer.MerchantID,
		ConfigVersion:            config.Version,
		Description:              subscription.Price.Description,
		WalletID:                 merchantWallet.ID,
		BillRefNO:                ref,
	})
	if err != nil {
		return nil, err
	}

	hash, err := utils.GenerateHash(subscriptionMethod.ID.String(), 12)
	if err != nil {
		return nil, err
	}

	sc := dto.SubscriptionPaymentConfirmation{
		Payment:                *paymentIntent,
		PaymentMethodName:      constant.Wallet,
		PaymentProviderAccount: user.WalletID,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
		UniqueRefNo:            hash,
	}

	confirmation, err := s.ConfirmUserSubscriptionPaymentCallBack(ctx, sc, nil, false)
	if err != nil {
		return nil, err
	}

	// Create standardized response for Wallet subscription (confirmation type)
	return &dto.SubscriptionProcessResponse{
		SubscriptionID:   subscription.ID,
		Type:             constant.SubscriptionResponseTypeConfirmation,
		ConfirmationData: confirmation,
		Message:          "Subscription activated successfully using wallet",
		ProviderData:     sc,
		Success:          true,
	}, nil
}

// userHavesufficientBalance checks if user has sufficient balance for the payment
func (s *userSubscription) userHavesufficientBalance(ctx context.Context,
	walletID string, amount decimal.Decimal) error {
	account, err := s.acc.GetAccount(ctx, walletID)
	if err != nil {
		err := errors.ErrAccountingClientError.Wrap(err, "accounting")
		s.logger.Error(ctx, "unable to fetch user account", zap.Error(err))

		return err
	}

	if account.Data.Balance.LessThan(amount) {
		err := errors.ErrInsufficientBalance.New("user does not have sufficient balance")
		s.logger.Error(ctx, "user does not have sufficient balance",
			zap.Error(err), zap.String("wallet-id", walletID))

		return err
	}

	return nil
}

// InitiateRecurringPaymentsWithWallet handles automatic recurring payments for wallet subscriptions
// This is called by the recurring payment processor (InitiateRecurringPayment)
func (s *userSubscription) InitiateRecurringPaymentsWithWallet(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	subscription dto.UserSubscription,
) error {
	user, err := s.sso.GetUserByPhone(ctx, paymentIntent.Customer.PhoneNumber)
	if err != nil {
		return err
	}

	customer, err := s.userPersistence.GetUserByID(ctx, user.ID)
	if err != nil {
		return err
	}

	hash, err := utils.GenerateHash(paymentIntent.ID.String(), 12)
	if err != nil {
		return err
	}

	sc := dto.SubscriptionPaymentConfirmation{
		Payment:                paymentIntent,
		PaymentMethodName:      constant.Wallet,
		PaymentProviderAccount: customer.WalletID,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
		UniqueRefNo:            hash,
	}

	// Check if user has sufficient balance
	if err := s.userHavesufficientBalance(
		ctx,
		customer.WalletID,
		paymentIntent.Amount,
	); err != nil {
		return err
	}

	_, err = s.ConfirmUserSubscriptionPaymentCallBack(ctx, sc, nil, false)

	return err
}
