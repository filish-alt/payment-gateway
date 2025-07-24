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
	if checkPayment.ThirdPartyPaymentID != "" {
		err := errors.ErrBadRequest.New(
			"payment is already processed by third party by this unique id")
		b.logger.Error(ctx,
			"invalid payment status",
			zap.Error(err),
			zap.String("", string(checkPayment.Status)),
			zap.String("third-party-payment-id", checkPayment.ThirdPartyPaymentID),
		)
	}

	if _, err := b.userWalletPersistence.UpdateTopupPaymentIntent(ctx,
		dto.UpdateTopupPaymentIntent{
			ID:                  checkPayment.ID,
			Status:              constant.StatusAccountingTransactionPending,
			ThirdPartyPaymentID: sc.UniqueRefNo,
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
			Type:                   accounting_client.TransactionTypeTransfer,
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
				"type":                constant.PaymentTypeOneTime,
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
