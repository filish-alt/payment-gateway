package paymentlink

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type paymentlink struct {
	log                      logit.Logger
	paymentLinkStorage       storage.PaymentLink
	productStorage           storage.Product
	paymentURL               string
	paymentMethodPersistence storage.PaymentMethod
	currencyPersistence      storage.Currency
	merchantPersistence      storage.Merchant
	customerPersistence      storage.Customer
	wallet                   storage.Wallet
	config                   storage.Config
	paymentIntentPersistence storage.PaymentIntent
	topayURL                 string
}

func InitPaymentLink(log logit.Logger, paymentLinkStorage storage.PaymentLink,
	productStorage storage.Product,
	paymentURL string,
	paymentMethodPersistence storage.PaymentMethod,
	currencyPersistence storage.Currency,
	merchantPersistence storage.Merchant,
	customerPersistence storage.Customer,
	walletPersistence storage.Wallet,
	configPersistence storage.Config,
	paymentIntentPersistence storage.PaymentIntent,
	topayURL string) module.PaymentLink {
	return &paymentlink{
		log:                      log,
		paymentLinkStorage:       paymentLinkStorage,
		paymentURL:               paymentURL,
		productStorage:           productStorage,
		paymentMethodPersistence: paymentMethodPersistence,
		currencyPersistence:      currencyPersistence,
		customerPersistence:      customerPersistence,
		wallet:                   walletPersistence,
		config:                   configPersistence,
		paymentIntentPersistence: paymentIntentPersistence,
		merchantPersistence:      merchantPersistence,
		topayURL:                 topayURL,
	}
}

func (p *paymentlink) CreatePaymentLink(ctx context.Context, id string,
	input dto.CreatePaymentLinkInput) (*dto.PaymentLink, error) {
	mID, err := uuid.Parse(id)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")
		p.log.Error(ctx, "invalid merchant id", zap.String("merchant-id", id))
		return nil, err
	}
	pm, _, err := p.paymentMethodPersistence.GetAllPaymentMethods(ctx, pagewave.FilterParams{})
	if err != nil {
		return nil, err
	}

	if err := input.Validate(pm); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.log.Error(ctx, "invalid input", zap.Error(err))

		return nil, err
	}
	merchant, err := p.merchantPersistence.GetMerchantByID(ctx, mID)
	if err != nil {
		return nil, err
	}

	_, err = p.currencyPersistence.GetCurrenciesByID(ctx, input.CurrencyID)
	if err != nil {
		return nil, err
	}

	shortCode, err := p.generateUniqueShortCode(ctx)
	if err != nil {
		return nil, err
	}

	if input.CallBackURL == "" {
		input.CallBackURL = merchant.CallbackURL
	}

	if input.ReturnURL == "" {
		input.ReturnURL = merchant.ReturnURL
	}

	if input.Description == "" {
		input.Description = "Payment for goods."
	}
	for _, item := range input.Items {
		if err := item.Validate(); err != nil {
			err := errors.ErrInvalidUserInput.Wrap(err, "invalid product item")
			p.log.Error(ctx,
				"Invalid Input", zap.Error(err))

			return nil, err
		}
	}
	var totalAmount decimal.Decimal
	var paymentType constant.PaymentType

	if input.IsProductBased == constant.StatusBoolYes {

		for i, item := range input.Items {
			product, err := p.productStorage.GetProductByID(ctx, item.ProductID, mID)
			if err != nil {
				return nil, err
			}

			if i == 0 {
				paymentType = product.PaymentType
			} else {
				if product.PaymentType != paymentType {
					err := errors.ErrInvalidUserInput.New("all selected products must have the same payment type")
					p.log.Error(ctx, "products have different type",
						zap.Any("product-id", product.ID), zap.Error(err))

					return nil, err
				}
			}
			var lineTotal decimal.Decimal
			if product.PaymentType == constant.PaymentTypeRecurring {
				if len(product.Prices) == 0 {
					return nil, fmt.Errorf("no price found for recurring product %s", product.ID)
				}
				//	price := product.Prices[0]
				lineTotal = product.Prices[0].Amount

			} else {
				lineTotal = product.Amount
			}
			totalAmount = totalAmount.Add(lineTotal)
			
		}
		input.TotalAmount = totalAmount
	} else {
		input.TotalAmount = input.Amount
	}

	input.LinkURL = fmt.Sprintf("%s/%s", p.paymentURL, shortCode)

	paymentLink, err := p.paymentLinkStorage.CreatePaymentLink(ctx, mID, input)
	if err != nil {
		return nil, err
	}

	return paymentLink, nil
}

func (p *paymentlink) generateUniqueShortCode(ctx context.Context) (string, error) {
	for i := 0; i < 5; i++ {
		shortCode := utils.GenerateCustomRandomString(utils.SmallLetters+utils.Digits, 8)

		exists, err := p.paymentLinkStorage.CheckShortCodeExists(ctx, shortCode)
		if err != nil {
			return "", err
		}

		if !exists {
			return shortCode, nil
		}
	}

	return "", errors.ErrInternalServerError.New("unable to generate unique short code")
}

func (p *paymentlink) ValidatePaymentLink(ctx context.Context,
	link *dto.PaymentLink) error {
	now := time.Now().UTC()

	if !link.ExpiresAt.IsZero() && now.After(*link.ExpiresAt) {
		err := errors.ErrForbidden.New("payment link is expired")
		p.log.Error(ctx, "payment link is expired",
			zap.Any("link-id", link.ID), zap.Error(err))

		return err

	}

	return nil
}

func (p *paymentlink) InitiatePaymentFromLink(
	ctx context.Context,
	shortCode string,
	param dto.PaymentLinkCheckout) (*dto.PaymentIntent, error) {

	paymentLink, err := p.paymentLinkStorage.GetPaymentLinkByShortCode(ctx, shortCode)
	if err != nil {
		return nil, err
	}

	if paymentLink.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("payment link is not active")

		p.log.Error(ctx, "payment link is not active")

		return nil, err
	}

	if paymentLink.ExpiresAt != nil && paymentLink.ExpiresAt.Before(time.Now()) {
		err := errors.ErrBadRequest.New("payment link has expired")

		p.log.Error(ctx, "payment link has expired")

		return nil, err
	}

	hasPreBoundPhone := paymentLink.CustomerPhone != ""

	if err := param.Validate(hasPreBoundPhone); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid checkout data")
		p.log.Error(ctx, "invalid checkout data", zap.Error(err))

		return nil, err
	}

	customerPhone := paymentLink.CustomerPhone
	customerName := paymentLink.CustomerName
	customerEmail := paymentLink.CustomerEmail

	if customerPhone == "" {
		customerPhone = param.CustomerPhone
	}

	if customerName == "" {
		customerName = param.CustomerName
	}

	if customerEmail == "" {
		customerEmail = param.CustomerEmail
	}

	customerData := dto.Customer{
		FullName:    customerName,
		PhoneNumber: customerPhone,
		Email:       customerEmail,
		MerchantID:  paymentLink.MerchantID,
	}

	customer, err := p.customerPersistence.CreateCustomer(ctx, customerData)
	if err != nil {
		return nil, err
	}

	merchant, err := p.merchantPersistence.GetMerchantByID(ctx, paymentLink.MerchantID)
	if err != nil {
		return nil, err
	}

	currency, err := p.currencyPersistence.GetCurrenciesByID(ctx, paymentLink.CurrencyID)
	if err != nil {
		return nil, err
	}

	config, err := p.config.GetConfig(ctx)
	if err != nil {
		return nil, err
	}

	wallet, err := p.getTargetWallet(ctx, paymentLink.MerchantID, paymentLink.Wallet.ID)
	if err != nil {
		return nil, err
	}
	if wallet.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("the selected wallet is not active")
		p.log.Error(ctx,
			"the selected wallet is not active", zap.String("wallet status",
				string(wallet.Status)), zap.Error(err))

		return nil, err
	}

	if wallet.Type == constant.WalletTypeGig {
		pc := []uuid.UUID{}

		for _, p := range wallet.PaymentChannels {
			pc = append(pc, p.ID)
		}

		paymentLink.PaymentMethodList = pc
	}

	paymentIntent, err := p.paymentIntentPersistence.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ThirdPartyPaymentID: "",
		PaymentType:         constant.PaymentTypeOneTime,
		Status:              constant.StatusPending,
		Amount:              paymentLink.Amount,
		CallBackURL:         paymentLink.Merchant.CallbackURL,
		ReturnURL:           paymentLink.Merchant.ReturnURL,
		MerchantID:          paymentLink.MerchantID,
		Description:         paymentLink.Description,
		BillRefNO:           utils.GenerateCustomRandomString(utils.SmallLetters+utils.Digits, 8),
		SplitBill:           constant.StatusBoolNO,
		CurrencyID:          paymentLink.CurrencyID,
		CustomerID:          customer.ID,
		PaymentMethodList:   paymentLink.PaymentMethodList,
		ConfigVersion:       config.Version,
		WalletID:            wallet.ID,
		PaymentLinkID:       paymentLink.ID,
		Channel:             constant.LinkPayment,
	})
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "unable to create payment intent")
		p.log.Error(ctx, "failed to create payment intent from payment link", zap.Error(err))

		return nil, err
	}

	paymentIntent.Customer = customer
	paymentIntent.Merchant = *merchant
	paymentIntent.Currency = *currency
	paymentIntent.Wallet = *wallet
	paymentIntent.TopayURL = fmt.Sprintf(p.topayURL, paymentIntent.ID.String())

	return paymentIntent, nil
}

func (p *paymentlink) getTargetWallet(ctx context.Context, merchantID, walletID uuid.UUID) (*dto.Wallet, error) {
	if walletID != uuid.Nil {
		return p.wallet.GetWallet(ctx, walletID, merchantID)
	}

	return p.wallet.GetPrimaryWalletByMerchantID(ctx, merchantID)
}

func (p *paymentlink) GetPaymentLinkByID(
	ctx context.Context,
	linkID,
	merchantID string) (*dto.PaymentLink, error) {
	// Validate merchant ID
	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")

		p.log.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, err
	}

	parsedID, err := uuid.Parse(linkID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "payment-link-id must be valid uuid")
		p.log.Error(ctx, "invalid payment-link id",
			zap.String("payment-link-id", linkID), zap.Error(err))

		return nil, err
	}

	return p.paymentLinkStorage.GetPaymentLinkByID(ctx, parsedID, mID)
}

func (p *paymentlink) GetPaymentLinkByShortCode(
	ctx context.Context,
	shortCode string) (*dto.PaymentLinkDetail, error) {

	paymentLink, err := p.paymentLinkStorage.GetPaymentLinkByShortCode(ctx, shortCode)
	if err != nil {
		return nil, err
	}

	isExpired := false
	canAccess := true
	accessMessage := ""

	err = p.ValidatePaymentLink(ctx, paymentLink)
	if err == nil {
		isExpired = true
		canAccess = false
		accessMessage = "This payment link has expired"
	}

	if paymentLink.Status != constant.StatusActive {
		canAccess = false
		accessMessage = "This payment link is not active"
	}

	pm, _, err := p.paymentMethodPersistence.GetAllPaymentMethods(ctx, pagewave.FilterParams{})
	if err != nil {
		return nil, err
	}

	allowedMethods := pm
	if len(paymentLink.PaymentMethodList) > 0 {
		allowedMethods = make([]dto.PaymentMethod, 0)

		for _, pm := range pm {
			for _, allowedID := range paymentLink.PaymentMethodList {
				if pm.ID == allowedID {
					allowedMethods = append(allowedMethods, pm)
					break
				}
			}
		}
	}

	return &dto.PaymentLinkDetail{
		PaymentLink:           *paymentLink,
		AllowedPaymentMethods: allowedMethods,
		IsExpired:             isExpired,
		CanAccess:             canAccess,
		AccessMessage:         accessMessage,
	}, nil
}

func (p *paymentlink) GetPaymentLinksByMerchant(
	ctx context.Context,
	param pagewave.PgnFltQueryParams,
	merchantID string) ([]dto.PaymentLink, *response.MetaData, error) {

	_, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")

		p.log.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, nil, err
	}

	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:   "title",
			Type:   pagewave.String,
			DBName: "pl.title",
		},
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.StatusActive),
				string(constant.StatusInactive),
			},
			DBName: "pl.status",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "pl.created_at",
		},
		{
			Name:   "expires_at",
			Type:   pagewave.Date,
			DBName: "pl.expires_at",
		},
		{
			Name:   "merchant_id",
			Type:   pagewave.String,
			DBName: "pl.merchant_id",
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
		p.log.Error(ctx, "invalid field provided for filter param", zap.Error(err))

		return nil, nil, err
	}

	offset := (filter.Page - 1) * filter.PerPage
	if offset < 0 {
		offset = 0
	}

	parsedMerchantID, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "merchant_id must be valid uuid")
		p.log.Error(ctx, "invalid merchant id",
			zap.String("merchant-id", merchantID), zap.Error(err))

		return nil, nil, err
	}

	paymentLinks, count, err := p.paymentLinkStorage.GetPaymentLinksByMerchant(
		ctx,
		parsedMerchantID,
		filter.PerPage,
		offset)
	if err != nil {
		return nil, nil, err
	}

	metadata := &response.MetaData{
		FilterParams: filter,
		Total:        int(count),
	}

	return paymentLinks, metadata, nil
}

func (p *paymentlink) UpdatePaymentLink(
	ctx context.Context,
	linkID,
	merchantID string,
	param dto.UpdatePaymentLink) (*dto.PaymentLink, error) {

	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")

		p.log.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, err
	}

	parsedID, err := uuid.Parse(linkID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "payment-link-id must be valid uuid")
		p.log.Error(ctx, "invalid payment-link id",
			zap.String("payment-link-id", linkID), zap.Error(err))

		return nil, err
	}

	return p.paymentLinkStorage.UpdatePaymentLink(ctx, parsedID, mID, param)
}
