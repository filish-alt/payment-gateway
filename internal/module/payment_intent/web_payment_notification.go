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

func (p *paymentIntent) webPaymentConfirmation(ctx context.Context,
	sc dto.WebPaymentConfirmation) (*dto.PaymentIntent, error) {
	if sc.PaymentSucceeded != constant.StatusBoolYes {
		return p.handleFailedPayment(ctx, sc)
	}

	checkPayment, err := p.getAndValidatePaymentIntent(ctx, sc)
	if err != nil {
		return nil, err
	}

	return p.processSuccessfulPayment(ctx, sc, checkPayment)
}

func (p *paymentIntent) handleFailedPayment(ctx context.Context,
	sc dto.WebPaymentConfirmation) (*dto.PaymentIntent, error) {
	payment, err := p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:           sc.PaymentID,
		Status:       constant.StatusFailed,
		ReasonFailed: sc.ReasonFailed,
	})
	if err != nil {
		return nil, err
	}

	p.sendWebsocketMessage(ctx, payment.ID, constant.StatusFailed)
	// Todo: send failed callback
	// cbs := p.TranslatePaymentStatus(payment)
	// if err := p.HandleOnetimeCallback(ctx, dto.CreateCallbackParams{
	// 	URL:             payment.CallBackURL,
	// 	Method:          constant.MethodPost,
	// 	PaymentType:     payment.PaymentType,
	// 	Status:          constant.StatusProcessing,
	// 	CallBackAction:  cbs.Type,
	// 	Source:          cbs.Source,
	// 	MerchantID:      payment.MerchantID,
	// 	PaymentIntentID: payment.ID,
	// 	PaymentProvider: sc.PaymentMethodName,
	// 	Locked:          constant.StatusBoolYes,
	// }, payment); err != nil {
	// 	return nil, err
	// }
	return payment, nil
}

func (p *paymentIntent) getAndValidatePaymentIntent(ctx context.Context,
	sc dto.WebPaymentConfirmation) (*dto.PaymentIntent, error) {
	checkPayment, err := p.paymentPersistence.GetPaymentIntentDetail(ctx, sc.PaymentID, uuid.Nil)
	if err != nil {
		return nil, err
	}

	if checkPayment.Status != constant.StatusProcessing {
		err := errors.ErrBadRequest.New("invalid payment status")
		p.logger.Error(ctx, "invalid payment status",
			zap.Error(err),
			zap.String("payment-status", string(checkPayment.Status)),
		)
		return nil, err
	}

	if _, err := p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:     checkPayment.ID,
		Status: constant.StatusAccountingTransactionPending,
	}); err != nil {
		return nil, err
	}

	return checkPayment, nil
}

func (p *paymentIntent) processSuccessfulPayment(ctx context.Context,
	sc dto.WebPaymentConfirmation,
	checkPayment *dto.PaymentIntent) (*dto.PaymentIntent, error) {
	pm, err := p.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, sc.PaymentMethodName)
	if err != nil {
		return nil, err
	}

	transaction, err := p.getOrCreateTransaction(ctx, sc, checkPayment, pm)
	if err != nil {
		return nil, err
	}

	if transaction.Status == constant.StatusSucceeded {
		err := errors.ErrBadRequest.New("transaction already exist by the given bill reference number")
		p.logger.Error(ctx, "transaction already exist",
			zap.Error(err),
			zap.String("payment_intents_id", sc.PaymentID.String()),
			zap.String("payment_method_id", pm.ID.String()),
			zap.String("bill_ref_no", sc.UniqueRefNo),
		)
		return nil, err
	}

	merchant, err := p.merchantPersistence.GetMerchantByID(ctx, checkPayment.MerchantID)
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

	discountValue, err := p.calculateDiscount(ctx, checkPayment, merchant.ID)
	if err != nil {
		return nil, err
	}

	ledgers, err := p.buildLedgers(ctx, checkPayment, merchant, sc, config, discountValue, custom)
	if err != nil {
		return nil, err
	}

	accTransaction, err := p.executeAccountingTransaction(ctx, checkPayment, transaction, sc, pm, merchant, ledgers)
	if err != nil {
		return nil, err
	}

	if err := p.finalizeTransactionAndPayment(ctx, checkPayment, transaction, accTransaction); err != nil {
		return nil, err
	}

	return p.finalizePaymentAndNotify(ctx, checkPayment.ID, transaction.ID, sc.PaymentMethodName)
}

// Helper functions below...

func (p *paymentIntent) sendWebsocketMessage(ctx context.Context, paymentID uuid.UUID, status constant.Status) {
	err := p.WsMessage(ctx, dto.PaymentIntent{
		ID:     paymentID,
		Status: status,
	})
	if err != nil {
		p.logger.Warn(ctx, "error sending websocket message",
			zap.String("payment-intent-id", paymentID.String()))
	}
}

func (p *paymentIntent) getOrCreateTransaction(ctx context.Context,
	sc dto.WebPaymentConfirmation,
	checkPayment *dto.PaymentIntent,
	pm *dto.PaymentMethod) (*dto.CreateTransaction, error) {
	transaction, err := p.paymentPersistence.GetTransactionByProviderTransID(ctx, sc.UniqueRefNo)
	if err != nil {
		if !errorx.IsOfType(err, errors.ErrNoRecordFound) {
			return nil, err
		}
		return p.paymentPersistence.CreateTransaction(ctx, dto.CreateTransaction{
			ProviderTransID: sc.UniqueRefNo,
			Amount:          checkPayment.Amount,
			CustomerID:      checkPayment.Customer.ID,
			PaymentID:       checkPayment.ID,
			PaymentMethodID: pm.ID,
			TransTime:       sc.TransTime,
			Status:          constant.StatusAccountingTransactionPending,
		})
	}
	return transaction, nil
}

func (p *paymentIntent) calculateDiscount(ctx context.Context,
	checkPayment *dto.PaymentIntent,
	merchantID uuid.UUID) (decimal.Decimal, error) {
	if checkPayment.DiscountID == uuid.Nil {
		return decimal.Zero, nil
	}

	discount, err := p.discount.GetDiscountByID(ctx, merchantID, checkPayment.DiscountID)
	if err != nil {
		return decimal.Zero, err
	}

	if discount.DiscountType == constant.AmountTypePercentage {
		return checkPayment.Amount.Mul(discount.Amount.Div(decimal.NewFromInt(100))), nil
	}
	return discount.Amount, nil
}

func (p *paymentIntent) buildLedgers(ctx context.Context,
	checkPayment *dto.PaymentIntent,
	merchant *dto.Merchant,
	sc dto.WebPaymentConfirmation,
	config *dto.Config,
	discountValue decimal.Decimal,
	custom bool) ([]accounting_client.Ledgers, error) {
	providerCut := checkPayment.Amount.Sub(discountValue).Mul(checkPayment.ProviderCut.Div(decimal.NewFromFloat(100)))
	serviceFee := p.determineServiceFee(config, merchant)

	if custom {
		return p.buildCustomLedgers(ctx, checkPayment, merchant, sc, discountValue, providerCut, serviceFee, config)
	}
	return p.buildStandardLedgers(ctx, checkPayment, merchant, sc, discountValue, providerCut, serviceFee, config)
}

func (p *paymentIntent) executeAccountingTransaction(ctx context.Context,
	checkPayment *dto.PaymentIntent,
	transaction *dto.CreateTransaction,
	sc dto.WebPaymentConfirmation,
	pm *dto.PaymentMethod,
	merchant *dto.Merchant,
	ledgers []accounting_client.Ledgers) (*accounting_client.MakeTransactionResponse, error) {
	if transaction.Status != constant.StatusAccountingTransactionPending {
		return &accounting_client.MakeTransactionResponse{}, nil
	}

	accTransaction, err := p.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
		Transaction: accounting_client.Transaction{
			Type:                   accounting_client.TransactionTypeTransfer,
			ProductPaymentID:       transaction.ID.String(),
			Note:                   checkPayment.Description,
			PaymentReferenceNumber: sc.UniqueRefNo,
			Detail:                 p.buildTransactionDetails(checkPayment, merchant, pm),
		},
		Ledgers: ledgers,
	})

	if err != nil {
		p.logger.Error(ctx,
			"unable to make transaction on accounting system",
			zap.Error(err),
			zap.String("service", "payment_intent"),
			zap.String("operation", "web_payment_confirmation"),
		)
		return nil, errors.ErrAccountingClientError.Wrap(err, "unable to make transaction on accounting system")
	}
	return accTransaction, nil
}

func (p *paymentIntent) finalizeTransactionAndPayment(ctx context.Context,
	checkPayment *dto.PaymentIntent,
	transaction *dto.CreateTransaction,
	accTransaction *accounting_client.MakeTransactionResponse) error {
	if _, err := p.paymentPersistence.UpdateTransaction(ctx, dto.CreateTransaction{
		ID:               transaction.ID,
		Status:           constant.StatusSucceeded,
		AccTransactionID: accTransaction.Data.Transaction.ID,
	}); err != nil {
		return err
	}

	_, err := p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:     checkPayment.ID,
		Status: constant.StatusSucceeded,
	})
	return err
}

func (p *paymentIntent) finalizePaymentAndNotify(ctx context.Context,
	paymentID uuid.UUID, transactionID uuid.UUID,
	paymentProvider constant.PaymentProvider) (*dto.PaymentIntent, error) {
	payment, err := p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:     paymentID,
		Status: constant.StatusSucceeded,
	})
	if err != nil {
		return nil, err
	}

	p.sendWebsocketMessage(ctx, payment.ID, constant.StatusSucceeded)
	cbs := p.TranslatePaymentStatus(payment)
	if err := p.HandleOnetimeCallback(ctx, dto.CreateCallbackParams{
		URL:             payment.CallBackURL,
		Method:          constant.MethodPost,
		PaymentType:     payment.PaymentType,
		Status:          constant.StatusProcessing,
		CallBackAction:  cbs.Type,
		Source:          cbs.Source,
		MerchantID:      payment.MerchantID,
		PaymentIntentID: payment.ID,
		PaymentProvider: paymentProvider,
		Locked:          constant.StatusBoolYes,
		TransactionID:   transactionID,
	}, payment); err != nil {
		return nil, err
	}
	return payment, nil
}

// Helper for determining service fee based on merchant/config
func (p *paymentIntent) determineServiceFee(config *dto.Config, merchant *dto.Merchant) decimal.Decimal {
	if !merchant.ServiceFee.IsZero() {
		return merchant.ServiceFee
	}
	return config.ServiceFee
}

// Helper to build standard (non-custom) payment ledgers
func (p *paymentIntent) buildStandardLedgers(ctx context.Context,
	checkPayment *dto.PaymentIntent,
	merchant *dto.Merchant,
	sc dto.WebPaymentConfirmation,
	discountValue, providerCut,
	serviceFee decimal.Decimal,
	config *dto.Config) ([]accounting_client.Ledgers, error) {
	cash := checkPayment.Amount.Sub(discountValue).Sub(providerCut)
	vat := calculateVAT(checkPayment.Amount.Sub(discountValue), serviceFee, config.Vat)
	serviceFeeNet := calculateServiceFeeNet(checkPayment.Amount.Sub(discountValue), serviceFee, vat)
	merchantPayment := checkPayment.Amount.Sub(discountValue).Sub(serviceFeeNet).Sub(vat)

	ledgers, err := p.processSplitPayments(ctx, checkPayment, merchantPayment)
	if err != nil {
		return nil, err
	}

	wallet, err := p.getTargetWallet(ctx, merchant.ID, checkPayment.WalletID)
	if err != nil {
		return nil, err
	}

	standardLedgers := []accounting_client.Ledgers{
		{
			AccountID:            sc.PaymentProviderAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeDebit,
			Amount:               cash,
		},
		{
			AccountID:            p.accountingParams.OperationalCost,
			CreditDebitIndicator: accounting_client.BalanceTypeDebit,
			Amount:               providerCut,
		},
		{
			AccountID:            wallet.WalletID,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               merchantPayment,
		},
		{
			AccountID:            p.accountingParams.ServiceCharge,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               serviceFeeNet,
		},
		{
			AccountID:            p.accountingParams.VatAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               vat,
		},
	}

	return append(ledgers, standardLedgers...), nil
}

// Helper to build custom payment provider ledgers
func (p *paymentIntent) buildCustomLedgers(ctx context.Context,
	checkPayment *dto.PaymentIntent,
	merchant *dto.Merchant,
	sc dto.WebPaymentConfirmation,
	discountValue, providerCut,
	serviceFee decimal.Decimal,
	config *dto.Config) ([]accounting_client.Ledgers, error) {
	account, err := p.account.GetAccount(ctx, merchant.ID)
	if err != nil {
		return nil, err
	}

	cash := checkPayment.Amount.Sub(discountValue)
	vat := calculateVAT(checkPayment.Amount.Sub(discountValue), serviceFee, config.Vat)
	serviceFeeNet := calculateServiceFeeNet(checkPayment.Amount.Sub(discountValue), serviceFee, vat)
	merchantPayment := cash

	ledgers, err := p.processSplitPayments(ctx, checkPayment, merchantPayment)
	if err != nil {
		return nil, err
	}

	customLedgers := []accounting_client.Ledgers{
		{
			AccountID:            sc.MerchantProviderAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeDebit,
			Amount:               merchantPayment,
		},
		{
			AccountID:            account.MerchantRevenue,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               cash,
		},
		{
			AccountID:            account.OperationalCostAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeDebit,
			Amount:               serviceFeeNet.Add(vat).Add(providerCut),
		},
		{
			AccountID:            account.PgPayable,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               serviceFeeNet.Add(vat),
		},
		{
			AccountID:            sc.MerchantProviderAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               providerCut,
		},
		{
			AccountID:            p.accountingParams.ReceivableAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeDebit,
			Amount:               serviceFeeNet.Add(vat),
		},
		{
			AccountID:            p.accountingParams.ServiceChargeCustom,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               serviceFeeNet,
		},
		{
			AccountID:            p.accountingParams.VatAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               vat,
		},
	}

	return append(ledgers, customLedgers...), nil
}

// Helper to process split payment rules
func (p *paymentIntent) processSplitPayments(ctx context.Context,
	checkPayment *dto.PaymentIntent,
	merchantPayment decimal.Decimal) ([]accounting_client.Ledgers, error) {
	ledgers := []accounting_client.Ledgers{}

	for _, spr := range checkPayment.SplitPaymentRule {
		amount, err := calculateSplitAmount(spr, merchantPayment)
		if err != nil {
			return nil, err
		}

		merchantPayment = merchantPayment.Sub(amount)

		m, err := p.merchantPersistence.GetMerchantByID(ctx, spr.MerchantID)
		if err != nil {
			return nil, err
		}

		wallet, err := p.wallet.GetPrimaryWalletByMerchantID(ctx, m.ID)
		if err != nil {
			return nil, err
		}

		ledgers = append(ledgers, accounting_client.Ledgers{
			AccountID:            wallet.WalletID,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               amount,
		})
	}

	return ledgers, nil
}

// Helper to create transaction details map
func (p *paymentIntent) buildTransactionDetails(checkPayment *dto.PaymentIntent,
	merchant *dto.Merchant,
	pm *dto.PaymentMethod) map[string]interface{} {
	return map[string]interface{}{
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
	}
}

// Financial calculation helpers
func calculateVAT(baseAmount, serviceFee, vatRate decimal.Decimal) decimal.Decimal {
	return baseAmount.Mul(serviceFee.Div(decimal.NewFromFloat(100))).Mul(vatRate.Div(decimal.NewFromFloat(100)))
}

func calculateServiceFeeNet(baseAmount, serviceFee, vat decimal.Decimal) decimal.Decimal {
	return baseAmount.Mul(serviceFee.Div(decimal.NewFromFloat(100))).Sub(vat)
}

func calculateSplitAmount(spr dto.SplitPaymentRule, merchantPayment decimal.Decimal) (decimal.Decimal, error) {
	if spr.SplitType == constant.AmountTypeFlat {
		if spr.SplitRatio.GreaterThan(merchantPayment) {
			return decimal.Zero, errors.ErrBadRequest.New("split amount exceeds merchant payment")
		}
		return spr.SplitRatio, nil
	}
	return merchantPayment.Mul(spr.SplitRatio.Div(decimal.NewFromInt(100))), nil
}

// Additional helper functions for ledger building and detail creation...
func (p *paymentIntent) WsMessage(ctx context.Context, sc dto.PaymentIntent) error {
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
			Type: string(constant.PubSubPaymentConfirmation),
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

func (p *paymentIntent) TranslatePaymentStatus(
	pi *dto.PaymentIntent) dto.StatusResult {

	sr := dto.StatusResult{}
	switch pi.Status {
	case constant.StatusSucceeded:
		sr.Source = string(constant.ChargeSuccess)
		sr.Type = string(constant.PaymentCompleted)
	default:
		sr.Source = string(constant.ChargeFailed)
		sr.Type = string(constant.PaymentIncomplete)
	}
	return sr
}

func (p *paymentIntent) HandleOnetimeCallback(ctx context.Context,
	callback dto.CreateCallbackParams, pi *dto.PaymentIntent) error {
	if err := callback.Validate(pi); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.logger.Error(ctx, "invalid input", zap.Error(err))
		return err
	}

	cb, err := p.callBack.AddCallBack(ctx, callback)
	if err != nil {
		return err
	}

	// publish callback id
	_, err = p.pubsub.SendMessage(ctx, pubsub.Event{
		Type: string(constant.PubSubCallbackNotify),
		Data: []byte(cb.ID.String()),
	})
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "Error while writing to redis server")
		p.logger.Error(ctx, "Error while writing to redis server",
			zap.Error(err),
			zap.String("channel", string(constant.PubSubCallbackNotify)),
			zap.String("callback-id", cb.ID.String()))
		return err
	}

	return nil
}
