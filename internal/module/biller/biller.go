package biller

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/cbemobile"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"
	"paymentgateway/platform/token"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/dongri/phonenumber"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type biller struct {
	logger                   logit.Logger
	tokenMaker               token.Maker
	cbeMobile                state.Cbemobile
	customerPersistence      storage.Customer
	currencyPersistence      storage.Currency
	paymentPersistence       storage.PaymentIntent
	config                   storage.Config
	merchantPersistence      storage.Merchant
	paymentMethodPersistence storage.PaymentMethod
	discount                 storage.Discount
	accountingParams         state.AccountingParams
	account                  storage.Accounts
	acc                      accounting_client.AccountingClient
	callBack                 storage.CallBack
	httpClinet               platform.HTTPClient
	pubsub                   platform.PubSub
	wallet                   storage.Wallet
}

func Init(logger logit.Logger, cbemobile state.Cbemobile,
	tokenMaker token.Maker,
	customerPersistence storage.Customer,
	currencyPersistence storage.Currency,
	paymentPersistence storage.PaymentIntent,
	config storage.Config,
	merchantPersistence storage.Merchant,
	paymentMethodPersistence storage.PaymentMethod,
	discount storage.Discount,
	accountingParams state.AccountingParams,
	account storage.Accounts,
	acc accounting_client.AccountingClient,
	callBack storage.CallBack,
	httpClinet platform.HTTPClient,
	pubsub platform.PubSub,
	wallet storage.Wallet,
) module.Biller {
	return &biller{
		logger:                   logger,
		tokenMaker:               tokenMaker,
		cbeMobile:                cbemobile,
		customerPersistence:      customerPersistence,
		currencyPersistence:      currencyPersistence,
		paymentPersistence:       paymentPersistence,
		config:                   config,
		merchantPersistence:      merchantPersistence,
		paymentMethodPersistence: paymentMethodPersistence,
		discount:                 discount,
		accountingParams:         accountingParams,
		account:                  account,
		acc:                      acc,
		callBack:                 callBack,
		httpClinet:               httpClinet,
		pubsub:                   pubsub,
		wallet:                   wallet,
	}
}
func (b *biller) GenerateBillerToken(ctx context.Context,
	req cbemobile.TokenRequest) (*cbemobile.TokenResponse, error) {
	// some code here
	if err := req.Validate(); err != nil {
		err := errors.ErrBadRequest.Wrap(err, "error validating request")
		b.logger.Error(ctx, "error validating request", zap.Error(err))

		return nil, err
	}

	merchantKey, ok := ctx.Value("x-merchant-key").(dto.MerchantPaymentKey)
	if !ok {
		err := errors.ErrInternalServerError.New("unable to parse merchant")

		b.logger.Error(ctx, "unable to parse merchant")

		return nil, err
	}

	token, _, err := b.tokenMaker.CreatePasetoToken(merchantKey.Merchant.ID,
		merchantKey.PaymentMethodID, b.cbeMobile.ExpireAt)
	if err != nil {
		return nil, err
	}

	return &cbemobile.TokenResponse{
		TokenType:   "Bearer",
		AccessToken: token,
		Scope:       req.Scope,
		ExpiresIn:   int(b.cbeMobile.ExpireAt.Seconds()),
		ConsentedOn: int64(time.Now().Unix()), // Example timestamp
	}, nil
}
func (b *biller) CBEMobileQuery(ctx context.Context, req cbemobile.CBEMobileQueryRequest) (
	*cbemobile.CBEMobileQueryResponse, error) {
	ok := false

	if err := req.Validate(); err != nil {
		err := errors.ErrBadRequest.Wrap(err, "error validating request")
		b.logger.Error(ctx, "error validating request", zap.Error(err))

		return nil, err
	}

	merchantKey := dto.MerchantPaymentKey{}
	if data := ctx.Value("x-merchant-key"); data != nil {
		merchantKey, ok = data.(dto.MerchantPaymentKey)
		if !ok {
			err := errors.ErrInternalServerError.New("unable to parse merchant")

			b.logger.Error(ctx, "unable to parse merchant")

			return nil, err
		}
	}

	phone := phonenumber.Parse(fmt.Sprintf("%v", req.Phone_No), "ET")
	if phone == "" {
		err := errors.ErrInvalidUserInput.New("invalid phone number")

		b.logger.Error(ctx, "invalid phone number")

		return nil, err
	}

	customer, err := b.customerPersistence.CreateCustomer(ctx, dto.Customer{
		MerchantID:  merchantKey.Merchant.ID,
		PhoneNumber: phone,
		FullName:    req.CustomerName,
	})
	if err != nil {
		return nil, err
	}

	currency, err := b.currencyPersistence.GetCurrenciesByCode(ctx, constant.ETB)
	if err != nil {
		return nil, err
	}

	config, err := b.config.GetConfig(ctx)
	if err != nil {
		return nil, err
	}

	amountS, ok := req.GetValueByKey(constant.Amount)
	if !ok {
		err := errors.ErrBadRequest.New("amount is required")

		b.logger.Error(ctx, "amount is required")

		return nil, err
	}

	amount, err := decimal.NewFromString(amountS)
	if err != nil {
		err := errors.ErrCBEMobileError.New("invalid decimal format")
		b.logger.Error(ctx, "invalid decimal format", zap.Error(err))

		return nil, err
	}

	desc, ok := req.GetValueByKey(constant.Mark)
	if !ok {
		desc = "Payment for " + req.BillID
	}

	wallet, err := b.wallet.GetPrimaryWalletByMerchantID(ctx, merchantKey.Merchant.ID)
	if err != nil {
		return nil, err
	}

	pay, err := b.paymentPersistence.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ThirdPartyPaymentID: req.EndToEndTxnID,
		PaymentType:         constant.PaymentTypeBiller,
		Status:              constant.StatusProcessing,
		Amount:              amount,
		CallBackURL:         merchantKey.Merchant.CallbackURL,
		ReturnURL:           merchantKey.Merchant.ReturnURL,
		MerchantID:          merchantKey.Merchant.ID,
		Description:         desc,
		BillRefNO:           req.BillID,
		SplitBill:           constant.StatusBoolNO,
		CurrencyID:          currency.ID,
		CustomerID:          customer.ID,
		ConfigVersion:       config.Version,
		WalletID:            wallet.ID,
	})
	if err != nil {
		return nil, err
	}

	// some code here
	return &cbemobile.CBEMobileQueryResponse{
		Status:              "Success",
		ResponseDescription: "The customer is eligible for payment",
		ResponseCode:        "0",
		TotalAmount:         amount.String(),
		BillId:              pay.BillRefNO,
		EndToEndTxnID:       pay.ThirdPartyPaymentID,
		DestinationAPIName:  req.DestinationAPIName,
		FullName:            req.CustomerName,
		PaymentReason:       pay.ID.String(),
		BillAmount:          amountS,
	}, nil
}

func (b *biller) CBEMobilePayment(ctx context.Context, req cbemobile.CBEMobilePaymentRequest) (
	*cbemobile.CBEMobilePaymentResponse, error) {
	var err error

	ok := false

	if err := req.Validate(); err != nil {
		err := errors.ErrBadRequest.Wrap(err, "error validating request")
		b.logger.Error(ctx, "error validating request", zap.Error(err))

		return nil, err
	}

	merchantKey := dto.MerchantPaymentKey{}
	if data := ctx.Value("x-merchant-key"); data != nil {
		merchantKey, ok = data.(dto.MerchantPaymentKey)
		if !ok {
			err := errors.ErrInternalServerError.New("unable to parse merchant")

			b.logger.Error(ctx, "unable to parse merchant")

			return nil, err
		}
	}

	pIDs, ok := req.GetValueByKey(constant.PaymentIntentID)
	if !ok {
		err := errors.ErrBadRequest.New("payment intent id is required")

		b.logger.Error(ctx, "payment intent id is required")

		return nil, err
	}

	pID, err := uuid.Parse(pIDs)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "inavalid request")
		b.logger.Error(ctx, "invalid payment intent id", zap.Error(err))

		return nil, err
	}

	pay, err := b.paymentPersistence.GetPaymentIntentDetail(ctx, pID, uuid.Nil)
	if err != nil {
		return nil, err
	}

	if pay.BillRefNO != req.BillID {
		err := errors.ErrBadRequest.New("bill id does not match")
		b.logger.Error(ctx, "bill id does not match", zap.Error(err))

		return nil, err
	}

	extra := make(map[string]interface{}, 1)
	if req.PhoneNo != "" {
		extra["phoneNo"] = req.PhoneNo
	}

	if req.Amount != "" {
		newAmount, err := decimal.NewFromString(req.Amount)
		if err != nil {
			return nil, errors.ErrCBEMobileError.New("invalid decimal format")
		}

		if newAmount.LessThan(pay.Amount) {
			err := errors.ErrBadRequest.New("amount should be greater than or equal to default amount")
			b.logger.Error(ctx, "amount should be greater than or equal to default amount", zap.Error(err))

			return nil, err
		}

		if _, err = b.paymentPersistence.UpdatePaymentIntent(ctx,
			dto.CreatePaymentIntent{
				ID:     pID,
				Amount: newAmount,
				Extra:  extra,
			}); err != nil {
			return nil, err
		}
	}

	sc := dto.WebPaymentConfirmation{
		PaymentID:              pID,
		PaymentMethodName:      constant.CBEMobile,
		UniqueRefNo:            req.EndToEndTxnID,
		PaymentProviderAccount: b.accountingParams.CBEMobileCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}

	account, _, err := b.account.GetAccount(ctx, merchantKey.Merchant.ID, "")
	if err != nil {
		return nil, err
	}

	if account != nil {
		sc.MerchantProviderAccount = account.CbeAccountCbeMobileCashIn
	}

	if err = b.billerPaymentConfirmation(ctx, sc); err != nil {
		return nil, err
	}

	return &cbemobile.CBEMobilePaymentResponse{
		DestinationAPIName:  req.DestinationAPIName,
		EndToEndTxnID:       req.EndToEndTxnID,
		CbeTxnRef:           req.CbeTxnRef,
		DestinationTxnRef:   pID.String(),
		Status:              "Success",
		ResponseCode:        "0",
		ResponseDescription: "Payment is successful",
	}, nil
}
func (b *biller) billerPaymentConfirmation(ctx context.Context,
	sc dto.WebPaymentConfirmation) error {
	if sc.PaymentSucceeded != constant.StatusBoolYes {
		_, err := b.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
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

	checkPayment, err := b.paymentPersistence.GetPaymentIntentDetail(ctx, sc.PaymentID, uuid.Nil)
	if err != nil {
		return err
	}

	if checkPayment.Status != constant.StatusProcessing {
		err := errors.ErrBadRequest.New("payment is already processed")
		b.logger.Error(ctx,
			"invalid payment status",
			zap.Error(err),
			zap.String("payment-status", string(checkPayment.Status)),
		)

		return err
	}

	pm, err := b.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, sc.PaymentMethodName)
	if err != nil {
		return err
	}

	//check if transaction already exist
	exist, err := b.paymentPersistence.CheckTransactionExists(ctx, sc.UniqueRefNo, pm.ID)
	if err != nil {
		return err
	}

	if exist {
		err := errors.ErrBadRequest.New("transaction already exist by the given bill reference number")
		b.logger.Error(ctx, "transaction already exist",
			zap.Error(err),
			zap.String("payment_intents_id", sc.PaymentID.String()),
			zap.String("payment_method_id", pm.ID.String()),
			zap.String("bill_ref_no", sc.UniqueRefNo),
		)

		return err
	}

	checkPayment, err = b.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:              checkPayment.ID,
		Status:          constant.StatusAccountingTransactionPending,
		PaymentMethodID: pm.ID,
		TransTime:       sc.TransTime,
		ProviderTransID: sc.UniqueRefNo,
	})
	if err != nil {
		return err
	}

	merchant, err := b.merchantPersistence.GetMerchantByID(ctx, checkPayment.MerchantID)
	if err != nil {
		return err
	}

	config, err := b.config.GetConfigByVersion(ctx, checkPayment.ConfigVersion)
	if err != nil {
		return err
	}

	discountValue := decimal.NewFromInt(0)

	if checkPayment.DiscountID != uuid.Nil {
		discount, err := b.discount.GetDiscountByID(ctx, merchant.ID, checkPayment.DiscountID)
		if err != nil {
			return err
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

	account, _, err := b.account.GetAccount(ctx, merchant.ID, "")
	if err != nil {
		return err
	}

	if account == nil {
		err := errors.ErrNoRecordFound.New("account not found")
		b.logger.Error(ctx, "account not found", zap.Error(err))

		return err
	}

	cash := checkPayment.Amount.Sub(discountValue)
	Vat := checkPayment.Amount.Sub(discountValue).
		Mul(serviceFee.
			Div(decimal.NewFromFloat(100))).
		Mul(config.Vat.
			Div(decimal.NewFromFloat(100)))
	// this service fee does not include vat
	serviceFee = checkPayment.Amount.Sub(discountValue).
		Mul(serviceFee.
			Div(decimal.NewFromFloat(100))).Sub(Vat)
	ledgers = append(ledgers, []accounting_client.Ledgers{
		{
			AccountID:            sc.MerchantProviderAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeDebit,
			Amount:               cash,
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
		// PG Side
		{
			AccountID:            b.accountingParams.ReceivableAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeDebit,
			Amount:               serviceFee.Add(Vat),
		},
		{
			AccountID:            b.accountingParams.ServiceChargeCustom,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               serviceFee,
		},
		{
			AccountID:            b.accountingParams.VatAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               Vat,
		},
	}...)

	accTransaction := &accounting_client.MakeTransactionResponse{}
	if checkPayment.Status == constant.StatusAccountingTransactionPending {
		accTransaction, err = b.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
			Transaction: accounting_client.Transaction{
				Type:                   accounting_client.TransactionTypeTransfer,
				ProductPaymentID:       checkPayment.ID.String(),
				Note:                   checkPayment.Description,
				PaymentReferenceNumber: sc.UniqueRefNo,
				Detail: map[string]interface{}{
					// Core identifiers
					"payment_intent_id":     checkPayment.ID,
					"type":                  constant.PaymentTypeBiller,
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
					"merchant_logo":          merchant.Logo,

					// Payment method details
					"payment_method_id":    pm.ID,
					"payment_method_type":  pm.Name,
					"payment_method_logo":  pm.Logo,
					"payment_method_label": pm.Label,

					// Financial details
					"amount":         checkPayment.Amount.String(),
					"currency":       constant.ETB,
					"discount_value": discountValue.String(),
					"discount_id":    checkPayment.DiscountID,
					"service_fee":    serviceFee.String(),
					"vat_amount":     Vat.String(),
					"provider_cut":   ProviderCut.String(),
					"net_amount":     cash.String(),

					// Transaction context
					"description":    checkPayment.Description,
					"channel":        checkPayment.Channel,
					"bill_ref_no":    sc.UniqueRefNo,
					"config_version": checkPayment.ConfigVersion,

					// Timestamps
					"created_at":       checkPayment.CreatedAt,
					"updated_at":       checkPayment.UpdatedAt,
					"transaction_time": checkPayment.TransTime,

					// Additional context
					"payment_link_id": checkPayment.PaymentLinkID,
					"branch_id":       checkPayment.BranchID,
					"split_bill":      checkPayment.SplitBill,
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
	}

	payment, err := b.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:               checkPayment.ID,
		Status:           constant.StatusSucceeded,
		AccTransactionID: accTransaction.Data.Transaction.ID,
	})
	if err != nil {
		return err
	}

	cbs := b.TranslatePaymentStatus(payment)
	if err := b.HandleBillerCallback(ctx, dto.CreateCallbackParams{
		URL:             payment.CallBackURL,
		Method:          constant.MethodPost,
		PaymentType:     payment.PaymentType,
		Status:          constant.StatusProcessing,
		CallBackAction:  cbs.Type,
		Source:          cbs.Source,
		MerchantID:      payment.MerchantID,
		PaymentIntentID: payment.ID,
		PaymentProvider: sc.PaymentMethodName,
		Locked:          constant.StatusBoolNO,
	}, payment); err != nil {
		return err
	}

	return nil
}

func (b *biller) TranslatePaymentStatus(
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

func (b *biller) HandleBillerCallback(ctx context.Context,
	callback dto.CreateCallbackParams, pi *dto.PaymentIntent) error {
	if err := callback.Validate(pi); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		b.logger.Error(ctx, "invalid input", zap.Error(err))

		return err
	}

	cb, err := b.callBack.AddCallBack(ctx, callback)
	if err != nil {
		return err
	}

	// publish callback id
	_, err = b.pubsub.SendMessage(ctx, dto.PubSubEvent{
		Type: string(constant.PubSubCallbackNotify),
		Data: []byte(cb.ID.String()),
	})
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "Error while writing to redis server")
		b.logger.Error(ctx, "Error while writing to redis server",
			zap.Error(err),
			zap.String("channel", string(constant.PubSubCallbackNotify)),
			zap.String("callback-id", cb.ID.String()))

		return err
	}

	return nil
}
