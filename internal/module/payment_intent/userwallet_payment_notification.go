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

func (b *paymentIntent) userWalletPaymentConfirmation(ctx context.Context,
	sc dto.WebPaymentConfirmation) error {
	if sc.PaymentSucceeded != constant.StatusBoolYes {
		_, err := b.userWalletPersistence.UpdateTopupPaymentIntent(ctx,
			dto.UpdateTopupPaymentIntent{
				ID:           sc.PaymentID,
				Status:       constant.StatusFailed,
				ReasonFailed: sc.ReasonFailed,
			})
		if err != nil {
			return err
		}
		// Todo: send failed callback
		return nil
	}

	pm, err := b.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, sc.PaymentMethodName)
	if err != nil {
		return err
	}

	checkPayment, err := b.userWalletPersistence.GetTopupPaymentIntentByID(ctx, sc.PaymentID)
	if err != nil {
		return err
	}

	if checkPayment.Status != constant.StatusProcessing {
		err := errors.ErrBadRequest.New("transaction already exist by the given bill reference number")
		b.logger.Error(ctx,
			"transaction already exist",
			zap.Error(err),
			zap.String("topup_payment_intents_id", sc.PaymentID.String()),
			zap.String("payment_method_id", pm.ID.String()),
			zap.String("bill_ref_no", sc.UniqueRefNo),
		)

		return err
	}

	if checkPayment.ProviderID != "" {
		err := errors.ErrBadRequest.New(
			"payment is already processed by third party by this unique id")
		b.logger.Error(ctx,
			"invalid payment status",
			zap.Error(err),
			zap.String("", string(checkPayment.Status)),
			zap.String("third-party-payment-id", checkPayment.ProviderID),
		)
	}

	if _, err := b.userWalletPersistence.UpdateTopupPaymentIntent(ctx,
		dto.UpdateTopupPaymentIntent{
			ID:         checkPayment.ID,
			Status:     constant.StatusAccountingTransactionPending,
			ProviderID: sc.UniqueRefNo,
		}); err != nil {
		return err
	}

	uID, err := uuid.Parse(checkPayment.UserID)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "invalid id")
		b.logger.Error(ctx, "error while parese user id", zap.Error(err),
			zap.Any("user-id", uID))

		return err
	}

	userSSO, err := b.sso.GetUserByID(ctx, uID)
	if err != nil {
		return err
	}

	user, err := b.userPersistence.GetUserByID(ctx, checkPayment.UserID)
	if err != nil {
		return err
	}

	ledgers := []accounting_client.Ledgers{}

	cash := checkPayment.Amount
	ledgers = append(ledgers, []accounting_client.Ledgers{
		{
			AccountID:            sc.PaymentProviderAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeDebit,
			Amount:               cash,
		},
		{
			AccountID:            user.WalletID,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               cash,
		},
	}...)

	_, err = b.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
		Transaction: accounting_client.Transaction{
			Type:                   accounting_client.TransactionTypeDeposit,
			ProductPaymentID:       checkPayment.ID.String(),
			Note:                   string(checkPayment.PaymentReason),
			PaymentReferenceNumber: sc.UniqueRefNo,
			Detail: map[string]interface{}{
				"user_id":             user.ID,
				"customer_phone":      userSSO.Phone,
				"payment_intent_id":   checkPayment.ID,
				"amount":              checkPayment.Amount,
				"payment_method_id":   pm.ID,
				"payment_method_type": pm.Name,
				"payment_method_logo": pm.Logo,
				"id":                  checkPayment.ID,
				"type":                constant.PaymentTypeTopUp,
			},
		},
		Ledgers: ledgers,
	})
	if err != nil {
		err = errors.ErrAccountingClientError.Wrap(err,
			"unable to make transaction on accounting system")
		b.logger.Error(ctx,
			"unable to make transaction on accounting system", zap.Error(err))

		return err
	}

	payment, err := b.userWalletPersistence.UpdateTopupPaymentIntent(ctx,
		dto.UpdateTopupPaymentIntent{
			ID:     checkPayment.ID,
			Status: constant.StatusSucceeded,
		})
	if err != nil {
		return err
	}

	b.sendWebsocketMessage(ctx, payment.ID, constant.StatusSucceeded)

	return nil
}
func (p *paymentIntent) ConfirmPaymentIntentForWallet(ctx context.Context,
	paymentID, userID string, param dto.ConfirmPaymentIntentForWallet) (interface{}, error) {
	paymentMethod, err := p.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, constant.Inverse)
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
		ID:     payment.ID,
		Status: constant.StatusAccountingTransactionPending,
	}); err != nil {
		return nil, err
	}

	trX, err := p.paymentPersistence.CreateTransaction(ctx, dto.CreateTransaction{
		ProviderTransID: uuid.NewString(),
		Amount:          payment.Amount,
		CustomerID:      payment.Customer.ID,
		PaymentID:       payment.ID,
		PaymentMethodID: paymentMethod.ID,
		TransTime:       time.Now().Format(time.RFC3339),
		Status:          constant.StatusAccountingTransactionPending,
	})
	if err != nil {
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
	if trX.Status == constant.StatusAccountingTransactionPending {
		accTransaction, err = p.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
			Transaction: accounting_client.Transaction{
				Type:                   accounting_client.TransactionTypeTransfer,
				ProductPaymentID:       trX.ID.String(),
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

	if _, err = p.paymentPersistence.UpdateTransaction(ctx, dto.CreateTransaction{
		ID:               trX.ID,
		Status:           constant.StatusSucceeded,
		AccTransactionID: accTransaction.Data.Transaction.ID,
	}); err != nil {
		return nil, err
	}

	pi, err := p.paymentPersistence.UpdatePaymentIntent(ctx,
		dto.CreatePaymentIntent{
			ID:     payment.ID,
			Status: constant.StatusSucceeded,
		})
	if err != nil {
		return nil, err
	}

	cbs := p.TranslatePaymentStatus(pi)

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
		TransactionID:   trX.ID,
	}, payment); err != nil {
		return nil, err
	}

	return nil, nil //nolint:nilnil
}
