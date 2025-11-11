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
	paymentcore "paymentgateway/internal/module/payment_core"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"
	promise "paymentgateway/platform/routine"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/nexus.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/testproject/merchantportalclient.git"
	mpc "dev.azure.com/2f-capital/testproject/merchantportalclient.git/checkout/onetime"
	"github.com/dongri/phonenumber"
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
	awashPlatform      platform.Awash
	// Biller
	driver struct {
		ShortCode   string
		DriverPhone string
		Amount      float64
	}
	discount                  storage.Discount
	topayURL                  string
	etSwitch                  platform.EtSwitch
	manager                   nexus.NexusManager
	pubsub                    platform.PubSub
	paymentProvider           storage.PaymentProvider
	account                   storage.Accounts
	config                    storage.Config
	wallet                    storage.Wallet
	billSharingPersistence    storage.BillShare
	paymentRequestPersistence storage.PaymentRequest
	// ride food
	pgCallBackURL     string
	portalCheckoutURL string
	timeOut           time.Duration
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
	billSharingPersistence storage.BillShare,
	pgCallBackURL string,
	portalCheckoutURL string,
	timeOut time.Duration,
	awashPlatform platform.Awash,
	paymentRequestPersistence storage.PaymentRequest,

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

		acc:                       acc,
		telebirrPlatform:          telebirrPlatform,
		accountingParams:          accountingParams,
		ahmaraBankPlatform:        ahmaraBankPlatform,
		zemenBankPlatform:         zemenBankPlatform,
		merchantPersistence:       merchantPersistence,
		callBack:                  callBack,
		httpClient:                httpClient,
		mpesaParams:               mpesaParams,
		topayURL:                  topayURL,
		discount:                  discount,
		etSwitch:                  etSwitch,
		manager:                   manager,
		pubsub:                    pubsub,
		paymentProvider:           paymenProvider,
		config:                    config,
		account:                   account,
		wallet:                    wallet,
		pgCallBackURL:             pgCallBackURL,
		portalCheckoutURL:         portalCheckoutURL,
		billSharingPersistence:    billSharingPersistence,
		awashPlatform:             awashPlatform,
		paymentRequestPersistence: paymentRequestPersistence,
		timeOut:                   timeOut,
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

	phone := phonenumber.Parse(param.Customer.PhoneNumber, "ET")
	if phone == "" {
		err := errors.ErrInvalidUserInput.New("invalid phone number")

		p.logger.Error(ctx, "invalid phone number")

		return nil, err
	}

	param.Customer.PhoneNumber = phone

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

	ref, err := utils.GenerateHash(uuid.NewString()+time.Now().String()+utils.CapitalLetters, 8)
	if err != nil {
		p.logger.Error(ctx, "failed to generate payment reference", zap.Error(err))
		return nil, errors.ErrInternalServerError.Wrap(err, "failed to generate payment reference")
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
		BillRefNO:           ref,
		SplitBill: func() constant.StatusBool {
			if len(param.SplitPaymentRules) > 0 {
				return constant.StatusBoolYes
			}

			return constant.StatusBoolNO
		}(),
		CurrencyID:        param.CurrencyID,
		CustomerID:        customer.ID,
		ConfigVersion:     config.Version,
		PaymentMethodList: param.PaymentMethodList,
		SplitPaymentRules: param.SplitPaymentRules,
		WalletID:          wallet.ID,
		Channel:           param.Channel,
	})
	if err != nil {
		return nil, err
	}

	pay.Customer = customer
	pay.Merchant = *merchant
	pay.Currency = *currency
	pay.Wallet = *wallet
	pay.TopayURL = fmt.Sprintf(p.topayURL, pay.ID.String())

	if param.Extra != nil && param.Extra["source"] == "ride_food" {
		oneTimeRsp, err := mpc.OneTimePayment(ctx, mpc.PaymentRequest{
			ProductPaymentID: pay.ID.String(),
			CustomerName:     customer.FullName,
			CustomerPhone:    customer.PhoneNumber,
			TransactionName:  string(constant.PaymentTypeOneTime),
			CustomerType:     "USER",
			Amount:           param.Amount.String(),
			CallbackURL:      p.pgCallBackURL,
			Action:           merchantportalclient.TOP_UP,
			PaymentReturnURL: merchant.ReturnURL,
			ReturnURL:        pay.ReturnURL,
			Extra:            merchantportalclient.TOP_UP,
		})
		if err != nil {
			if _, err := p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
				ID:           pay.ID,
				Status:       constant.StatusFailed,
				ReasonFailed: err.Error(),
			}); err != nil {
				return nil, err
			}

			err := errors.ErrBadRequest.Wrap(err, err.Error())
			p.logger.Warn(ctx, "error in merchant portal", zap.Error(err))

			return nil, err
		}

		pay.TopayURL = p.portalCheckoutURL + oneTimeRsp.Data.ID.String()
	}

	return pay, nil
}

func (p *paymentIntent) ConfirmPaymentIntent(
	ctx context.Context,
	paymentID string,
	param dto.ConfirmPaymentIntent,
) (*dto.PaymentProcessResponse, error) {
	pmID, err := uuid.Parse(param.PaymentMethod)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid payment method id")
		p.logger.Error(ctx, "invalid payment method id",
			zap.Error(err),
			zap.String("payment method-id", param.PaymentMethod))

		return nil, err
	}

	method, err := p.paymentMethodPersistence.GetPaymentMethodByID(ctx, pmID)
	if err != nil {
		return nil, err
	}

	if method.Status != constant.StatusActive || method.WebSupport != constant.StatusBoolYes {
		err := errors.ErrBadRequest.New("unsupported or inactive payment method")
		p.logger.Error(ctx,
			"unsupported or inactive payment method",
			zap.Any("Payment Method:", method), zap.Error(err))

		return nil, err
	}

	if err := param.Validate(*method); err != nil {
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

	intent, err := p.paymentPersistence.GetPaymentIntentDetail(ctx, pID, uuid.Nil)
	if err != nil {
		return nil, err
	}

	if intent.Status == constant.StatusProcessing {
		err := errors.ErrBadRequest.New("your request is being processed")
		p.logger.Error(ctx, "payment is on process",
			zap.Any("intent-id", intent.ID), zap.Error(err))

		return nil, err
	}

	if intent.Status != constant.StatusPending {
		err := errors.ErrBadRequest.New("the request has already been completed,cancelled, or has expired")
		p.logger.Error(ctx, "the request has already been completed,cancelled, or has expired",
			zap.Any("intent-id", intent.ID), zap.Error(err))

		return nil, err
	}

	confirmRegistry := map[constant.PaymentProvider]func(
		ctx context.Context,
		intent dto.PaymentIntent,
		arg dto.ConfirmPaymentIntent,
		discountValue decimal.Decimal,
		method dto.PaymentMethod,
	) (*dto.PaymentProcessResponse, error){
		constant.EnatBank:   p.confirmPaymentWithEnatBank,
		constant.Telebirr:   p.confirmPaymentWithTeleBirr,
		constant.Zemen:      p.confirmPaymentWithZemenBank,
		constant.MPesa:      p.confirmPaymentWithMpesa,
		constant.AmharaBank: p.confirmPaymentWithAmharaBank,
		constant.EtSwitch:   p.confirmPaymentWithEtSwitch,
		constant.Awash:      p.confirmPaymentWithAwashBank,
		constant.Wallet:     p.ConfirmPaymentWithWallet,
		constant.USSDPush:   p.confirmPaymentWithUSSDPush,
	}

	discSvc := paymentcore.NewDiscountService(p.logger, p.discount, p.paymentPersistence)

	// Discount via centralized service
	dv, err := discSvc.Calculate(ctx, param.DiscountCode, method.ID, *intent)
	if err != nil {
		return nil, err
	}

	fn, ok := confirmRegistry[method.Name]
	if !ok {
		if _, err := p.handleFailedPayment(ctx, intent.ID, "unsupported payment method provided"); err != nil {
			return nil, err
		}

		p.logger.Error(ctx, "unsupported payment method provided",
			zap.Any("Payment Method:", method))

		return nil, errors.ErrBadRequest.New("unsupported payment method provided")
	}

	if _, err := p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:              intent.ID,
		Status:          constant.StatusProcessing,
		PaymentMethodID: pmID,
	}); err != nil {
		return nil, err
	}

	res, err := fn(ctx, *intent, param, dv, *method)
	if err != nil {
		if _, err := p.handleFailedPayment(ctx, intent.ID, err.Error()); err != nil {
			return nil, err
		}

		return nil, err
	}

	return res, nil
}

func (p *paymentIntent) InitWalletTopUpIntent(
	ctx context.Context,
	param dto.InitDeposit,
) (*dto.PaymentProcessResponse, error) {
	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.logger.Error(ctx, "invalid Input", zap.Error(err))

		return nil, err
	}

	paymentMethod, err := p.paymentMethodPersistence.GetPaymentMethodByID(ctx, param.PaymentMethod)
	if err != nil {
		return nil, err
	}

	if paymentMethod.WebSupport != constant.StatusBoolYes {
		err := errors.ErrBadRequest.New("the payment method does not support web payment")
		p.logger.Error(ctx, "the payment method does not support web payment",
			zap.Any("Payment Method:", paymentMethod), zap.Error(err))

		return nil, err
	}

	if paymentMethod.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("the payment method is not active")
		p.logger.Error(ctx, "the payment method is not active",
			zap.String("method status", string(paymentMethod.Status)), zap.Error(err))

		return nil, err
	}

	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		p.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	// Get currency details
	currency, err := p.currencyPersistence.GetCurrenciesByID(ctx, param.CurrencyID)
	if err != nil {
		return nil, err
	}

	// Get system config
	config, err := p.config.GetConfig(ctx)
	if err != nil {
		return nil, err
	}

	// Generate unique bill reference
	ref, err := utils.GenerateHash(uuid.NewString()+user.SsoID, 8)
	if err != nil {
		p.logger.Error(ctx, "failed to generate payment reference", zap.Error(err))
		return nil, errors.ErrInternalServerError.Wrap(err, "failed to generate payment reference")
	}

	if param.PaymentReason == "" {
		param.PaymentReason = ""
	}

	// Create the payment intent with TOPUP type
	pay, err := p.paymentPersistence.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		PaymentType:   constant.PaymentTypeTopUp,
		Status:        constant.StatusProcessing,
		Amount:        param.Amount,
		Description:   param.PaymentReason,
		CurrencyID:    param.CurrencyID,
		ConfigVersion: config.Version,
		BillRefNO:     ref,
		ReturnURL:     param.ReturnURL,
		Extra:         param.Extra,
		SplitBill:     constant.StatusBoolNO,

		PayerUserID: user.SsoID,
	})
	if err != nil {
		return nil, err
	}

	// Set related entities
	pay.Currency = *currency

	// Immediately call payment provider to get payment URL
	providerRegistry := map[constant.PaymentProvider]func(
		ctx context.Context,
		intent dto.PaymentIntent,
		arg dto.ConfirmPaymentIntent,
		discountValue decimal.Decimal,
		method dto.PaymentMethod,
	) (*dto.PaymentProcessResponse, error){
		constant.EnatBank:   p.confirmPaymentWithEnatBank,
		constant.Telebirr:   p.confirmPaymentWithTeleBirr,
		constant.Zemen:      p.confirmPaymentWithZemenBank,
		constant.MPesa:      p.confirmPaymentWithMpesa,
		constant.AmharaBank: p.confirmPaymentWithAmharaBank,
		constant.EtSwitch:   p.confirmPaymentWithEtSwitch,
		constant.Awash:      p.confirmPaymentWithAwashBank,
		constant.USSDPush:   p.confirmPaymentWithUSSDPush,
	}

	providerFn, ok := providerRegistry[paymentMethod.Name]
	if !ok {
		// Update payment intent status to failed
		if _, updateErr := p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:           pay.ID,
			Status:       constant.StatusFailed,
			ReasonFailed: "unsupported payment method for topup",
		}); updateErr != nil {
			p.logger.Error(ctx, "failed to update payment intent status", zap.Error(updateErr))
		}

		p.logger.Error(ctx, "unsupported payment method for topup",
			zap.String("payment_method", string(paymentMethod.Name)))

		return nil, errors.ErrBadRequest.New("unsupported payment method for topup")
	}

	// Call payment provider with empty confirmation params (for topup initiation)
	emptyConfirm := dto.ConfirmPaymentIntent{}

	standardizedResponse, err := providerFn(ctx, *pay, emptyConfirm, decimal.Zero, *paymentMethod)
	if err != nil {
		// Update payment intent status to failed
		if _, updateErr := p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:           pay.ID,
			Status:       constant.StatusFailed,
			ReasonFailed: err.Error(),
		}); updateErr != nil {
			return nil, updateErr
		}

		return nil, err
	}

	return standardizedResponse, nil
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
			Name:          "payment_request_id",
			Type:          pagewave.String,
			DBName:        "p.payment_request_id",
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
			DBName: "p.split_bill::text",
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

	// Use centralized DiscountService for automatic discount preview
	discSvc := paymentcore.NewDiscountService(p.logger, p.discount, p.paymentPersistence)

	automaticDiscount, err := discSvc.AutoValidate(ctx, *pi)
	if err != nil {
		return nil, err
	}

	return &dto.PaymentIntentDetail{
		PaymentIntent:         *pi,
		AllowedPaymentMethods: AllowedPaymentMethods(pm, *pi),
		AutomaticDiscount:     *automaticDiscount,
	}, err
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
			zap.Error(err),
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
func (p *paymentIntent) GetSplitDashboard(
	ctx context.Context,
	merchantID string,
	req dto.SplitDashboardQuery,
) (*dto.SplitDashboardResponse, error) {
	if merchantID == "" {
		err := errors.ErrInvalidUserInput.New("merchant_id is required")
		p.logger.Error(ctx, "missing merchant id", zap.Error(err))

		return nil, err
	}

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

	data, err := p.paymentPersistence.GetSplitDashboard(ctx, mID, req)
	if err != nil {
		return nil, err
	}

	res := &dto.SplitDashboardResponse{
		GraphEntries:            data.GraphEntries,
		Summary:                 data.Summary,
		ActiveSubMerchantsCount: data.ActiveSubMerchantsCount,
		ActiveSubMerchants:      data.ActiveSubMerchants,
	}

	return res, nil
}

func (p *paymentIntent) ProcessProviderCallback(
	ctx context.Context,
	sc dto.WebPaymentConfirmation,
) (*dto.PaymentIntent, error) {
	if sc.PaymentSucceeded != constant.StatusBoolYes {
		return p.handleFailedPayment(ctx, sc.PaymentID, sc.ReasonFailed)
	}

	intent, err := p.paymentPersistence.GetPaymentIntentDetail(ctx, sc.PaymentID, uuid.Nil)
	if err != nil {
		return nil, err
	}

	if intent.Status == constant.StatusSucceeded {
		return intent, nil
	}

	if intent.Status != constant.StatusProcessing {
		err := errors.ErrBadRequest.New("invalid payment status")
		p.logger.Error(ctx, "invalid payment status",
			zap.Error(err),
			zap.String("payment-status", string(intent.Status)),
		)

		return nil, err
	}

	pm, err := p.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, sc.PaymentMethodName)
	if err != nil {
		return nil, err
	}

	//check if transaction already exist
	exist, err := p.paymentPersistence.CheckTransactionExists(ctx, sc.UniqueRefNo, pm.ID)
	if err != nil {
		return nil, err
	}

	if exist {
		err := errors.ErrBadRequest.New("transaction already exist by the given bill reference number")
		p.logger.Error(ctx, "transaction already exist",
			zap.Error(err),
			zap.String("payment_intents_id", sc.PaymentID.String()),
			zap.String("payment_method_id", pm.ID.String()),
			zap.String("bill_ref_no", sc.UniqueRefNo),
		)

		return nil, err
	}

	intent, err = p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:              intent.ID,
		PaymentMethodID: pm.ID,
		ProviderTransID: sc.UniqueRefNo,
		TransTime:       sc.TransTime,
		Status:          constant.StatusAccountingTransactionPending,
	})
	if err != nil {
		return nil, err
	}

	// Route to appropriate callback handler based on payment type
	var accResp *accounting_client.MakeTransactionResponse

	switch intent.PaymentType {
	case constant.PaymentTypeOneTime:
		accResp, err = p.webPaymentConfirmation(ctx, sc, *intent, *pm)
	case constant.PaymentTypeTopUp:
		accResp, err = p.processTopUpCallback(ctx, sc, *intent, *pm)
	case constant.PaymentTypeP2P:
		accResp, err = p.processP2PCallback(ctx, sc, *intent, *pm)
	default:
		// Unknown payment type - log and ignore
		p.logger.Warn(ctx, "unsupported payment type for callback",
			zap.String("payment_type", string(intent.PaymentType)),
			zap.String("payment_id", sc.PaymentID.String()))

		return nil, errors.ErrBadRequest.New("unsupported payment type for callback")
	}

	if err != nil {
		return nil, err
	}

	payment, err := p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:               intent.ID,
		AccTransactionID: accResp.Data.Transaction.ID,
		Status:           constant.StatusSucceeded,
	})
	if err != nil {
		return nil, err
	}

	// Send websocket notification
	p.sendWebsocketMessage(ctx, payment.ID, constant.StatusSucceeded)

	// Handle payment-type-specific post-processing
	if err := p.handlePostProcessing(ctx, payment, sc.PaymentMethodName); err != nil {
		p.logger.Error(ctx, "post-processing failed", zap.Error(err))
	}

	return payment, nil
}

func (p *paymentIntent) ListPaymentIntentsWithDetails(
	ctx context.Context,
	param pagewave.PgnFltQueryParams,
) ([]dto.PaymentIntentWithDetails, *response.MetaData, error) {
	userInfo, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		p.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, nil, err
	}

	filter, err := param.ToFilterParams([]pagewave.FieldType{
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
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.StatusProcessing),
				string(constant.StatusPending),
				string(constant.StatusSucceeded),
				string(constant.StatusFailed),
				string(constant.StatusAccountingTransactionPending),
			},
			DBName: "p.status",
		},
		{
			Name:   "third_party_payment_id",
			Type:   pagewave.String,
			DBName: "p.third_party_payment_id",
		},
		{
			Name:   "bill_ref_no",
			Type:   pagewave.String,
			DBName: "p.bill_ref_no",
		},
		{
			Name:   "description",
			Type:   pagewave.String,
			DBName: "p.description",
		},
		{
			Name:   "provider_trans_id",
			Type:   pagewave.String,
			DBName: "p.provider_trans_id",
		},
		{
			Name:   "trans_time",
			Type:   pagewave.Date,
			DBName: "p.trans_time",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "p.created_at",
		},
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "p.updated_at",
		},
		// Merchant fields
		{
			Name:   "merchant_name",
			Type:   pagewave.String,
			DBName: "m.merchant_name",
		},

		{
			Name:   "business_name",
			Type:   pagewave.String,
			DBName: "m.name",
		},
		{
			Name:   "merchant_email",
			Type:   pagewave.String,
			DBName: "m.email",
		},
		// Customer fields (for non-P2P/TOPUP payments)
		{
			Name:   "customer_name",
			Type:   pagewave.String,
			DBName: "cu.full_name",
		},
		{
			Name:   "customer_phone",
			Type:   pagewave.String,
			DBName: "cu.phone_number",
		},
		// User fields (for P2P/TOPUP payments)
		{
			Name:   "payer_first_name",
			Type:   pagewave.String,
			DBName: "payer_u.first_name",
		},
		{
			Name:   "payer_last_name",
			Type:   pagewave.String,
			DBName: "payer_u.last_name",
		},
		{
			Name:   "payer_phone",
			Type:   pagewave.String,
			DBName: "payer_u.phone",
		},
		{
			Name:   "participant_first_name",
			Type:   pagewave.String,
			DBName: "participant_u.first_name",
		},
		{
			Name:   "participant_last_name",
			Type:   pagewave.String,
			DBName: "participant_u.last_name",
		},
		{
			Name:   "participant_phone",
			Type:   pagewave.String,
			DBName: "participant_u.phone",
		},
		// Bill share fields
		{
			Name:   "bill_share_note",
			Type:   pagewave.String,
			DBName: "bs.note",
		},
		{
			Name: "bill_share_status",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
				string(constant.StatusSucceeded),
				string(constant.StatusFailed),
			},
			DBName: "bs.status",
		},
		// Payment link fields
		{
			Name:   "payment_link_title",
			Type:   pagewave.String,
			DBName: "pl.title",
		},
		{
			Name:   "payment_link_short_code",
			Type:   pagewave.String,
			DBName: "pl.code",
		},
		{
			Name:          "payment_request_id",
			Type:          pagewave.String,
			DBName:        "p.payment_request_id",
			DisableSearch: true,
		},
		{
			Name:          "channel",
			Type:          pagewave.String,
			DBName:        "p.channel",
			DisableSearch: true,
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 15,
	})
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
		p.logger.Error(ctx, "invalid filter params provided for payment intents with details", zap.Error(err))

		return nil, nil, err
	}

	return p.paymentPersistence.ListPaymentIntentsWithDetails(ctx, userInfo.Phone, filter)
}

func (p *paymentIntent) processTopUpCallback(
	ctx context.Context,
	sc dto.WebPaymentConfirmation,
	intent dto.PaymentIntent,
	method dto.PaymentMethod,
) (*accounting_client.MakeTransactionResponse, error) {
	// Type guard: only handle Topup payments
	if intent.PaymentType != constant.PaymentTypeTopUp {
		p.logger.Error(ctx, "Topup callback processor invoked for non-Topup payment type",
			zap.String("payment_type", string(intent.PaymentType)))

		return nil, errors.ErrBadRequest.New("Topup callback processor invoked for non-Topup payment type")
	}

	if intent.Status != constant.StatusAccountingTransactionPending {
		return &accounting_client.MakeTransactionResponse{}, nil
	}

	user, err := p.userPersistence.GetUserByID(ctx, intent.PayerUserID)
	if err != nil {
		return nil, err
	}

	// Build comprehensive transaction detail for topup
	detail := map[string]interface{}{
		// Core identifiers
		"payment_intent_id":     intent.ID,
		"type":                  constant.PaymentTypeTopUp,
		"detail_schema_version": "v2.0",

		// User information (consistent with P2P naming)
		"payer_user_id":         intent.PayerUserID,
		"payer_phone":           user.Phone,
		"payer_first_name":      user.FirstName,
		"payer_last_name":       user.LastName,
		"payer_middle_name":     user.MiddleName,
		"payer_full_name":       user.FirstName + " " + user.LastName,
		"payer_email":           user.Email,
		"payer_profile_picture": user.ProfilePicture,

		// Payment method details
		"payment_method_id":    method.ID,
		"payment_method_type":  method.Name,
		"payment_method_logo":  method.Logo,
		"payment_method_label": method.Label,

		// Financial details
		"amount":       intent.Amount.String(),
		"currency":     constant.ETB,
		"service_fee":  0,
		"vat_amount":   0,
		"provider_cut": 0,
		"net_amount":   intent.Amount.String(),

		// Transaction context
		"description":    intent.Description,
		"channel":        intent.Channel,
		"bill_ref_no":    sc.UniqueRefNo,
		"config_version": intent.ConfigVersion,

		// Timestamps
		"created_at":       intent.CreatedAt,
		"updated_at":       intent.UpdatedAt,
		"transaction_time": intent.TransTime,
	}

	accResp, err := p.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
		Transaction: accounting_client.Transaction{
			Type:                   accounting_client.TransactionTypeDeposit,
			ProductPaymentID:       intent.ID.String(),
			Note:                   string(intent.Description),
			PaymentReferenceNumber: sc.UniqueRefNo,
			Detail:                 detail,
		},
		Ledgers: []accounting_client.Ledgers{
			{
				AccountID:            sc.PaymentProviderAccount,
				CreditDebitIndicator: accounting_client.BalanceTypeDebit,
				Amount:               intent.Amount,
			},
			{
				AccountID:            user.WalletID,
				CreditDebitIndicator: accounting_client.BalanceTypeCredit,
				Amount:               intent.Amount,
			},
		},
	})
	if err != nil {
		p.logger.Error(ctx, "failed to create accounting transaction for wallet top-up",
			zap.String("payment_id", intent.ID.String()), zap.Error(err))

		return nil, errors.ErrAccountingClientError.Wrap(err, "unable to make transaction on accounting system")
	}

	return accResp, nil
}

// handlePostProcessing handles payment-type-specific post-processing after successful payment
func (p *paymentIntent) handlePostProcessing(
	ctx context.Context,
	intent *dto.PaymentIntent,
	paymentProvider constant.PaymentProvider,
) error {
	switch intent.PaymentType {
	case constant.PaymentTypeOneTime:
		return p.handleOneTimePostProcessing(ctx, *intent, paymentProvider)
	case constant.PaymentTypeP2P:
		return p.handleP2PPostProcessing(ctx, *intent)
	case constant.PaymentTypeTopUp:
		return nil
	default:
		p.logger.Warn(ctx, "unknown payment type for post-processing",
			zap.String("payment_type", string(intent.PaymentType)))

		return nil
	}
}

func (p *paymentIntent) handleFailurePostProcessing(
	ctx context.Context,
	intent *dto.PaymentIntent,
) error {
	switch intent.PaymentType {
	case constant.PaymentTypeP2P:
		return p.handleP2PFailurePostProcessing(ctx, *intent)
	case constant.PaymentTypeOneTime, constant.PaymentTypeTopUp:
		return nil
	default:
		p.logger.Warn(ctx, "unknown payment type for failure post-processing",
			zap.String("payment_type", string(intent.PaymentType)))

		return nil
	}
}

// ExpirePaymentIntents handles the cron job to expire payment intents
//
//	that have been in PENDING or PROCESSING status for 7days
func (p *paymentIntent) ExpirePaymentIntents(ctx context.Context) {
	timeoutMinutes := int32(p.timeOut.Minutes())
	expiredIntents, err := p.paymentPersistence.GetExpiredPaymentIntents(ctx, timeoutMinutes)
	if err != nil {
		p.logger.Error(ctx, "failed to get expired payment intents",
			zap.Error(err),
			zap.Int32("timeout", timeoutMinutes))
		return
	}

	if len(expiredIntents) == 0 {
		p.logger.Info(ctx, "no payment intents to expire")
		return
	}

	for i := range expiredIntents {
		intent := expiredIntents[i]
		promise.ExecuteRoutine(ctx, promise.Routine{
			Name: intent.ID.String(),
			Operation: func(ctx context.Context, log logit.Logger) {
				if err := p.expireIndividualPaymentIntent(ctx, intent); err != nil {
					log.Error(ctx, "failed to expire individual payment intent",
						zap.String("payment_intent_id", intent.ID.String()),
						zap.Error(err))
				} else {
					log.Info(ctx, "expired payment intent successfully",
						zap.String("payment_intent_id", intent.ID.String()))
				}
			},
			OnCancelled: func(ctx context.Context, log logit.Logger) {
				log.Error(ctx, "expiration routine timed out",
					zap.String("payment_intent_id", intent.ID.String()))
			},
		}, p.logger)
	}

	p.logger.Info(ctx, "successfully expired payment intents",
		zap.Int("count", len(expiredIntents)),
		zap.Int32("timeout_minutes", timeoutMinutes))
}

func (p *paymentIntent) expireIndividualPaymentIntent(ctx context.Context,
	intent dto.PaymentIntent) error {
	_, err := p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:           intent.ID,
		Status:       constant.StatusExpired,
		ReasonFailed: "Payment intent expired due to timeout",
	})
	if err != nil {
		return err
	}
	p.sendWebsocketMessage(ctx, intent.ID, constant.StatusExpired)

	return nil
}

func (p *paymentIntent) ListPaymentIntentsWithDetailsMerchant(
	ctx context.Context,
	merchantID string,
	param pagewave.PgnFltQueryParams,
) ([]dto.PaymentIntentWithDetails, *response.MetaData, error) {
	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")

		p.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, nil, err
	}

	filter, err := param.ToFilterParams([]pagewave.FieldType{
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
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.StatusProcessing),
				string(constant.StatusPending),
				string(constant.StatusSucceeded),
				string(constant.StatusFailed),
				string(constant.StatusAccountingTransactionPending),
			},
			DBName: "p.status",
		},
		{
			Name:   "third_party_payment_id",
			Type:   pagewave.String,
			DBName: "p.third_party_payment_id",
		},
		{
			Name:   "description",
			Type:   pagewave.String,
			DBName: "p.description",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "p.created_at",
		},
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "p.updated_at",
		},
		// Customer fields (for non-P2P/TOPUP payments)
		{
			Name:   "customer_name",
			Type:   pagewave.String,
			DBName: "cu.full_name",
		},
		{
			Name:   "customer_phone",
			Type:   pagewave.String,
			DBName: "cu.phone_number",
		},
		// Payment link fields
		{
			Name:   "payment_link_title",
			Type:   pagewave.String,
			DBName: "pl.title",
		},
		{
			Name:          "channel",
			Type:          pagewave.String,
			DBName:        "p.channel",
			DisableSearch: true,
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
		PerPage: 15,
	})
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
		p.logger.Error(ctx, "invalid filter params provided for payment intents with details",
			zap.Error(err))

		return nil, nil, err
	}

	return p.paymentPersistence.ListPaymentIntentsWithDetailsMerchant(ctx, mID, filter)
}
