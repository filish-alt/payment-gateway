package paymentintent

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (p *paymentIntent) ConfirmPaymentIntentForWallet(ctx context.Context,
	paymentID, userID string, param dto.ConfirmPaymentIntentForWallet) (interface{}, error) {
	paymentMethod, err := p.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, constant.Wallet)
	if err != nil {
		return nil, err
	}

	if paymentMethod.WebSupport != constant.StatusBoolYes {
		err := errors.ErrBadRequest.New("the payment method does not support web payment")
		p.logger.Error(ctx,
			"the payment method does not support web payment",
			zap.Any("Payment Method:", paymentMethod), zap.Error(err))

		return nil, err
	}

	if paymentMethod.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("the payment method is not active")
		p.logger.Error(ctx,
			"the payment method is not active", zap.String("method status",
				string(paymentMethod.Status)), zap.Error(err))

		return nil, err
	}

	pID, err := uuid.Parse(paymentID)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid payment id")
		p.logger.Error(ctx,
			"Invalid Input", zap.Error(err))

		return nil, err
	}

	payment, err := p.paymentPersistence.GetPaymentIntentDetail(ctx, pID, uuid.Nil)
	if err != nil {
		return nil, err
	}

	if payment.Status == constant.StatusProcessing {
		err := errors.ErrBadRequest.New("your request is being processed")
		p.logger.Error(ctx, "payment is on process",
			zap.Any("payment-id", payment.ID), zap.Error(err))

		return nil, err
	}

	if payment.Status != constant.StatusPending {
		err := errors.ErrBadRequest.New("the request has already been completed,cancelled, or has expired")
		p.logger.Error(ctx, "the request has already been completed,cancelled, or has expired",
			zap.Any("payment-id", payment.ID), zap.Error(err))

		return nil, err
	}

	user, err := p.userPersistence.GetUserByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	if user.WalletID == "" {
		err := errors.ErrNoRecordFound.New("user wallet does not have wallet id")
		p.logger.Error(ctx, "user does not have wallet id", zap.Error(err))

		return nil, err
	}

	haveSufficientBalance, err := p.userHavesufficientBalance(ctx, user.WalletID, payment.Amount)
	if err != nil {
		return nil, err
	}

	if !haveSufficientBalance {
		err := errors.ErrInsufficientBalance.New("user does not have sufficient balance")
		p.logger.Error(ctx, "user does not have sufficient balance",
			zap.Error(err), zap.String("user-id", user.SsoID))

		return nil, err
	}

	merchant, err := p.merchantPersistence.GetMerchantByID(ctx, payment.MerchantID)
	if err != nil {
		return nil, err
	}

	discountValue, err := p.calculateDiscountWeb(ctx, param.DiscountCode,
		paymentMethod.ID, *payment)
	if err != nil {
		return nil, err
	}

	if _, err := p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:              payment.ID,
		Status:          constant.StatusAccountingTransactionPending,
		PaymentMethodID: paymentMethod.ID,
		TransTime:       time.Now().Format(time.RFC3339),
		ProviderTransID: uuid.NewString(),
	}); err != nil {
		return nil, err
	}

	account, _, err := p.account.GetAccount(ctx, merchant.ID, "")
	if err != nil {
		return nil, err
	}

	if account == nil {
		err := errors.ErrNoRecordFound.New("account not found")
		p.logger.Error(ctx, "account not found", zap.Error(err))

		return nil, err
	}

	wallet, err := p.getTargetWallet(ctx, merchant.ID, payment.WalletID)
	if err != nil {
		return nil, err
	}

	cash := payment.Amount.Sub(discountValue)
	ledgers := []accounting_client.Ledgers{}
	ledgers = append(ledgers, []accounting_client.Ledgers{
		{
			AccountID:            user.WalletID,                      // User wallet (source)
			CreditDebitIndicator: accounting_client.BalanceTypeDebit, // DEBIT (money leaves)
			Amount:               cash,
		},
		{
			AccountID:            wallet.WalletID,                     // Merchant wallet (destination)
			CreditDebitIndicator: accounting_client.BalanceTypeCredit, // CREDIT (money arrives)
			Amount:               cash,
		},
	}...)

	accTransaction := &accounting_client.MakeTransactionResponse{}
	if payment.Status == constant.StatusAccountingTransactionPending {
		accTransaction, err = p.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
			Transaction: accounting_client.Transaction{
				Type:                   accounting_client.TransactionTypeTransfer,
				ProductPaymentID:       payment.ID.String(),
				Note:                   payment.Description,
				PaymentReferenceNumber: uuid.NewString(),
				Detail: map[string]interface{}{
					"customer_id":         payment.Customer.ID,
					"customer_phone":      payment.Customer.PhoneNumber,
					"payment_intent_id":   payment.ID,
					"merchant_id":         merchant.ID,
					"amount":              payment.Amount,
					"payment_method_id":   paymentMethod.ID,
					"payment_method_type": paymentMethod.Name,
					"payment_method_logo": paymentMethod.Logo,
					"id":                  payment.ID,
					"type":                constant.PaymentTypeOneTime,
				},
			},
			Ledgers: ledgers,
		})
		if err != nil {
			err = errors.ErrAccountingClientError.Wrap(err,
				"unable to make transaction on accounting system")
			p.logger.Error(ctx,
				"unable to make transaction on accounting system", zap.Error(err))

			return nil, err
		}
	}

	pi, err := p.paymentPersistence.UpdatePaymentIntent(ctx,
		dto.CreatePaymentIntent{
			ID:               payment.ID,
			Status:           constant.StatusSucceeded,
			AccTransactionID: accTransaction.Data.Transaction.ID,
		})
	if err != nil {
		return nil, err
	}

	cbs := p.TranslatePaymentStatus(*pi)

	if err := p.HandleOnetimeCallback(ctx, dto.CreateCallbackParams{
		URL:             pi.CallBackURL,
		Method:          constant.MethodPost,
		PaymentType:     pi.PaymentType,
		Status:          constant.StatusProcessing,
		CallBackAction:  cbs.Type,
		Source:          cbs.Source,
		MerchantID:      pi.MerchantID,
		PaymentIntentID: pi.ID,
		PaymentProvider: paymentMethod.Name,
		Locked:          constant.StatusBoolNO,
	}, payment); err != nil {
		return nil, err
	}

	return nil, nil //nolint:nilnil
}
