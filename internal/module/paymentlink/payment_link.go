package paymentlink

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image/png"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	cache "paymentgateway/platform/redis"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/dongri/phonenumber"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
	"github.com/skip2/go-qrcode"
	"go.uber.org/zap"
)

// generateQRCodeImage creates a QR code image from content and returns base64 encoded data
// This is shared between payment links and ephemeral QR functionality
func generateQRCodeImage(
	ctx context.Context,
	logger logit.Logger,
	content string,
	size int,
) (string, int, error) {
	if size <= 0 {
		size = 256 // Default size
	}

	// Validate size limits
	if size < 64 {
		size = 64 // Minimum size
	}

	if size > 1024 {
		size = 1024 // Maximum size
	}

	// Generate QR code
	qr, err := qrcode.New(content, qrcode.Medium)
	if err != nil {
		logger.Error(ctx, "Failed to generate QR code",
			zap.String("content", content),
			zap.Int("size", size),
			zap.Error(err))

		return "", 0, errors.ErrInternalServerError.Wrap(err, "failed to generate QR code")
	}

	// Convert to PNG image
	qrImg := qr.Image(size)

	// Encode to base64
	var buf bytes.Buffer
	if err := png.Encode(&buf, qrImg); err != nil {
		logger.Error(ctx, "Failed to encode QR PNG",
			zap.String("content", content),
			zap.Int("size", size),
			zap.Error(err))

		return "", 0, errors.ErrInternalServerError.Wrap(err, "failed to encode PNG")
	}

	base64Image := base64.StdEncoding.EncodeToString(buf.Bytes())

	return fmt.Sprintf("data:image/png;base64,%s", base64Image), size, nil
}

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
	qrCodeCache              *cache.CacheService[dto.PaymentLinkQRCode]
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
	topayURL string,
	redis *redis.Client,
) module.PaymentLink {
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
		// QR code cache will use dynamic expiration based on payment link expiry
		qrCodeCache: cache.NewCacheService[dto.PaymentLinkQRCode](
			redis,
			15*time.Minute, // Default fallback
		),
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

	isProductBased := constant.StatusBoolNO

	if len(input.Items) > 0 {
		if err := p.validateProductItems(ctx, input.Items, mID); err != nil {
			return nil, err
		}

		isProductBased = constant.StatusBoolYes
		input.TotalAmount = decimal.Zero
	}

	wallet, err := p.getTargetWallet(ctx, mID, input.WalletID)
	if err != nil {
		return nil, err
	}

	paymentLink, err := p.paymentLinkStorage.CreatePaymentLink(ctx, mID, dto.CreatePaymentLink{
		MerchantID:        mID,
		Code:              shortCode,
		LinkURL:           fmt.Sprintf("%s/%s", p.paymentURL, shortCode),
		Title:             input.Title,
		Description:       input.Description,
		IsProductBased:    isProductBased,
		CurrencyID:        input.CurrencyID,
		CustomerPhone:     input.CustomerPhone,
		CustomerName:      input.CustomerName,
		CustomerEmail:     input.CustomerEmail,
		PaymentMethodList: input.PaymentMethodList,
		CallBackURL:       input.CallBackURL,
		ReturnURL:         input.ReturnURL,
		WalletID:          wallet.ID,
		ExpiresAt:         input.ExpiresAt,
		Items:             input.Items,
		MaxUsage:          input.MaxUsage,
		TotalAmount:       input.TotalAmount,
	})
	if err != nil {
		return nil, err
	}

	imageData, size, err := generateQRCodeImage(ctx, p.log, paymentLink.LinkURL, 0)
	if err != nil {
		return nil, err
	}

	paymentLink.QRCode = &dto.PaymentLinkQRCode{
		ImageData: imageData,
		Size:      size,
	}

	return paymentLink, nil
}

// validateProductItems validates that all products exist and have consistent types
// This replaces calculateTotalAmount for payment link creation since we defer amount calculation
func (p *paymentlink) validateProductItems(ctx context.Context,
	items []dto.PaymentLinkItemInput, mID uuid.UUID) error {
	if len(items) == 0 {
		return nil
	}

	var (
		productType    constant.ProductType
		hasProductType bool
	)

	for _, item := range items {
		product, err := p.productStorage.GetProductByID(ctx, item.ProductID, mID)
		if err != nil {
			return err
		}

		// Ensure product is active
		if product.Status != constant.StatusActive {
			err := errors.ErrInvalidUserInput.New(fmt.Sprintf("product '%s' is not active", product.Name))
			p.log.Error(ctx, "inactive product in payment link",
				zap.String("product-id", product.ID.String()),
				zap.String("product-name", product.Name),
				zap.String("status", string(product.Status)))

			return err
		}

		// Validate product type consistency (no mixed types)
		if !hasProductType {
			productType = constant.ProductType(product.ProductType)
			hasProductType = true
		} else if product.ProductType != productType {
			err := errors.ErrInvalidUserInput.New("all selected products must have the same payment type (ONETIME or RECURRING)")

			p.log.Error(ctx, "mixed product types in payment link",
				zap.String("product-id", product.ID.String()),
				zap.String("expected-type", string(productType)),
				zap.String("actual-type", string(product.ProductType)))

			return err
		}

		// For recurring products, ensure they have pricing options
		if constant.ProductType(product.ProductType) == constant.ProductTypeRecurring {
			if len(product.Prices) == 0 {
				err := errors.ErrInvalidUserInput.New(fmt.Sprintf("recurring product '%s' has no pricing options", product.Name))
				p.log.Error(ctx, "recurring product without prices",
					zap.String("product-id", product.ID.String()),
					zap.String("product-name", product.Name))

				return err
			}
		} else {
			// For one-time products, ensure they have a base price
			if product.Amount.LessThanOrEqual(decimal.Zero) {
				err := errors.ErrInvalidUserInput.New(
					fmt.Sprintf("one-time product '%s' must have a price greater than zero", product.Name))
				p.log.Error(ctx, "one-time product without valid price",
					zap.String("product-id", product.ID.String()),
					zap.String("product-name", product.Name),
					zap.String("amount", product.Amount.String()))

				return err
			}
		}
	}

	return nil
}

func (p *paymentlink) generateUniqueShortCode(ctx context.Context) (string, error) {
	// Generate multiple attempts with increasingly complex codes to reduce collisions
	maxAttempts := 10
	codeLength := 8

	for i := 0; i < maxAttempts; i++ {
		// Increase code length after initial attempts to reduce collision probability
		if i > 5 {
			codeLength = 10
		}

		shortCode := utils.GenerateCustomRandomString(utils.SmallLetters+utils.Digits, codeLength)

		// Use a more robust check by attempting the insert directly and handling constraint violations
		// This leverages the database unique constraint to prevent race conditions
		exists, err := p.paymentLinkStorage.CheckShortCodeExists(ctx, shortCode)
		if err != nil {
			p.log.Error(ctx, "error checking short code existence",
				zap.String("short_code", shortCode), zap.Error(err))

			continue // Try next code on error
		}

		if !exists {
			return shortCode, nil
		}

		// Log collision for monitoring
		p.log.Warn(ctx, "short code collision detected",
			zap.String("short_code", shortCode), zap.Int("attempt", i+1))
	}

	return "", errors.ErrInternalServerError.New("unable to generate unique short code after maximum attempts")
}

func (p *paymentlink) ValidatePaymentLink(ctx context.Context,
	link *dto.PaymentLink) error {
	now := time.Now().UTC()

	if !link.ExpiresAt.IsZero() && now.After(*link.ExpiresAt) {
		err := errors.ErrBadRequest.New("payment link is expired")
		p.log.Error(ctx, "payment link is expired",
			zap.Any("link-id", link.ID), zap.Error(err))

		return err
	}

	if link.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("payment-link is not active")
		p.log.Error(ctx, "inactive payment link",
			zap.String("payment-link-id", link.ID.String()), zap.Error(err))

		return err
	}

	// Check usage validation if max usage is set
	if link.MaxUsage > 0 {
		successfulCount, err := p.paymentLinkStorage.CountSuccessfulPaymentsByPaymentLink(ctx, link.ID)
		if err != nil {
			p.log.Error(ctx, "failed to count successful payments for payment link",
				zap.String("payment-link-id", link.ID.String()), zap.Error(err))

			return errors.ErrInternalServerError.Wrap(err, "unable to validate payment link usage")
		}

		if successfulCount >= link.MaxUsage {
			err := errors.ErrBadRequest.New("payment link has reached maximum usage limit")
			p.log.Error(ctx, "payment link usage limit exceeded",
				zap.String("payment-link-id", link.ID.String()),
				zap.Int64("current-usage", successfulCount),
				zap.Int64("max-usage", link.MaxUsage),
				zap.Error(err))

			return err
		}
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

	err = p.ValidatePaymentLink(ctx, paymentLink)
	if err != nil {
		return nil, err
	}

	hasPreBoundPhone := paymentLink.CustomerPhone != ""

	if err := param.Validate(hasPreBoundPhone, paymentLink); err != nil {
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

	phone := phonenumber.Parse(customerPhone, "ET")
	if phone == "" {
		err := errors.ErrInvalidUserInput.New("invalid phone number")

		p.log.Error(ctx, "invalid phone number")

		return nil, err
	}

	customerData := dto.Customer{
		FullName:    customerName,
		PhoneNumber: phone,
		Email:       customerEmail,
		MerchantID:  paymentLink.MerchantID,
	}

	customer, err := p.customerPersistence.CreateCustomer(ctx, customerData)
	if err != nil {
		return nil, err
	}

	config, err := p.config.GetConfig(ctx)
	if err != nil {
		return nil, err
	}

	wallet := paymentLink.Wallet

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

	// Calculate final payment amount based on payment link type
	var amount decimal.Decimal

	if paymentLink.IsProductBased == constant.StatusBoolYes {
		// For product-based links, calculate amount from customer selections
		calculatedAmount, err := p.calculateProductBasedAmount(ctx, paymentLink, param.SelectedItems)
		if err != nil {
			p.log.Error(ctx, "failed to calculate product-based amount",
				zap.String("payment-link-id", paymentLink.ID.String()),
				zap.Error(err))

			return nil, err
		}

		amount = calculatedAmount
	} else if paymentLink.IsProductBased != constant.StatusBoolYes &&
		paymentLink.TotalAmount.GreaterThan(decimal.Zero) {
		// For fixed-amount links, use the predefined amount
		amount = paymentLink.TotalAmount
	} else {
		// For flexible-amount links, use customer-provided amount
		amount = param.Amount
	}

	if param.ReturnURL == "" {
		param.ReturnURL = paymentLink.Merchant.ReturnURL
	}

	paymentIntent, err := p.paymentIntentPersistence.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		PaymentType:       constant.PaymentTypeOneTime,
		Status:            constant.StatusPending,
		Amount:            amount,
		CallBackURL:       paymentLink.Merchant.CallbackURL,
		ReturnURL:         param.ReturnURL,
		MerchantID:        paymentLink.MerchantID,
		Description:       paymentLink.Description,
		BillRefNO:         utils.GenerateCustomRandomString(utils.SmallLetters+utils.CapitalLetters+utils.Digits, 8),
		CurrencyID:        paymentLink.CurrencyID,
		CustomerID:        customer.ID,
		PaymentMethodList: paymentLink.PaymentMethodList,
		ConfigVersion:     config.Version,
		WalletID:          wallet.ID,
		PaymentLinkID:     paymentLink.ID,
		Channel:           constant.LinkPayment,
		SplitBill:         constant.StatusBoolNO,
	})
	if err != nil {
		return nil, err
	}

	paymentIntent.Customer = customer
	paymentIntent.Merchant = paymentLink.Merchant
	paymentIntent.Currency = paymentLink.Currency
	paymentIntent.Wallet = wallet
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

	paymentLink, err := p.paymentLinkStorage.GetPaymentLinkByID(ctx, parsedID, mID)
	if err != nil {
		return nil, err
	}

	imageData, size, err := generateQRCodeImage(ctx, p.log, paymentLink.LinkURL, 0)
	if err != nil {
		return nil, err
	}

	paymentLink.QRCode = &dto.PaymentLinkQRCode{
		ImageData: imageData,
		Size:      size,
	}

	return paymentLink, nil
}

func (p *paymentlink) GetPaymentLinkByShortCode(
	ctx context.Context,
	shortCode string) (*dto.PaymentLinkDetail, error) {
	paymentLink, err := p.paymentLinkStorage.GetPaymentLinkByShortCode(ctx, shortCode)
	if err != nil {
		return nil, err
	}

	err = p.ValidatePaymentLink(ctx, paymentLink)
	if err != nil {
		return nil, err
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

	imageData, size, err := generateQRCodeImage(ctx, p.log, paymentLink.LinkURL, 0)
	if err != nil {
		return nil, err
	}

	paymentLink.QRCode = &dto.PaymentLinkQRCode{
		ImageData: imageData,
		Size:      size,
	}

	return &dto.PaymentLinkDetail{
		PaymentLink:           *paymentLink,
		AllowedPaymentMethods: allowedMethods,
	}, nil
}

func (p *paymentlink) GetPaymentLinksByMerchant(
	ctx context.Context,
	merchantID string,
	param pagewave.PgnFltQueryParams) ([]dto.PaymentLink, *response.MetaData, error) {
	_, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")

		p.log.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, nil, err
	}

	parsedMerchantID, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "merchant_id must be valid uuid")
		p.log.Error(ctx, "invalid merchant id",
			zap.String("merchant-id", merchantID), zap.Error(err))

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
			Name:          "merchant_id",
			Type:          pagewave.String,
			DBName:        "pl.merchant_id",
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
		p.log.Error(ctx, "invalid field provided for filter param", zap.Error(err))

		return nil, nil, err
	}

	paymentLinks, metadata, err := p.paymentLinkStorage.GetPaymentLinksByMerchant(ctx,
		parsedMerchantID, filter)
	if err != nil {
		return nil, nil, err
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

	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.log.Error(ctx, "invalid input", zap.Error(err))

		return nil, err
	}

	return p.paymentLinkStorage.UpdatePaymentLink(ctx, parsedID, mID, param)
}

// calculateProductBasedAmount calculates the total amount for a product-based payment link
// based on customer selections (products, quantities, and price options)
func (p *paymentlink) calculateProductBasedAmount(
	ctx context.Context,
	paymentLink *dto.PaymentLink,
	selectedItems []dto.PaymentLinkSelectedItem,
) (decimal.Decimal, error) {
	if len(selectedItems) == 0 {
		return decimal.Zero, errors.ErrInvalidUserInput.New("no products selected")
	}

	totalAmount := decimal.Zero

	for _, selectedItem := range selectedItems {
		// Find the product in the payment link
		var paymentLinkProduct *dto.PaymentLinkProduct

		for _, product := range paymentLink.Products {
			if product.ProductID == selectedItem.ProductID {
				paymentLinkProduct = &product
				break
			}
		}

		if paymentLinkProduct == nil {
			err := errors.ErrInvalidUserInput.New(
				fmt.Sprintf("product %s is not available in this payment link",
					selectedItem.ProductID.String()))
			p.log.Error(ctx, "product not found in payment link",
				zap.String("product-id", selectedItem.ProductID.String()),
				zap.String("payment-link-id", paymentLink.ID.String()))

			return decimal.Zero, err
		}

		// Validate quantity constraints
		err := p.validateQuantityConstraints(ctx, paymentLinkProduct, selectedItem.Quantity)
		if err != nil {
			return decimal.Zero, err
		}

		// Calculate unit price based on product type
		var unitPrice decimal.Decimal

		if constant.ProductType(paymentLinkProduct.Type) == constant.ProductTypeRecurring {
			unitPrice, err = p.hanldeRecuringProduct(ctx, selectedItem, paymentLinkProduct)
			if err != nil {
				return decimal.Zero, err
			}
		} else {
			// For one-time products, use the base product amount
			unitPrice = paymentLinkProduct.Amount
		}

		// Calculate line total
		quantity := decimal.NewFromInt32(selectedItem.Quantity)
		lineTotal := unitPrice.Mul(quantity)
		totalAmount = totalAmount.Add(lineTotal)
	}

	return totalAmount, nil
}

func (p *paymentlink) hanldeRecuringProduct(
	ctx context.Context,
	selectedItem dto.PaymentLinkSelectedItem,
	paymentLinkProduct *dto.PaymentLinkProduct,
) (decimal.Decimal, error) {
	// For recurring products, customer must select a price option
	if selectedItem.SelectedPriceID == nil {
		err := errors.ErrInvalidUserInput.New(
			fmt.Sprintf("price selection is required for recurring product %s", paymentLinkProduct.Name))
		p.log.Error(ctx, "missing price selection for recurring product",
			zap.String("product-id", paymentLinkProduct.ProductID.String()),
			zap.String("product-name", paymentLinkProduct.Name))

		return decimal.Zero, err
	}

	// Find the selected price
	var selectedPrice *dto.PaymentLinkProductPrice

	for _, price := range paymentLinkProduct.Prices {
		if price.ID == *selectedItem.SelectedPriceID {
			selectedPrice = &price
			break
		}
	}

	if selectedPrice == nil {
		err := errors.ErrInvalidUserInput.New(
			fmt.Sprintf("selected price %s is not available for product %s",
				selectedItem.SelectedPriceID.String(), paymentLinkProduct.Name))
		p.log.Error(ctx, "selected price not found for recurring product",
			zap.String("price-id", selectedItem.SelectedPriceID.String()),
			zap.String("product-id", paymentLinkProduct.ProductID.String()))

		return decimal.Zero, err
	}

	// Validate price is active and not expired
	if selectedPrice.Status != constant.StatusActive {
		err := errors.ErrInvalidUserInput.New(
			fmt.Sprintf("selected price option is not active for product %s", paymentLinkProduct.Name))

		p.log.Error(ctx, "inactive price selected",
			zap.String("price-id", selectedPrice.ID.String()),
			zap.String("status", string(selectedPrice.Status)))

		return decimal.Zero, err
	}

	if !selectedPrice.Expiration.IsZero() && time.Now().After(selectedPrice.Expiration) {
		err := errors.ErrInvalidUserInput.New(
			fmt.Sprintf("selected price option has expired for product %s", paymentLinkProduct.Name))

		p.log.Error(ctx, "expired price selected",
			zap.String("price-id", selectedPrice.ID.String()),
			zap.Time("expiration", selectedPrice.Expiration))

		return decimal.Zero, err
	}

	return selectedPrice.Amount, nil
}

// validateQuantityConstraints validates customer quantity against payment link constraints
func (p *paymentlink) validateQuantityConstraints(
	ctx context.Context,
	paymentLinkProduct *dto.PaymentLinkProduct,
	selectedQuantity int32,
) error {
	// If customer can't adjust quantity, they must use the merchant-set quantity
	if !paymentLinkProduct.AllowCustomerQty {
		if selectedQuantity != paymentLinkProduct.MerchantQuantity {
			err := errors.ErrInvalidUserInput.New(
				fmt.Sprintf("quantity for product '%s' is fixed at %d",
					paymentLinkProduct.Name, paymentLinkProduct.MerchantQuantity))
			p.log.Error(ctx, "invalid quantity - not adjustable",
				zap.String("product-id", paymentLinkProduct.ProductID.String()),
				zap.Int32("selected-quantity", selectedQuantity),
				zap.Int32("required-quantity", paymentLinkProduct.MerchantQuantity))

			return err
		}

		return nil
	}

	// If customer can adjust, validate against min/max constraints
	if paymentLinkProduct.MinQuantity > 0 && int64(selectedQuantity) < paymentLinkProduct.MinQuantity {
		err := errors.ErrInvalidUserInput.New(
			fmt.Sprintf("quantity for product '%s' must be at least %d",
				paymentLinkProduct.Name, paymentLinkProduct.MinQuantity))
		p.log.Error(ctx, "quantity below minimum",
			zap.String("product-id", paymentLinkProduct.ProductID.String()),
			zap.Int32("selected-quantity", selectedQuantity),
			zap.Int64("min-quantity", paymentLinkProduct.MinQuantity))

		return err
	}

	if paymentLinkProduct.MaxQuantity > 0 && int64(selectedQuantity) > paymentLinkProduct.MaxQuantity {
		err := errors.ErrInvalidUserInput.New(
			fmt.Sprintf("quantity for product '%s' cannot exceed %d",
				paymentLinkProduct.Name, paymentLinkProduct.MaxQuantity))
		p.log.Error(ctx, "quantity exceeds maximum",
			zap.String("product-id", paymentLinkProduct.ProductID.String()),
			zap.Int32("selected-quantity", selectedQuantity),
			zap.Int64("max-quantity", paymentLinkProduct.MaxQuantity))

		return err
	}

	return nil
}

