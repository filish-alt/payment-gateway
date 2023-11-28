package paymentintent

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (p *paymentintent) webPaymentConfirmation(ctx context.Context,
	sc dto.WebPaymentConfirmation) (*dto.PaymentIntent, error) {

	if sc.PaymentSucceeded != constant.StatusBoolYes {
		p.logger.Warn(ctx,
			"web payment notification failed",
			zap.String("payment-intent-id", sc.PaymentID.String()))

		payment, err := p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:           sc.PaymentID,
			Status:       constant.StatusFailed,
			ReasonFailed: sc.ReasonFailed,
		})
		return payment, err
	}

	checkPayment, err := p.paymentPersistance.GetPaymentIntentDetail(ctx, sc.PaymentID, uuid.Nil)
	if err != nil {
		return nil, err
	}

	if checkPayment.Status != constant.Status(constant.StatusProcessing) &&
		checkPayment.Status != constant.Status(constant.StatusWebHookPending) {
		err := errors.ErrBadRequest.New("payment is not on processing")
		p.logger.Error(ctx,
			"payment is not on processing",
			zap.Error(err),
		)
		return nil, err
	}

	pm, err := p.paymentMethodPersistance.GetPaymentMethodByDetail(ctx, sc.PaymentMethodName)
	if err != nil {
		return nil, err
	}
	//check if transaction already exist

	trX, err := p.paymentPersistance.GetTransactionByProviderTransID(ctx,
		sc.UniqueRefNo)
	if err != nil {
		p.logger.Error(ctx, "unable to get transaction by provider transaction id ",
			zap.Error(err))

		trX, err = p.paymentPersistance.CreateTransaction(ctx, dto.CreateTransaction{
			ProviderTransID: sc.UniqueRefNo,
			Amount:          checkPayment.Amount,
			CustomerID:      checkPayment.Customer.ID,
			PaymentID:       checkPayment.ID,
			PaymentMethodID: pm.ID,
			TransTime:       sc.TransTime,
			Status:          constant.StatusAccountingTransactionPending,
		})

		if err != nil {
			return nil, err
		}

	}

	if trX.Status == constant.Status(constant.PaymentCompleted) {
		err := errors.ErrBadRequest.New("transaction already exist by the given bill reference number")
		p.logger.Error(ctx,
			"transaction already exist",
			zap.Error(err),
			zap.String("payment_intents_id", sc.PaymentID.String()),
			zap.String("payment_method_id", pm.ID.String()),
			zap.String("bill_ref_no", sc.UniqueRefNo),
		)
		return nil, err
	}

	merchant, err := p.merchantPersistance.GetMerchantByID(ctx, checkPayment.MerchantID)
	if err != nil {
		return nil, err
	}

	accTransaction := &accounting_client.MakeTransactionResponse{}
	if trX.Status == constant.Status(constant.StatusAccountingTransactionPending) {

		accTransaction, err = p.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
			Transaction: accounting_client.Transaction{
				Type:                   accounting_client.TransactionTypeTransfer,
				ProductPaymentID:       trX.ID.String(),
				Note:                   checkPayment.Description,
				PaymentReferenceNumber: sc.UniqueRefNo,
				Detail: map[string]interface{}{
					"customer_id":         checkPayment.Customer.ID,
					"customer_phone":      checkPayment.Customer.PhoneNumber,
					"payment_intent_id":   checkPayment.ID,
					"merchant_id":         merchant.ID,
					"amount":              checkPayment.Amount,
					"payment_method_id":   pm.ID,
					"payment_method_type": pm.Name,
					"payment_method_logo": pm.Logo,
					"id":                  checkPayment.ID,
					"type":                constant.PaymentTypeOneTime,
				},
			},
			Ledgers: []accounting_client.Ledgers{
				{
					AccountID:            merchant.WalletID,
					CreditDebitIndicator: accounting_client.BalanceTypeCredit,
					Amount:               checkPayment.Amount,
				},
				{
					AccountID:            sc.PaymentProviderAccount,
					CreditDebitIndicator: accounting_client.BalanceTypeDebit,
					Amount:               checkPayment.Amount,
				},
			},
		})

		if err != nil {
			err = errors.ErrAccountingClientError.Wrap(err,
				"unable to make transaction on accounting system")
			p.logger.Error(ctx,
				"unable to make transaction on accounting system", zap.Error(err))
			return nil, err
		}
	}

	_, err = p.paymentPersistance.UpdateTransaction(ctx, dto.CreateTransaction{
		ID:               trX.ID,
		Status:           constant.StatusSucceeded,
		AccTransactionID: accTransaction.Data.Transaction.ID,
	})
	if err != nil {
		return nil, err
	}

	if checkPayment.Status != constant.Status(constant.StatusWebHookPending) {
		_, err = p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:     checkPayment.ID,
			Status: constant.StatusWebHookPending,
		})
		if err != nil {
			return nil, err
		}
	}

	err = p.AddWebPaymentEvent(ctx, checkPayment.ID)
	if err != nil {
		return nil, err
	}

	updatedPaymentIntent, err := p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:     checkPayment.ID,
		Status: constant.StatusSucceeded,
	})
	if err != nil {
		return nil, err
	}
	return updatedPaymentIntent, nil
}
