package paymentintent

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/utils"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentIntent) ConfirmPaymentWithWallet(ctx context.Context,
	payment dto.PaymentIntent,
	_ dto.ConfirmPaymentIntent,
	discount decimal.Decimal,
	paymentMethod dto.PaymentMethod,
) (*dto.PaymentProcessResponse, error) {
	user, exists := utils.GetUserFromContext(ctx)
	if !exists {
		err := errors.ErrAuthError.New("user not authenticated")

		p.logger.Error(ctx, "user not authenticated for wallet subscription checkout")

		return nil, err
	}

	if user.WalletID == "" {
		err := errors.ErrNoRecordFound.New("user wallet does not have wallet id")
		p.logger.Error(ctx, "user does not have wallet id", zap.Error(err))

		return nil, err
	}

	if err := p.userHavesufficientBalance(ctx, user.WalletID, payment.Amount); err != nil {
		p.sendWebsocketMessage(ctx, payment.ID, constant.StatusFailed)
		return nil, err
	}

	hash, err := utils.GenerateHash(payment.ID.String(), 12)
	if err != nil {
		return nil, err
	}

	sc := dto.WebPaymentConfirmation{
		PaymentID:              payment.ID,
		PaymentMethodName:      constant.Wallet,
		PaymentProviderAccount: user.WalletID,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
		UniqueRefNo:            hash,
	}

	confirmation, err := p.ProcessProviderCallback(ctx, sc)
	if err != nil {
		return nil, err
	}

	// Create standardized response for Wallet (confirmation type)
	return &dto.PaymentProcessResponse{
		PaymentID:        payment.ID,
		Type:             constant.PaymentResponseTypeConfirmation,
		ConfirmationData: confirmation,
		Message:          "Payment completed successfully using wallet",
		ProviderData:     sc,
		Success:          true,
	}, nil
}

// userHavesufficientBalance checks if user has sufficient balance for the payment
func (p *paymentIntent) userHavesufficientBalance(ctx context.Context,
	walletID string, amount decimal.Decimal) error {
	account, err := p.acc.GetAccount(ctx, walletID)
	if err != nil {
		err := errors.ErrAccountingClientError.Wrap(err, "accounting")
		p.logger.Error(ctx, "unable to fetch user account", zap.Error(err))

		return err
	}

	if account.Data.Balance.LessThan(amount) {
		err := errors.ErrInsufficientBalance.New("user does not have sufficient balance")
		p.logger.Error(ctx, "user does not have sufficient balance",
			zap.Error(err), zap.String("wallet-id", walletID))

		return err
	}

	return nil
}
