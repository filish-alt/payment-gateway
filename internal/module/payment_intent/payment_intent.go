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
	"paymentgateway/platform/pubsub"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/nexus.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type paymentintent struct {
	logger                   logit.Logger
	paymentPersistance       storage.PaymentIntent
	currencyPersistance      storage.Currency
	paymentMethodPersistance storage.PaymentMethod
	customerPersistance      storage.Customer
	merchantPersistance      storage.Merchant
	telebirrPlatform         platform.Telebirr
	acc                      accounting_client.AccountingClient
	accountingParams         state.AccountingParams
	// Platform
	enatBankPlatform   platform.EnatBank
	mpesaPlatform      platform.MPesa
	ahmaraBankPlatform platform.AmharaBank
	zemenBankPlatform  platform.ZemenBank
	callBack           storage.CallBack
	httpClinet         platform.HTTPClient
	mpesaParams        state.MPesaConfig
	// Biller
	driver struct {
		ShortCode   string
		DriverPhone string
		Amount      float64
	}
	discount        storage.Discount
	topayURL        string
	etswitch        platform.EtSwitch
	manager         nexus.NexusManager
	pubsub          pubsub.PubSub
	EventType       string
	paymentProvider storage.PaymentProvider
	account         storage.Accounts
	config          storage.Config
}

func Init(logger logit.Logger,
	paymentPersistance storage.PaymentIntent,
	paymentMethodPersistance storage.PaymentMethod,
	customerPersistance storage.Customer,
	currencyPersistance storage.Currency,
	enatBankPlatform platform.EnatBank,
	mpesaPlatform platform.MPesa,
	acc accounting_client.AccountingClient,
	accountingParams state.AccountingParams,
	telebirrPlatform platform.Telebirr,
	ahmaraBankPlatform platform.AmharaBank,
	zemenBankPlatform platform.ZemenBank,
	merchantPersistance storage.Merchant,
	callBack storage.CallBack,
	httpClinet platform.HTTPClient,
	mpesaParams state.MPesaConfig,
	discount storage.Discount,
	etswitch platform.EtSwitch,
	topayURL string,
	manager nexus.NexusManager,
	pubsub pubsub.PubSub,
	EventType string,
	paymenProvider storage.PaymentProvider,
	config storage.Config,
	account storage.Accounts,
) module.PaymentIntent {
	return &paymentintent{
		logger:                   logger,
		paymentPersistance:       paymentPersistance,
		customerPersistance:      customerPersistance,
		paymentMethodPersistance: paymentMethodPersistance,
		currencyPersistance:      currencyPersistance,
		enatBankPlatform:         enatBankPlatform,
		mpesaPlatform:            mpesaPlatform,
		acc:                      acc,
		telebirrPlatform:         telebirrPlatform,
		accountingParams:         accountingParams,
		ahmaraBankPlatform:       ahmaraBankPlatform,
		zemenBankPlatform:        zemenBankPlatform,
		merchantPersistance:      merchantPersistance,
		callBack:                 callBack,
		httpClinet:               httpClinet,
		mpesaParams:              mpesaParams,
		topayURL:                 topayURL,
		discount:                 discount,
		etswitch:                 etswitch,
		manager:                  manager,
		pubsub:                   pubsub,
		EventType:                EventType,
		paymentProvider:          paymenProvider,
		config:                   config,
		account:                  account,
	}
}

func (p *paymentintent) InitPaymentIntent(ctx context.Context,
	param dto.InitPaymentIntent) (*dto.PaymentIntent, error) {
	pm, _, err := p.paymentMethodPersistance.GetAllPaymentMethods(ctx, pagewave.FilterParams{})
	if err != nil {
		return nil, err
	}
	if err := param.Validate(pm); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.logger.Error(ctx,
			"Invalid Input", zap.Error(err))
		return nil, err
	}
	var merchant *dto.Merchant
	if domain, ok := ctx.Value("x-domain").(string); ok {
		switch domain {
		case string(constant.Merchant):
			mID, ok := ctx.Value("x-tenant").(string)
			if !ok {
				err = errors.ErrInvalidUserInput.New("invalid merchant id")
				p.logger.Error(ctx, "invalid merchant id", zap.Error(err))
				return nil, err
			}
			merchantID, err := uuid.Parse(mID)
			if err != nil {
				err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
				p.logger.Error(
					ctx,
					"invalid merchant id",
					zap.Any("merchant-id", ctx.Value("x-tenant")),
					zap.Error(err),
				)
				return nil, err
			}

			merchant, err = p.merchantPersistance.GetMerchantByID(ctx, merchantID)
			if err != nil {
				return nil, err
			}
		case string(constant.User):
			m, ok := ctx.Value("x-merchant").(dto.Merchant)
			if !ok {
				err = errors.ErrInvalidUserInput.New("invalid merchant ")
				p.logger.Error(ctx, "invalid merchant id", zap.Any("merchant", ctx.Value("x-merchant")), zap.Error(err))
				return nil, err
			}

			merchant = &m
		}
	}

	currency, err := p.currencyPersistance.GetCurrenciesByID(ctx, param.CurrencyID)
	if err != nil {
		return nil, err
	}

	param.Customer.MerchantID = merchant.ID
	customer, err := p.customerPersistance.CreateCustomer(ctx, param.Customer)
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
	pay, err := p.paymentPersistance.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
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
	})
	if err != nil {
		return nil, err
	}

	pay.Customer = customer
	pay.Merchant = *merchant
	pay.Currency = *currency
	pay.TopayURL = fmt.Sprintf(p.topayURL, pay.ID.String())
	return pay, nil
}

func (p *paymentintent) ConfirmPaymentIntent(ctx context.Context,
	paymentID string, param dto.ConfirmPaymentIntent) (interface{}, error) {
	paymentMethod := &dto.PaymentMethod{}
	var err error
	if param.PaymentMethod != uuid.Nil {
		paymentMethod, err = p.paymentMethodPersistance.GetPaymentMethodByID(ctx, param.PaymentMethod)
		if err != nil {
			return nil, err
		}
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

	payment, err := p.paymentPersistance.GetPaymentIntentDetail(ctx, pID, uuid.Nil)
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

	if _, err := p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:     payment.ID,
		Status: constant.StatusProcessing,
	}); err != nil {
		return nil, err
	}

	discountvalue := decimal.NewFromInt(0)
	if param.DiscountCode != "" {
		discountvalue, err = p.calculateDiscountWeb(ctx, param.DiscountCode,
			paymentMethod.ID, *payment)
		if err != nil {
			return nil, err
		}
	}

	return py(ctx, *payment, param, discountvalue, *paymentMethod)
}

func (p *paymentintent) ValidateCustomer(ctx context.Context,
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

	payment, err := p.paymentPersistance.GetPaymentIntentDetail(ctx, pID, uuid.Nil)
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

	paymentMethod, err := p.paymentMethodPersistance.GetPaymentMethodByID(ctx, param.PaymentMethodID)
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

func (p *paymentintent) GetPaymentList(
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
			Name:   "currency_id",
			Type:   pagewave.String,
			DBName: "p.currency_id",
		},
		{
			Name:   "branch_id",
			Type:   pagewave.String,
			DBName: "p.branch_id",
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
			Name:   "merchant_id",
			Type:   pagewave.String,
			DBName: "p.merchant_id",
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

	return p.paymentPersistance.GetPaymentList(ctx, filter)
}
func (p *paymentintent) GetPaymentIntentDetailByID(ctx context.Context, paymentIntentID,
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
	pm, _, err := p.paymentMethodPersistance.GetAllPaymentMethods(ctx, pagewave.FilterParams{})
	if err != nil {
		return nil, err
	}
	pi, err := p.paymentPersistance.GetPaymentIntentDetail(ctx, pID, mID)
	if err != nil {
		return nil, err
	}
	return &dto.PaymentIntentDetail{
		PaymentIntent:         *pi,
		AllowedPaymentMethods: AllowedPayemntMethods(pm, *pi),
	}, err
}
func (p *paymentintent) calculateDiscountWeb(ctx context.Context,
	discountCode string, paymentMethodID uuid.UUID,
	pi dto.PaymentIntent) (decimal.Decimal, error) {
	// Validate Discount
	discount, ok, err := p.discount.GetActivePaymentDiscount(ctx, dto.FetchActiveDiscountParams{
		DiscountCode:    discountCode,
		MerchantID:      pi.MerchantID,
		PaymentMethodID: paymentMethodID,
	})
	if err != nil {
		return decimal.NewFromInt(0), err
	}
	if !ok {
		err := errors.ErrInvalidUserInput.New("The discount is not currently active")
		p.logger.Error(ctx, "The discount is not currently active",
			zap.Error(err), zap.String("discount_code", discountCode))
		return decimal.NewFromInt(0), err
	}
	exist, err := p.paymentPersistance.CheckWebDiscountUsage(ctx, dto.CheckWebDiscountUsageParams{
		ID:         pi.ID,
		DiscountID: discount.ID,
		CustomerID: pi.Customer.ID,
	})
	if err != nil {
		return decimal.NewFromInt(0), err
	}
	discountvalue := decimal.NewFromInt(0)
	if exist {
		discountvalue = discount.Amount
		if discount.DiscountType == constant.AmountTypePercentage {
			discountvalue = pi.Amount.Mul(
				discount.Amount.Div(decimal.NewFromInt(100)))
		}
		// Add discount Code to UserSubscriptions
		if _, err := p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:         pi.ID,
			DiscountID: discount.ID,
		}); err != nil {
			return decimal.NewFromInt(0), err
		}
	}
	return discountvalue, nil

}

func AllowedPayemntMethods(pm []dto.PaymentMethod,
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
