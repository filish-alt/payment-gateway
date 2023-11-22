package paymentintent

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentintent) confirmPaymentWithTeleBirr(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	_ dto.PaymentMethod,
	_ dto.CustomerConsent,
	_ decimal.Decimal,
) (interface{}, error) {

	p.logger.Info(ctx, "Confirm payment with tele birr",
		zap.Any("Payment Data:", paymentIntent))
	res, err := p.telebirrPlatform.ToTradeWeb(ctx, telebirr.ToTradeWebData{
		Nonce:      uuid.NewString(),
		OutTradeNo: paymentIntent.ID.String(),
		ReturnURL:  paymentIntent.ReturnURL,
		// the description must not include special characters
		Subject:     paymentIntent.Description,
		Timestamp:   fmt.Sprintf("%d", (time.Now().UnixMilli())),
		TotalAmount: paymentIntent.Amount.String(),
	})
	if err != nil {
		if _, err := p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:           paymentIntent.ID,
			StatusCode:   string(constant.StatusFailed),
			ReasonFailed: "tradeweb error: " + res.Message,
		}); err != nil {
			return nil, err
		}
		return nil, err
	}
	return res.Data.ToPayURL, nil
}
func (p *paymentintent) TeleBirrWebNotification(ctx context.Context, outTradeNo string, payload []byte) error {

	callback, err := p.telebirrPlatform.Decrypt(payload)
	if err != nil {
		p.logger.Error(ctx, "error decrypting telebirr payload", zap.Error(err), zap.String("payment_id", outTradeNo))
		return err
	}
	pID, err := uuid.Parse(outTradeNo)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "outtradeNo must be valid uuid")
		p.logger.Error(ctx, "invalid outtrade Number", zap.String("outtradeNo", outTradeNo),
			zap.Error(err))
		return err

	}
	pi, err := p.paymentPersistance.GetPaymentIntentDetailByID(ctx, pID, uuid.Nil)
	if err != nil {
		return err
	}

	sc := dto.SubscriptionPaymentConfirmation{
		Payment:                *pi,
		PaymentMethodName:      constant.Telebirr,
		UniqueRefNo:            callback.TransactionNo,
		PaymentProviderAccount: p.accountingParams.TelebirrCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}
	if callback.TradeStatus != 2 {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = "telebirr payment failed"
	}
	return p.WebPaymentConfirmation(ctx, sc)
}

func (p *paymentintent) WebPaymentConfirmation(ctx context.Context, sc dto.SubscriptionPaymentConfirmation) error {
	// failure payment path
	if sc.PaymentSucceeded != constant.StatusBoolYes {
		p.logger.Warn(ctx,
			"subscription payment failed",
			zap.String("payment_intent_id", sc.Payment.ID.String()))

		_, err := p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:           sc.Payment.ID,
			StatusCode:   string(constant.StatusFailed),
			ReasonFailed: sc.ReasonFailed,
		})
		return err
	}
	pm, err := p.paymentMethodPersistance.GetPaymentMethodByDetail(ctx, sc.PaymentMethodName)
	if err != nil {
		return err
	}
	//check if transaction already exist
	exist, err := p.paymentPersistance.CheckTransactionExists(ctx, dto.CreateTransaction{
		ProviderTransID: sc.UniqueRefNo,
		PaymentMethodID: pm.ID,
	})

	if err != nil {
		return err
	}

	if exist {
		err := errors.ErrBadRequest.New("transaction already exist by the given bill reference number")
		p.logger.Error(ctx,
			"transaction already exist",
			zap.Error(err),
			zap.String("payment_intents_id", sc.Payment.ID.String()),
			zap.String("payment_method_id", pm.ID.String()),
			zap.String("bill_ref_no", sc.UniqueRefNo),
		)
		return err
	}
	paymentIntent, err := p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:         sc.Payment.ID,
		StatusCode: string(constant.StatusAccountingTransactionPending),
	})

	if err != nil {
		return err
	}
	merchant, err := p.merchantPersistance.GetMerchantByID(ctx, paymentIntent.MerchantID)
	if err != nil {
		return err
	}

	//make local the transaction
	trx, err := p.paymentPersistance.CreateTransaction(ctx, dto.CreateTransaction{
		ProviderTransID: sc.UniqueRefNo,
		Amount:          paymentIntent.Amount,
		CustomerID:      sc.Payment.Customer.ID,
		PaymentID:       paymentIntent.ID,
		PaymentMethodID: pm.ID,
		TransTime:       sc.TransTime,
		Status:          constant.StatusAccountingTransactionPending,
	})

	if err != nil {
		return err
	}
	// make transaction
	accTransaction, err := p.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
		Transaction: accounting_client.Transaction{
			Type:                   accounting_client.TransactionTypeTransfer,
			ProductPaymentID:       paymentIntent.ID.String(),
			Note:                   paymentIntent.Description,
			PaymentReferenceNumber: trx.ID.String(),
			Detail: map[string]interface{}{
				"customer_id":       paymentIntent.Customer.ID,
				"customer_phone":    paymentIntent.Customer.PhoneNumber,
				"payment_intent_id": paymentIntent.ID,
				"merchant_id":       merchant.ID,
				"amount":            paymentIntent.Amount,
				"payment_method":    pm.ID,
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
		p.logger.Error(ctx, "unable to make transaction on accounting system", zap.Error(err))
		return err
	}

	// update local the transaction
	_, err = p.paymentPersistance.UpdateTransaction(ctx, dto.CreateTransaction{
		ID:              trx.ID,
		ProviderTransID: sc.UniqueRefNo,
		Amount:          paymentIntent.Amount,
		CustomerID:      paymentIntent.Customer.ID,
		PaymentID:       paymentIntent.ID,
		PaymentMethodID: pm.ID,
		TransTime:       sc.TransTime,
		Status:          constant.StatusSucceeded,
	})

	if err != nil {
		return err
	}
	_, err = p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:                      paymentIntent.ID,
		StatusCode:              string(constant.StatusSucceeded),
		AccountingTransactionID: accTransaction.Data.Transaction.ID,
	})
	return err
	// TODO: Add Webhook EVENT
	// err = p.AddUserSubscriptionPaymentEvent(ctx, paymentIntent.ID)
	// if err != nil {
	// 	return err
	// }
}
