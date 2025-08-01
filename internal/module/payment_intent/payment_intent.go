package paymentintent

import (
	"context"
	"fmt"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/nexus.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type paymentIntent struct {
	logger                   logit.Logger
	paymentPersistence       storage.PaymentIntent
	currencyPersistence      storage.Currency
	paymentMethodPersistence storage.PaymentMethod
	customerPersistence      storage.Customer
	merchantPersistence      storage.Merchant
	userWalletPersistence    storage.Wallet
	telebirrPlatform         platform.Telebirr
	sso                      platform.SSO
	acc                      accounting_client.AccountingClient
	userPersistence          storage.Users
	accountingParams         state.AccountingParams
	// Platform
	enatBankPlatform   platform.EnatBank
	mpesaPlatform      platform.MPesa
	ahmaraBankPlatform platform.AmharaBank
	zemenBankPlatform  platform.ZemenBank
	callBack           storage.CallBack
	httpClient         platform.HTTPClient
	mpesaParams        state.MPesaConfig
	// Biller
	driver struct {
		ShortCode   string
		DriverPhone string
		Amount      float64
	}
	discount        storage.Discount
	topayURL        string
	etSwitch        platform.EtSwitch
	manager         nexus.NexusManager
	pubsub          platform.PubSub
	paymentProvider storage.PaymentProvider
	account         storage.Accounts
	config          storage.Config
	wallet          storage.Wallet
}

func Init(logger logit.Logger,
	paymentPersistence storage.PaymentIntent,
	paymentMethodPersistence storage.PaymentMethod,
	customerPersistence storage.Customer,
	currencyPersistence storage.Currency,
	enatBankPlatform platform.EnatBank,
	mpesaPlatform platform.MPesa,
	userWalletPersistence storage.Wallet,
	sso platform.SSO,
	userPersistence storage.Users,

	acc accounting_client.AccountingClient,
	accountingParams state.AccountingParams,
	telebirrPlatform platform.Telebirr,
	ahmaraBankPlatform platform.AmharaBank,
	zemenBankPlatform platform.ZemenBank,
	merchantPersistence storage.Merchant,
	callBack storage.CallBack,
	httpClient platform.HTTPClient,
	mpesaParams state.MPesaConfig,
	discount storage.Discount,
	etSwitch platform.EtSwitch,
	topayURL string,
	manager nexus.NexusManager,
	pubsub platform.PubSub,
	paymenProvider storage.PaymentProvider,
	config storage.Config,
	account storage.Accounts,
	wallet storage.Wallet,

) module.PaymentIntent {
	return &paymentIntent{
		logger:                   logger,
		paymentPersistence:       paymentPersistence,
		customerPersistence:      customerPersistence,
		paymentMethodPersistence: paymentMethodPersistence,
		currencyPersistence:      currencyPersistence,
		enatBankPlatform:         enatBankPlatform,
		mpesaPlatform:            mpesaPlatform,
		userWalletPersistence:    userWalletPersistence,
		sso:                      sso,
		userPersistence:          userPersistence,

		acc:                 acc,
		telebirrPlatform:    telebirrPlatform,
		accountingParams:    accountingParams,
		ahmaraBankPlatform:  ahmaraBankPlatform,
		zemenBankPlatform:   zemenBankPlatform,
		merchantPersistence: merchantPersistence,
		callBack:            callBack,
		httpClient:          httpClient,
		mpesaParams:         mpesaParams,
		topayURL:            topayURL,
		discount:            discount,
		etSwitch:            etSwitch,
		manager:             manager,
		pubsub:              pubsub,
		paymentProvider:     paymenProvider,
		config:              config,
		account:             account,
		wallet:              wallet,
	}
}

func (p *paymentIntent) InitPaymentIntent(ctx context.Context, mID string,
	param dto.InitPaymentIntent) (*dto.PaymentIntent, error) {
	pm, _, err := p.paymentMethodPersistence.GetAllPaymentMethods(ctx, pagewave.FilterParams{})
	if err != nil {
		return nil, err
	}

	if err := param.Validate(pm); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.logger.Error(ctx,
			"Invalid Input", zap.Error(err))

		return nil, err
	}

	merchantID, err := uuid.Parse(mID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		p.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", mID))

		return nil, err
	}

	merchant, err := p.merchantPersistence.GetMerchantByID(ctx, merchantID)
	if err != nil {
		return nil, err
	}

	currency, err := p.currencyPersistence.GetCurrenciesByID(ctx, param.CurrencyID)
	if err != nil {
		return nil, err
	}

	param.Customer.MerchantID = merchant.ID

	customer, err := p.customerPersistence.CreateCustomer(ctx, param.Customer)
	if err != nil {
		return nil, err
	}

	if param.CallBackURL == "" {
		param.CallBackURL = merchant.CallbackURL
	}

	if param.ReturnURL == "" {
		param.ReturnURL = merchant.ReturnURL
	}

	hash, err := utils.GenerateHash(uuid.NewString()+time.Now().String()+utils.CapitalLetters, 8)
	if err != nil {
		return nil, err
	}

	config, err := p.config.GetConfig(ctx)
	if err != nil {
		return nil, err
	}

	wallet, err := p.getTargetWallet(ctx, merchant.ID, param.WalletID)
	if err != nil {
		return nil, err
	}

	if wallet.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("the selected wallet is not active")
		p.logger.Error(ctx,
			"the selected wallet is not active", zap.String("wallet status",
				string(wallet.Status)), zap.Error(err))

		return nil, err
	}

	if wallet.Type == constant.WalletTypeGig {
		pc := []uuid.UUID{}

		for _, p := range wallet.PaymentChannels {
			pc = append(pc, p.ID)
		}

		param.PaymentMethodList = pc
	}

	pay, err := p.paymentPersistence.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ThirdPartyPaymentID: param.ThirdPartyPaymentID,
		PaymentType:         constant.PaymentTypeOneTime,
		Status:              constant.StatusPending,
		Amount:              param.Amount,
		CallBackURL:         param.CallBackURL,
		ReturnURL:           param.ReturnURL,
		BranchID:            param.BranchID,
		MerchantID:          merchant.ID,
		Description:         param.Description,
		Extra:               param.Extra,
		BillRefNO:           hash,
		SplitBill:           param.SplitBill,
		CurrencyID:          param.CurrencyID,
		CustomerID:          customer.ID,
		ConfigVersion:       config.Version,
		PaymentMethodList:   param.PaymentMethodList,
		SplitPaymentRules:   param.SplitPaymentRules,
		WalletID:            wallet.ID,
	})
	if err != nil {
		return nil, err
	}

	pay.Customer = customer
	pay.Merchant = *merchant
	pay.Currency = *currency
	pay.Wallet = *wallet
	pay.TopayURL = fmt.Sprintf(p.topayURL, pay.ID.String())

	return pay, nil
}

func (p *paymentIntent) ConfirmPaymentIntent(ctx context.Context,
	paymentID string, param dto.ConfirmPaymentIntent) (interface{}, error) {
	paymentMethod, err := p.paymentMethodPersistence.GetPaymentMethodByID(ctx, param.PaymentMethod)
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

	if err := param.Validate(*paymentMethod); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.logger.Error(ctx,
			"Invalid Input", zap.Error(err))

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

	method := map[constant.PaymentProvider]func(
		ctx context.Context,
		paymentIntent dto.PaymentIntent,
		param dto.ConfirmPaymentIntent,
		discountValue decimal.Decimal,
		paymentMethod dto.PaymentMethod,
	) (interface{}, error){
		constant.EnatBank:   p.confirmPaymentWithEnatBank,
		constant.Telebirr:   p.confirmPaymentWithTeleBirr,
		constant.Zemen:      p.confirmPaymentWithZemenBank,
		constant.MPesa:      p.confirmPaymentWithMpesa,
		constant.AmharaBank: p.confirmPaymentWithAmharaBank,
		constant.EtSwitch:   p.confirmPaymentWithEtSwitch,
	}

	py, ok := method[paymentMethod.Name]
	if !ok {
		err := errors.ErrBadRequest.New("unsupported payment method provided")
		p.logger.Error(ctx,
			"unsupported payment method provided", zap.Error(err))

		return nil, err
	}

	if _, err := p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:     payment.ID,
		Status: constant.StatusProcessing,
	}); err != nil {
		return nil, err
	}

	discountValue, err := p.calculateDiscountWeb(ctx, param.DiscountCode,
		paymentMethod.ID, *payment)
	if err != nil {
		return nil, err
	}

	res, err := py(ctx, *payment, param, discountValue, *paymentMethod)
	if err != nil {
		if _, err := p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:           payment.ID,
			Status:       constant.StatusFailed,
			ReasonFailed: err.Error(),
		}); err != nil {
			return nil, err
		}

		return nil, err
	}

	return res, nil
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

	p.HandleOnetimeCallback(ctx, dto.CreateCallbackParams{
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
	}, payment)
	return nil, nil
}
func (p *paymentIntent) userHavesufficientBalance(ctx context.Context,
	walletID string,
	amount decimal.Decimal) (bool, error) {
	wallet, err := p.acc.GetAccount(ctx, walletID)
	if err != nil {
		return false, err
	}

	if wallet.Data.Balance.LessThan(amount) {
		return false, nil
	}

	return true, nil
}
func (p *paymentIntent) ValidateCustomer(ctx context.Context,
	paymentID string, param dto.ValidateCustomerConsent) error {
	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.logger.Error(ctx,
			"Invalid Input", zap.Error(err))

		return err
	}

	pID, err := uuid.Parse(paymentID)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid payment id")
		p.logger.Error(ctx,
			"Invalid Input", zap.Error(err))

		return err
	}

	payment, err := p.paymentPersistence.GetPaymentIntentDetail(ctx, pID, uuid.Nil)
	if err != nil {
		return err
	}

	if payment.Status == constant.StatusProcessing {
		err := errors.ErrBadRequest.New("your request is being processed")
		p.logger.Error(ctx, "payment is on process",
			zap.Any("payment-id", payment.ID), zap.Error(err))

		return err
	}

	if payment.Status != constant.StatusPending {
		err := errors.ErrBadRequest.New("the request has already been completed,failed, or has expired")
		p.logger.Error(ctx, "the request has already been completed,failed, or has expired",
			zap.Any("payment-id", payment.ID), zap.Error(err))

		return err
	}

	paymentMethod, err := p.paymentMethodPersistence.GetPaymentMethodByID(ctx, param.PaymentMethodID)
	if err != nil {
		return err
	}

	if paymentMethod.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("the payment method is not active")
		p.logger.Error(ctx,
			"the payment method is not active", zap.String("method status",
				string(paymentMethod.Status)), zap.Error(err))

		return err
	}

	if paymentMethod.WebSupport != constant.StatusBoolYes {
		err := errors.ErrBadRequest.New("the payment method does not support web payment")
		p.logger.Error(ctx,
			"the payment method does not support web payment",
			zap.Any("Payment Method:", paymentMethod), zap.Error(err))

		return err
	}

	method := map[constant.PaymentProvider]func(
		ctx context.Context,
		paymentIntent dto.PaymentIntent,
		customerConsent dto.ValidateCustomerConsent,
	) error{
		constant.AmharaBank: p.validateAmharaBankCustomer,
		constant.Zemen:      p.validateZemenBankCustomer,
	}

	py, ok := method[paymentMethod.Name]
	if !ok {
		err := errors.ErrBadRequest.New("unsupported payment method provided")
		p.logger.Error(ctx,
			"unsupported payment method provided", zap.Error(err))

		return err
	}

	return py(ctx, *payment, param)
}

func (p *paymentIntent) GetPaymentList(
	ctx context.Context,
	param pagewave.PgnFltQueryParams) ([]dto.PaymentIntent, *response.MetaData, error) {
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:   "third_party_payment_id",
			Type:   pagewave.String,
			DBName: "p.third_party_payment_id",
		},
		{
			Name:   "payment_type",
			Type:   pagewave.String,
			DBName: "p.payment_type",
		},
		{
			Name:   "amount",
			Type:   pagewave.Number,
			DBName: "p.amount",
		},
		{
			Name:          "currency_id",
			Type:          pagewave.String,
			DBName:        "p.currency_id",
			DisableSearch: true,
		},
		{
			Name:          "branch_id",
			Type:          pagewave.String,
			DBName:        "p.branch_id",
			DisableSearch: true,
		},
		{
			Name:   "bill_ref_no",
			Type:   pagewave.String,
			DBName: "p.bill_ref_no",
		},
		{
			Name:   "split_bill",
			Type:   pagewave.String,
			DBName: "p.split_bill",
		},
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.StatusProcessing),
				string(constant.StatusPending),
				string(constant.StatusSucceeded),
				string(constant.StatusFailed),
			},
			DBName: "p.status",
		},
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "p.updated_at",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "p.created_at",
		},
		{
			Name:   "customer_name",
			Type:   pagewave.String,
			DBName: "cu.full_name",
		},
		{
			Name:   "customer_phone_number",
			Type:   pagewave.String,
			DBName: "cu.phone_number",
		},
		{
			Name:   "customer_email",
			Type:   pagewave.String,
			DBName: "cu.email",
		},
		{
			Name: "customer_status",
			Type: pagewave.Enum,
			Values: []string{string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "cu.status",
		},
		{
			Name:   "customer_created_at",
			Type:   pagewave.Date,
			DBName: "cu.created_at",
		},
		{
			Name:   "customer_updated_at",
			Type:   pagewave.Date,
			DBName: "cu.updated_at",
		},
		{
			Name:          "merchant_id",
			Type:          pagewave.String,
			DBName:        "p.merchant_id",
			DisableSearch: true,
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 10,
	})
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
		p.logger.Error(ctx, "invalid filed provided for filter param", zap.Error(err))

		return nil, nil, err
	}

	return p.paymentPersistence.GetPaymentList(ctx, filter)
}
func (p *paymentIntent) GetPaymentIntentDetailByID(ctx context.Context, paymentIntentID,
	merchantID string) (*dto.PaymentIntentDetail, error) {
	mID := uuid.Nil

	var err error

	if merchantID != "" {
		mID, err = uuid.Parse(merchantID)
		if err != nil {
			err = errors.ErrInvalidUserInput.Wrap(err, "merchant_id must be valid uuid")
			p.logger.Error(ctx, "invalid merchant id",
				zap.String("merchant-id", merchantID), zap.Error(err))

			return nil, err
		}
	}

	pID, err := uuid.Parse(paymentIntentID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err,
			"payment-intent-id must be valid uuid")
		p.logger.Error(ctx, "invalid payment-intent id",
			zap.String("payment-intent-id", paymentIntentID), zap.Error(err))

		return nil, err
	}

	pm, _, err := p.paymentMethodPersistence.GetAllPaymentMethods(ctx, pagewave.FilterParams{})
	if err != nil {
		return nil, err
	}

	pi, err := p.paymentPersistence.GetPaymentIntentDetail(ctx, pID, mID)
	if err != nil {
		return nil, err
	}

	automaticDiscount, err := p.ValidateAutomaticWebDiscount(ctx, *pi)
	if err != nil {
		return nil, err
	}

	return &dto.PaymentIntentDetail{
		PaymentIntent:         *pi,
		AllowedPaymentMethods: AllowedPaymentMethods(pm, *pi),
		AutomaticDiscount:     *automaticDiscount,
	}, err
}

func (p *paymentIntent) calculateDiscountWeb(ctx context.Context,
	discountCode string, paymentMethodID uuid.UUID,
	pi dto.PaymentIntent) (decimal.Decimal, error) {
	if discountCode == "" {
		// If no discount code is provided, attempt to apply an active automatic discount
		return p.HandleAutomaticWebDiscount(ctx, paymentMethodID, pi)
	}

	// Validate Discount
	discount, ok, err := p.discount.GetActivePaymentDiscount(ctx, dto.FetchActiveDiscountParams{
		DiscountCode:    discountCode,
		MerchantID:      pi.MerchantID,
		PaymentMethodID: paymentMethodID,
	})
	if err != nil {
		return decimal.Zero, err
	}

	if !ok {
		err := errors.ErrInvalidUserInput.New("The discount is not currently active")
		p.logger.Error(ctx, "The discount is not currently active",
			zap.Error(err), zap.String("discount_code", discountCode))

		return decimal.Zero, err
	}

	exist, err := p.paymentPersistence.CheckWebDiscountUsage(ctx, dto.CheckWebDiscountUsageParams{
		ID:         pi.ID,
		DiscountID: discount.ID,
		CustomerID: pi.Customer.ID,
	})
	if err != nil || !exist {
		return decimal.Zero, err
	}

	// Add discount Code to UserSubscriptions
	if _, err := p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:         pi.ID,
		DiscountID: discount.ID,
	}); err != nil {
		return decimal.Zero, err
	}

	if discount.DiscountType == constant.AmountTypePercentage {
		return pi.Amount.Mul(discount.Amount.Div(decimal.NewFromInt(100))), nil
	}

	return discount.Amount, nil
}

func (p *paymentIntent) HandleAutomaticWebDiscount(ctx context.Context,
	paymentMethodID uuid.UUID, pi dto.PaymentIntent) (decimal.Decimal, error) {
	autoDiscount, ok, err := p.discount.GetActiveAutomaticOneTimeDiscount(ctx, dto.FetchActiveDiscountParams{
		MerchantID:      pi.MerchantID,
		PaymentMethodID: paymentMethodID,
	})
	if err != nil {
		return decimal.Zero, err
	}

	if !ok {
		return decimal.Zero, nil
	}

	exist, err := p.paymentPersistence.CheckWebDiscountUsage(ctx, dto.CheckWebDiscountUsageParams{
		ID:         pi.ID,
		DiscountID: autoDiscount.ID,
		CustomerID: pi.Customer.ID,
	})
	if err != nil {
		return decimal.Zero, err
	}

	if !exist {
		return decimal.Zero, nil
	}

	// Mark the discount as used by attaching its ID to the payment intent
	if _, err := p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:         pi.ID,
		DiscountID: autoDiscount.ID,
	}); err != nil {
		return decimal.Zero, err
	}

	if autoDiscount.DiscountType == constant.AmountTypePercentage {
		return pi.Amount.Mul(autoDiscount.Amount.Div(decimal.NewFromInt(100))), nil
	}

	return autoDiscount.Amount, nil
}

func (p *paymentIntent) ValidateAutomaticWebDiscount(ctx context.Context,
	pi dto.PaymentIntent) (*dto.DiscountApplicationDetail, error) {
	autoDiscount, eligible, err := p.discount.GetActiveAutomaticOneTimeDiscount(ctx, dto.FetchActiveDiscountParams{
		MerchantID: pi.MerchantID,
	})
	if err != nil {
		return nil, err
	}

	if !eligible {
		return &dto.DiscountApplicationDetail{
			Applied: constant.StatusBoolNO,
			Message: "Discount cannot be applied. It may be expired or has reached its usage limit.",
		}, nil
	}
	// Check if discount is valid for the current payment method
	if len(pi.PaymentMethodList) > 0 && len(autoDiscount.PaymentMethodIDs) > 0 {
		validPaymentMethodIDs := make([]uuid.UUID, 0)

		for _, pm := range autoDiscount.PaymentMethodIDs {
			if utils.Contains(pm, pi.PaymentMethodList) {
				validPaymentMethodIDs = append(validPaymentMethodIDs, pm)
			}
		}

		if len(validPaymentMethodIDs) == 0 {
			return &dto.DiscountApplicationDetail{
				Applied: constant.StatusBoolNO,
				Message: "This discount is not valid for the selected payment method.",
			}, nil
		}

		autoDiscount.PaymentMethodIDs = validPaymentMethodIDs
	}

	discountValue := autoDiscount.Amount
	if autoDiscount.DiscountType == constant.AmountTypePercentage {
		discountValue = pi.Amount.Mul(autoDiscount.Amount.Div(decimal.NewFromInt(100)))
	}

	return &dto.DiscountApplicationDetail{
		Applied:   constant.StatusBoolYes,
		Message:   "Discount applied successfully",
		Discount:  *autoDiscount,
		OldAmount: pi.Amount,
		DiscountedAmount: pi.
			Amount.Sub(discountValue),
	}, nil
}

func AllowedPaymentMethods(pm []dto.PaymentMethod,
	pi dto.PaymentIntent) []dto.PaymentMethod {
	if pi.PaymentMethodList != nil {
		return FilterPaymentMethods(pm, pi.PaymentMethodList)
	} else if pi.Merchant.PaymentMethodList != nil {
		return FilterPaymentMethods(pm, pi.Merchant.PaymentMethodList)
	}

	return pm
}

func FilterPaymentMethods(pm []dto.PaymentMethod, id []uuid.UUID) []dto.PaymentMethod {
	res := []dto.PaymentMethod{}

	for _, p := range pm {
		for _, i := range id {
			if p.ID == i {
				res = append(res, p)
				break
			}
		}
	}

	return res
}

func (p *paymentIntent) getTargetWallet(ctx context.Context, merchantID, walletID uuid.UUID) (*dto.Wallet, error) {
	if walletID != uuid.Nil {
		return p.wallet.GetWallet(ctx, walletID, merchantID)
	}

	return p.wallet.GetPrimaryWalletByMerchantID(ctx, merchantID)
}

func (p *paymentIntent) GetTransactionSummary(ctx context.Context,
	req dto.TransactionComparisonSummaryRequest, merchantID string) (*dto.TransactionSummaryComparisonResponse, error) {
	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "merchant_id must be a valid UUID")
		p.logger.Error(ctx, "invalid merchant id",
			zap.String("merchant-id", merchantID), zap.Error(err))

		return nil, err
	}

	if err := req.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.logger.Error(ctx,
			"Invalid Input", zap.Error(err))

		return nil, err
	}

	result1, err := p.paymentPersistence.GetTransactionSummary(ctx,
		req.ComparedBy,
		req.PaymentType,
		req.StartDate1,
		req.EndDate1,
		mID)
	if err != nil {
		return nil, err
	}

	result2, err := p.paymentPersistence.GetTransactionSummary(ctx,
		req.ComparedBy,
		req.PaymentType,
		req.StartDate2,
		req.EndDate2,
		mID)
	if err != nil {
		return nil, err
	}

	return &dto.TransactionSummaryComparisonResponse{
		Period1: result1,
		Period2: result2,
	}, nil
}

func (p *paymentIntent) GetPaymentTypeSummaryByMerchant(
	ctx context.Context,
	merchantID string,
	req dto.PaymentTypeSummaryByMerchantQuery,
) (*dto.PaymentTypeSummaryByMerchantResponse, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, err.Error())
		p.logger.Error(ctx, "invalid payment summary request",
			zap.Time("curr_window_start", req.StartDate),
			zap.Time("curr_window_end", req.EndDate),
		)

		return nil, err
	}

	// Parse merchant ID
	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		p.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, err
	}

	summary, err := p.paymentPersistence.PaymentTypeSummaryByMerchant(ctx, dto.PaymentTypeSummaryByMerchantParams{
		MerchantID: mID,
		StartDate:  req.StartDate,
		EndDate:    req.EndDate,
	})
	if err != nil {
		return nil, err
	}

	// Build response
	return &dto.PaymentTypeSummaryByMerchantResponse{
		StartDate: req.StartDate,
		EndDate:   req.EndDate,
		Summary:   *summary,
	}, nil
}
