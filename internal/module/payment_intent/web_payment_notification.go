package paymentintent

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentIntent) handleFailedPayment(ctx context.Context,
	paymentID uuid.UUID, reasonFailed string) (*dto.PaymentIntent, error) {
	payment, err := p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:           paymentID,
		Status:       constant.StatusFailed,
		ReasonFailed: reasonFailed,
	})
	if err != nil {
		return nil, err
	}

	p.sendWebsocketMessage(ctx, payment.ID, constant.StatusFailed)

	if err := p.handleFailurePostProcessing(ctx, payment); err != nil {
		p.logger.Error(ctx, "failure post-processing failed",
			zap.String("payment_id", payment.ID.String()),
			zap.Error(err))
	}

	return payment, nil
}

func (p *paymentIntent) webPaymentConfirmation(
	ctx context.Context,
	sc dto.WebPaymentConfirmation,
	intent dto.PaymentIntent,
	pm dto.PaymentMethod,
) (*accounting_client.MakeTransactionResponse, error) {
	merchant, err := p.merchantPersistence.GetMerchantByID(ctx, intent.MerchantID)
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

	config, err := p.config.GetConfigByVersion(ctx, intent.ConfigVersion)
	if err != nil {
		return nil, err
	}

	discountValue, err := p.calculateDiscount(ctx, intent, merchant.ID)
	if err != nil {
		return nil, err
	}

	serviceFee := p.determineServiceFee(*config, *merchant)
	providerCut := intent.Amount.Sub(discountValue).Mul(intent.ProviderCut.Div(decimal.NewFromFloat(100)))
	cash := intent.Amount.Sub(discountValue).Sub(providerCut)
	vat := calculateVAT(intent.Amount.Sub(discountValue), serviceFee, config.Vat)
	serviceFeeNet := calculateServiceFeeNet(intent.Amount.Sub(discountValue), serviceFee, vat)

	ledgers, err := p.buildLedgers(
		ctx,
		intent,
		*merchant,
		sc,
		discountValue,
		custom,
		serviceFeeNet,
		cash,
		vat,
		providerCut,
	)
	if err != nil {
		return nil, err
	}

	accTransaction, err := p.executeAccountingTransaction(
		ctx,
		intent,
		sc,
		pm,
		*merchant,
		ledgers,
		discountValue,
		serviceFeeNet,
		cash,
		vat,
		providerCut,
	)
	if err != nil {
		return nil, err
	}

	return accTransaction, nil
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

func (p *paymentIntent) calculateDiscount(ctx context.Context,
	checkPayment dto.PaymentIntent,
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
	checkPayment dto.PaymentIntent,
	merchant dto.Merchant,
	sc dto.WebPaymentConfirmation,
	discountValue decimal.Decimal,
	custom bool,
	serviceFeeNet,
	cash,
	vat,
	providerCut decimal.Decimal) ([]accounting_client.Ledgers, error) {
	if custom {
		return p.buildCustomLedgers(ctx, checkPayment, merchant, sc, providerCut, serviceFeeNet, cash, vat)
	}

	return p.buildStandardLedgers(ctx, checkPayment, merchant, sc, discountValue, providerCut, serviceFeeNet, cash, vat)
}

func (p *paymentIntent) executeAccountingTransaction(ctx context.Context,
	checkPayment dto.PaymentIntent,
	sc dto.WebPaymentConfirmation,
	pm dto.PaymentMethod,
	merchant dto.Merchant,
	ledgers []accounting_client.Ledgers,
	discountValue,
	serviceFeeNet,
	cash,
	vat,
	providerCut decimal.Decimal,
) (*accounting_client.MakeTransactionResponse, error) {
	if checkPayment.Status != constant.StatusAccountingTransactionPending {
		return &accounting_client.MakeTransactionResponse{}, nil
	}

	accTransaction, err := p.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
		Transaction: accounting_client.Transaction{
			Type:                   accounting_client.TransactionTypeTransfer,
			ProductPaymentID:       checkPayment.ID.String(),
			Note:                   checkPayment.Description,
			PaymentReferenceNumber: sc.UniqueRefNo,
			Detail: p.buildTransactionDetails(
				checkPayment,
				merchant,
				pm,
				discountValue,
				serviceFeeNet,
				cash,
				vat,
				providerCut,
				sc.UniqueRefNo,
			),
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

func (p *paymentIntent) handleOneTimePostProcessing(
	ctx context.Context,
	payment dto.PaymentIntent,
	paymentProvider constant.PaymentProvider,
) error {
	cbs := p.TranslatePaymentStatus(payment)

	return p.HandleOnetimeCallback(ctx, dto.CreateCallbackParams{
		URL:             payment.CallBackURL,
		Method:          constant.MethodPost,
		PaymentType:     payment.PaymentType,
		Status:          constant.StatusProcessing,
		CallBackAction:  cbs.Type,
		Source:          cbs.Source,
		MerchantID:      payment.MerchantID,
		PaymentIntentID: payment.ID,
		PaymentProvider: paymentProvider,
		Locked:          constant.StatusBoolNO,
	}, &payment)
}

// Helper for determining service fee based on merchant/config
func (p *paymentIntent) determineServiceFee(config dto.Config, merchant dto.Merchant) decimal.Decimal {
	if !merchant.ServiceFee.IsZero() {
		return merchant.ServiceFee
	}

	return config.ServiceFee
}

// Helper to build standard (non-custom) payment ledgers
func (p *paymentIntent) buildStandardLedgers(ctx context.Context,
	checkPayment dto.PaymentIntent,
	merchant dto.Merchant,
	sc dto.WebPaymentConfirmation,
	discountValue, providerCut,
	serviceFeeNet,
	cash,
	vat decimal.Decimal,
) ([]accounting_client.Ledgers, error) {
	ledgers, merchantPayment, err := p.processSplitPayments(ctx,
		checkPayment,
		checkPayment.Amount.Sub(discountValue).Sub(serviceFeeNet).Sub(vat),
	)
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
	checkPayment dto.PaymentIntent,
	merchant dto.Merchant,
	sc dto.WebPaymentConfirmation,
	providerCut,
	serviceFeeNet,
	cash,
	vat decimal.Decimal,
) ([]accounting_client.Ledgers, error) {
	account, _, err := p.account.GetAccount(ctx, merchant.ID, "")
	if err != nil {
		return nil, err
	}

	ledgers, merchantPayment, err := p.processSplitPayments(ctx, checkPayment, cash)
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
	checkPayment dto.PaymentIntent,
	merchantPayment decimal.Decimal) ([]accounting_client.Ledgers, decimal.Decimal, error) {
	ledgers := []accounting_client.Ledgers{}

	for _, spr := range checkPayment.SplitPaymentRule {
		amount, err := calculateSplitAmount(spr, merchantPayment)
		if err != nil {
			return nil, decimal.Zero, err
		}

		merchantPayment = merchantPayment.Sub(amount)

		m, err := p.merchantPersistence.GetMerchantByID(ctx, spr.MerchantID)
		if err != nil {
			return nil, decimal.Zero, err
		}

		wallet, err := p.wallet.GetPrimaryWalletByMerchantID(ctx, m.ID)
		if err != nil {
			return nil, decimal.Zero, err
		}

		ledgers = append(ledgers, accounting_client.Ledgers{
			AccountID:            wallet.WalletID,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               amount,
		})
	}

	return ledgers, merchantPayment, nil
}

// Helper to create transaction details map
func (p *paymentIntent) buildTransactionDetails(
	checkPayment dto.PaymentIntent,
	merchant dto.Merchant,
	pm dto.PaymentMethod,
	discountValue,
	serviceFeeNet,
	cash,
	vat,
	providerCut decimal.Decimal,
	uniqueRefNo string,
) map[string]interface{} {
	return map[string]interface{}{
		"payment_intent_id":     checkPayment.ID,
		"type":                  constant.PaymentTypeOneTime,
		"detail_schema_version": "v2.0",

		// Customer information
		"customer_id":    checkPayment.Customer.ID,
		"customer_name":  checkPayment.Customer.FullName,
		"customer_phone": checkPayment.Customer.PhoneNumber,
		"customer_email": checkPayment.Customer.Email,

		// Merchant information
		"merchant_id":            merchant.ID,
		"merchant_name":          merchant.Name,
		"merchant_business_name": merchant.MerchantName,
		"merchant_phone":         merchant.PhoneNumber,
		"merchant_email":         merchant.Email,

		// Payment method details
		"payment_method_id":    pm.ID,
		"payment_method_type":  pm.Name,
		"payment_method_logo":  pm.Logo,
		"payment_method_label": pm.Label,

		// Financial details
		"amount":         checkPayment.Amount,
		"currency":       constant.ETB,
		"provider_cut":   providerCut.String(),
		"discount_value": discountValue.String(),
		"discount_id":    checkPayment.DiscountID,
		"service_fee":    serviceFeeNet.String(),
		"vat_amount":     vat.String(),
		"net_amount":     cash.String(),

		// Transaction metadata
		"description":    checkPayment.Description,
		"channel":        checkPayment.Channel,
		"bill_ref_no":    uniqueRefNo,
		"config_version": checkPayment.ConfigVersion,

		// Timestamps
		"created_at":       checkPayment.CreatedAt,
		"updated_at":       checkPayment.UpdatedAt,
		"transaction_time": checkPayment.TransTime,

		// Additional context
		"payment_link_id": checkPayment.PaymentLinkID,
		"branch_id":       checkPayment.BranchID,
		"split_bill":      checkPayment.SplitBill,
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
		dto.PubSubEvent{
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
	pi dto.PaymentIntent) dto.StatusResult {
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
	_, err = p.pubsub.SendMessage(ctx, dto.PubSubEvent{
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
