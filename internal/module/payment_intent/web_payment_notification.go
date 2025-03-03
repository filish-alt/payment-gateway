package paymentintent

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/pubsub"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"github.com/google/uuid"
	"github.com/joomcode/errorx"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentintent) webPaymentConfirmation(ctx context.Context,
	sc dto.WebPaymentConfirmation) (*dto.PaymentIntent, error) {
	if sc.PaymentSucceeded != constant.StatusBoolYes {
		payment, err := p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:           sc.PaymentID,
			Status:       constant.StatusFailed,
			ReasonFailed: sc.ReasonFailed,
		})
		if err != nil {
			return nil, err
		}
		err = p.WsMessage(ctx, dto.PaymentIntent{
			ID:     sc.PaymentID,
			Status: constant.StatusFailed,
		})
		if err != nil {
			p.logger.Warn(ctx, "error Sending websocket message",
				zap.String("payment-intent-id", payment.ID.String()))
		}
		return payment, nil
	}
	checkPayment, err := p.paymentPersistance.GetPaymentIntentDetail(ctx, sc.PaymentID, uuid.Nil)
	if err != nil {
		return nil, err
	}
	if checkPayment.Status != constant.StatusProcessing {
		err := errors.ErrBadRequest.New("invalid payment status")
		p.logger.Error(ctx,
			"invalid payment status",
			zap.Error(err),
			zap.String("payment-status", string(checkPayment.Status)),
		)
		return nil, err
	}
	if _, err := p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:     checkPayment.ID,
		Status: constant.StatusAccountingTransactionPending,
	}); err != nil {
		return nil, err
	}
	pm, err := p.paymentMethodPersistance.GetPaymentMethodByDetail(ctx, sc.PaymentMethodName)
	if err != nil {
		return nil, err
	}
	trX, err := p.paymentPersistance.GetTransactionByProviderTransID(ctx,
		sc.UniqueRefNo)
	if err != nil {
		if !errorx.IsOfType(err, errors.ErrNoRecordFound) {
			return nil, err
		}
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
	if trX.Status == constant.StatusSucceeded {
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
	_, custom, err := p.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        merchant.ID,
		PaymentMethodID:   pm.ID,
		PaymentMethodName: pm.Name,
	})
	if err != nil {
		return nil, err
	}
	config, err := p.config.GetConfigByVersion(ctx, checkPayment.ConfigVersion)
	if err != nil {
		return nil, err
	}
	discountValue := decimal.NewFromInt(0)
	if checkPayment.DiscountID != uuid.Nil {
		discount, err := p.discount.GetDiscountByID(ctx, merchant.ID, checkPayment.DiscountID)
		if err != nil {
			return nil, err
		}
		discountValue = discount.Amount
		if discount.DiscountType == constant.AmountTypePercentage {
			discountValue = checkPayment.Amount.Mul(
				discount.Amount.Div(decimal.NewFromInt(100)))
		}
	}
	ProviderCut := checkPayment.Amount.Sub(discountValue).
		Mul(checkPayment.ProviderCut.
			Div(decimal.NewFromFloat(100)))
	ledgers := []accounting_client.Ledgers{}
	serviceFee := config.ServiceFee
	if !merchant.ServiceFee.IsZero() {
		serviceFee = merchant.ServiceFee
	}
	if !custom {
		cash := checkPayment.Amount.Sub(discountValue).Sub(ProviderCut)
		Vat := checkPayment.Amount.Sub(discountValue).
			Mul(serviceFee.
				Div(decimal.NewFromFloat(100))).
			Mul(config.Vat.
				Div(decimal.NewFromFloat(100)))
		// this service fee does not include vat
		serviceFee := checkPayment.Amount.Sub(discountValue).
			Mul(serviceFee.
				Div(decimal.NewFromFloat(100))).Sub(Vat)
		MerchantPayment := checkPayment.Amount.Sub(discountValue).Sub(serviceFee).Sub(Vat)

		for _, spr := range checkPayment.SplitPaymentRule {
			var amount decimal.Decimal
			if spr.SplitType == constant.AmountTypeFlat {
				amount = spr.SplitRatio
			} else {
				amount = MerchantPayment.Mul(spr.SplitRatio.Div(decimal.NewFromInt(100)))
			}

			MerchantPayment = MerchantPayment.Sub(amount)

			m, err := p.merchantPersistance.GetMerchantByID(ctx, spr.MerchantID)
			if err != nil {
				return nil, err
			}

			ledgers = append(ledgers, accounting_client.Ledgers{
				AccountID:            m.WalletID,
				CreditDebitIndicator: accounting_client.BalanceTypeCredit,
				Amount:               amount,
			})
		}
		ledgers = append(ledgers, []accounting_client.Ledgers{
			{
				AccountID:            sc.PaymentProviderAccount,
				CreditDebitIndicator: accounting_client.BalanceTypeDebit,
				Amount:               cash,
			},
			{
				AccountID:            p.accountingParams.OperationalCost,
				CreditDebitIndicator: accounting_client.BalanceTypeDebit,
				Amount:               ProviderCut,
			},
			{
				AccountID:            merchant.WalletID,
				CreditDebitIndicator: accounting_client.BalanceTypeCredit,
				Amount:               MerchantPayment,
			},
			{
				AccountID:            p.accountingParams.ServiceCharge,
				CreditDebitIndicator: accounting_client.BalanceTypeCredit,
				Amount:               serviceFee,
			},
			{
				AccountID:            p.accountingParams.VatAccount,
				CreditDebitIndicator: accounting_client.BalanceTypeCredit,
				Amount:               Vat,
			},
		}...)

	} else {
		account, err := p.account.GetAccount(ctx, merchant.ID)
		if err != nil {
			return nil, err
		}
		cash := checkPayment.Amount.Sub(discountValue)
		Vat := checkPayment.Amount.Sub(discountValue).
			Mul(serviceFee.
				Div(decimal.NewFromFloat(100))).
			Mul(config.Vat.
				Div(decimal.NewFromFloat(100)))
		// this service fee does not include vat
		serviceFee := checkPayment.Amount.Sub(discountValue).
			Mul(serviceFee.
				Div(decimal.NewFromFloat(100))).Sub(Vat)

		MerchantPayment := cash
		for _, spr := range checkPayment.SplitPaymentRule {
			var amount decimal.Decimal
			if spr.SplitType == constant.AmountTypeFlat {
				amount = spr.SplitRatio
			} else {
				amount = MerchantPayment.Mul(spr.SplitRatio.Div(decimal.NewFromInt(100)))
			}

			MerchantPayment = MerchantPayment.Sub(amount)

			m, err := p.merchantPersistance.GetMerchantByID(ctx, spr.MerchantID)
			if err != nil {
				return nil, err
			}

			ledgers = append(ledgers, accounting_client.Ledgers{
				AccountID:            m.WalletID,
				CreditDebitIndicator: accounting_client.BalanceTypeCredit,
				Amount:               amount,
			})
		}

		ledgers = append(ledgers, []accounting_client.Ledgers{
			{
				AccountID:            sc.MerchantProviderAccount,
				CreditDebitIndicator: accounting_client.BalanceTypeDebit,
				Amount:               MerchantPayment,
			},
			{
				AccountID:            account.MerchantRevenue,
				CreditDebitIndicator: accounting_client.BalanceTypeCredit,
				Amount:               cash,
			},
			{
				AccountID:            account.OperationalCostAccount,
				CreditDebitIndicator: accounting_client.BalanceTypeDebit,
				Amount:               serviceFee.Add(Vat).Add(ProviderCut),
			},
			{
				AccountID:            account.PgPayable,
				CreditDebitIndicator: accounting_client.BalanceTypeCredit,
				Amount:               serviceFee.Add(Vat),
			},
			{
				AccountID:            sc.MerchantProviderAccount,
				CreditDebitIndicator: accounting_client.BalanceTypeCredit,
				Amount:               ProviderCut,
			},
			// PG Side
			{
				AccountID:            p.accountingParams.ReceivableAccount,
				CreditDebitIndicator: accounting_client.BalanceTypeDebit,
				Amount:               serviceFee.Add(Vat),
			},
			{
				AccountID:            p.accountingParams.ServiceChargeCustom,
				CreditDebitIndicator: accounting_client.BalanceTypeCredit,
				Amount:               serviceFee,
			},
			{
				AccountID:            p.accountingParams.VatAccount,
				CreditDebitIndicator: accounting_client.BalanceTypeCredit,
				Amount:               Vat,
			},
		}...)
	}
	accTransaction := &accounting_client.MakeTransactionResponse{}
	if trX.Status == constant.StatusAccountingTransactionPending {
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
	if _, err = p.paymentPersistance.UpdateTransaction(ctx, dto.CreateTransaction{
		ID:               trX.ID,
		Status:           constant.StatusSucceeded,
		AccTransactionID: accTransaction.Data.Transaction.ID,
	}); err != nil {
		return nil, err
	}
	payment, err := p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:     checkPayment.ID,
		Status: constant.StatusSucceeded,
	})
	if err != nil {
		return nil, err
	}
	err = p.WsMessage(ctx, dto.PaymentIntent{
		ID:     checkPayment.ID,
		Status: constant.StatusSucceeded,
	})
	if err != nil {
		p.logger.Warn(ctx, "error Sending websocket message",
			zap.String("payment-intent-id", payment.ID.String()))
	}
	err = p.AddWebPaymentEvent(ctx, payment.ID)
	if err != nil {
		return nil, err
	}
	return payment, nil
}
func (p *paymentintent) WsMessage(ctx context.Context, sc dto.PaymentIntent) error {
	res := dto.PaymentVerificationRespnse{
		ID:          sc.ID.String(),
		PaymentType: constant.PaymentTypeOneTime,
		Status:      sc.Status,
	}
	data, err := json.Marshal(res)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "Error while marshaling payment verification response")
		p.logger.Error(ctx, "Error while marshaling payment verification response", zap.Error(err))
		return err
	}
	_, err = p.pubsub.SendMessage(ctx,
		pubsub.Event{
			Type: p.EventType,
			Data: data,
		})
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "Error while writing to redis server")
		p.logger.Error(ctx, "Error while writing to redis server",
			zap.Error(err))
		return err
	}
	return nil
}
