package paymentlink

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"time"

	cache "paymentgateway/platform/redis"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/dongri/phonenumber"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// EphemeralQRService handles business logic for temporary QR codes
type EphemeralQRService struct {
	logger               logit.Logger
	walletStorage        storage.Wallet
	merchantStorage      storage.Merchant
	paymentMethodStorage storage.PaymentMethod
	customerStorage      storage.Customer
	paymentIntentStorage storage.PaymentIntent
	configStorage        storage.Config
	currencyStorage      storage.Currency
	checkoutURL          string
	topayURL             string
	cache                *cache.CacheService[dto.EphemeralQRCacheData]
}

// NewEphemeralQRService creates a new ephemeral QR service instance
func NewEphemeralQRService(
	logger logit.Logger,
	walletStorage storage.Wallet,
	merchantStorage storage.Merchant,
	paymentMethodStorage storage.PaymentMethod,
	customerStorage storage.Customer,
	paymentIntentStorage storage.PaymentIntent,
	configStorage storage.Config,
	currencyStorage storage.Currency,
	checkoutURL,
	topayURL string,
	redis *redis.Client,
) module.EphemeralQR {
	return &EphemeralQRService{
		logger:               logger,
		walletStorage:        walletStorage,
		merchantStorage:      merchantStorage,
		paymentMethodStorage: paymentMethodStorage,
		customerStorage:      customerStorage,
		paymentIntentStorage: paymentIntentStorage,
		configStorage:        configStorage,
		currencyStorage:      currencyStorage,
		checkoutURL:          checkoutURL,
		cache:                cache.NewCacheService[dto.EphemeralQRCacheData](redis, 15*time.Minute),
		topayURL:             topayURL,
	}
}

// GenerateEphemeralQR creates a temporary QR code for immediate use
func (e *EphemeralQRService) GenerateEphemeralQR(
	ctx context.Context,
	mID string,
	req dto.CreateEphemeralQRRequest,
) (*dto.EphemeralQRCode, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		e.logger.Error(ctx, "invalid ephemeral QR request", zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid request data")
	}

	merchantID, err := uuid.Parse(mID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "merchant_id must be valid uuid")
		e.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", mID), zap.Error(err))

		return nil, err
	}

	// Get merchant information
	merchant, err := e.merchantStorage.GetMerchantByID(ctx, merchantID)
	if err != nil {
		return nil, err
	}

	// Determine target wallet
	var targetWallet *dto.Wallet
	if req.WalletID != uuid.Nil {
		targetWallet, err = e.walletStorage.GetWallet(ctx, req.WalletID, merchantID)
		if err != nil {
			return nil, err
		}
	} else {
		targetWallet, err = e.walletStorage.GetPrimaryWalletByMerchantID(ctx, merchantID)
		if err != nil {
			return nil, err
		}
	}

	// Get payment methods
	var paymentMethods []dto.PaymentMethod

	if len(req.PaymentChannels) > 0 {
		// Use specified payment channels
		for _, pmID := range req.PaymentChannels {
			pm, err := e.paymentMethodStorage.GetPaymentMethodByID(ctx, pmID)
			if err != nil {
				e.logger.Warn(ctx, "invalid payment method ID", zap.String("pm_id", pmID.String()))
				continue
			}

			paymentMethods = append(paymentMethods, *pm)
		}
	} else {
		// Use wallet's payment channels
		paymentMethods = targetWallet.PaymentChannels
	}

	qrID := uuid.NewString()
	now := time.Now()

	// Set expiry time
	expiryMinutes := req.ExpiresInMinutes
	if expiryMinutes == 0 {
		expiryMinutes = dto.GetDefaultExpiryMinutes()
	}

	expiresAt := now.Add(time.Duration(expiryMinutes) * time.Minute)

	ephemeralQR := &dto.EphemeralQRCode{
		ID:              qrID,
		Amount:          req.Amount,
		Description:     req.Description,
		IsUsed:          false,
		ExpiresAt:       expiresAt,
		PaymentChannels: paymentMethods,
	}

	// Generate checkout URL for QR code content
	checkoutURL := fmt.Sprintf("%s/%s", e.checkoutURL, qrID)

	ephemeralQR.ImageData, _, err = generateQRCodeImage(ctx, e.logger, checkoutURL, req.Size)
	if err != nil {
		return nil, err
	}

	// Create cache data with additional information
	cacheData := &dto.EphemeralQRCacheData{
		EphemeralQRCode: *ephemeralQR,
		MerchantInfo:    *merchant,
		WalletInfo:      *targetWallet,
	}

	key := fmt.Sprintf(constant.EphemeralQRKeyPrefix, qrID)
	if err := e.cache.SetTTL(ctx, key, cacheData, time.Until(expiresAt)); err != nil {
		e.logger.Error(ctx, "failed to store ephemeral QR code in cache",
			zap.String("qr_id", qrID),
			zap.Error(err))

		return nil, errors.ErrInternalServerError.Wrap(err, "failed to store QR code in cache")
	}

	return ephemeralQR, nil
}

// ScanEphemeralQR handles scanning of temporary QR codes
func (e *EphemeralQRService) ScanEphemeralQR(ctx context.Context, qrID string) (*dto.EphemeralQRScanResponse, error) {
	key := fmt.Sprintf(constant.EphemeralQRKeyPrefix, qrID)

	qrCode, err := e.cache.Get(ctx, key)
	if err != nil {
		e.logger.Error(ctx, "failed to get ephemeral QR code from cache",
			zap.String("qr_id", qrID),
			zap.Error(err))

		return nil, errors.ErrInternalServerError.Wrap(err, "failed to retrieve QR code from cache")
	}

	if qrCode == nil {
		e.logger.Error(ctx, "ephemeral QR code not found or expired")
		return nil, errors.ErrNoRecordFound.New("ephemeral QR code not found or expired")
	}

	// Check if already used
	if qrCode.IsUsed {
		e.cache.Delete(ctx, key) //nolint
		return nil, errors.ErrBadRequest.New("QR code has already been used")
	}

	// Check if expired
	if time.Now().After(qrCode.ExpiresAt) {
		e.cache.Delete(ctx, key) //nolint
		return nil, errors.ErrBadRequest.New("QR code has expired")
	}

	return &dto.EphemeralQRScanResponse{
		QRCode:         qrCode.EphemeralQRCode,
		Merchant:       qrCode.MerchantInfo,
		IsFixedAmount:  qrCode.IsFixedAmount(),
		RequiredAmount: qrCode.Amount,
	}, nil
}

// ProcessEphemeralQRPayment processes payment for temporary QR code
func (e *EphemeralQRService) ProcessEphemeralQRPayment(
	ctx context.Context,
	req dto.EphemeralQRPaymentRequest,
) (*dto.PaymentIntent, error) {
	key := fmt.Sprintf(constant.EphemeralQRKeyPrefix, req.QRCodeID)

	qrCode, err := e.cache.Get(ctx, key)
	if err != nil {
		e.logger.Error(ctx, "failed to get ephemeral QR code from cache",
			zap.String("qr_id", req.QRCodeID),
			zap.Error(err))

		return nil, errors.ErrInternalServerError.Wrap(err, "failed to retrieve QR code from cache")
	}

	if qrCode == nil {
		e.logger.Error(ctx, "ephemeral QR code not found or expired")
		return nil, errors.ErrNoRecordFound.New("ephemeral QR code not found or expired")
	}

	// Check if already used
	if qrCode.IsUsed {
		e.cache.Delete(ctx, key) //nolint
		return nil, errors.ErrBadRequest.New("QR code has already been used")
	}
	// Check if expired
	if time.Now().After(qrCode.ExpiresAt) {
		e.cache.Delete(ctx, key) //nolint
		return nil, errors.ErrBadRequest.New("QR code has expired")
	}

	// Validate payment request
	if err := req.Validate(&qrCode.EphemeralQRCode); err != nil {
		e.logger.Error(ctx, "invalid payment request", zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid payment data")
	}

	qrCode.IsUsed = true
	cacheData := &dto.EphemeralQRCacheData{
		EphemeralQRCode: qrCode.EphemeralQRCode,
		MerchantInfo:    qrCode.MerchantInfo,
		WalletInfo:      qrCode.WalletInfo,
	}

	// Update the cache with the used flag
	if err := e.cache.Set(ctx, key, cacheData); err != nil {
		e.logger.Error(ctx, "failed to update ephemeral QR code in cache",
			zap.String("qr_id", req.QRCodeID),
			zap.Error(err))

		return nil, errors.ErrInternalServerError.Wrap(err, "failed to process payment")
	}

	// Determine payment amount
	paymentAmount := req.Amount
	if qrCode.IsFixedAmount() {
		paymentAmount = qrCode.Amount
	}

	phone := phonenumber.Parse(req.PhoneNumber, "ET")
	if phone == "" {
		err := errors.ErrInvalidUserInput.New("invalid phone number")

		e.logger.Error(ctx, "invalid phone number")

		return nil, err
	}

	// Create or get customer
	customer, err := e.customerStorage.CreateCustomer(ctx, dto.Customer{
		PhoneNumber: phone,
		MerchantID:  qrCode.MerchantInfo.ID,
		FullName:    req.FullName,
		Email:       req.Email,
	})
	if err != nil {
		return nil, err
	}

	// Get configuration
	config, err := e.configStorage.GetConfig(ctx)
	if err != nil {
		return nil, err
	}

	// Get currency (assuming ETB for now)
	currency, err := e.currencyStorage.GetCurrenciesByCode(ctx, constant.ETB)
	if err != nil {
		return nil, err
	}

	// Prepare payment channel IDs
	paymentChannelIDs := []uuid.UUID{}
	for _, pm := range qrCode.PaymentChannels {
		paymentChannelIDs = append(paymentChannelIDs, pm.ID)
	}

	// Prepare description
	description := qrCode.Description
	if description == "" {
		if req.Description != "" {
			description = req.Description
		} else {
			description = fmt.Sprintf("Payment of %s ETB to %s", paymentAmount.String(), qrCode.MerchantInfo.Name)
		}
	}

	if req.ReturnURL == "" {
		req.ReturnURL = qrCode.MerchantInfo.ReturnURL
	}

	paymentIntent, err := e.paymentIntentStorage.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		PaymentType:       constant.PaymentTypeOneTime,
		Status:            constant.StatusPending,
		Amount:            paymentAmount,
		CallBackURL:       qrCode.MerchantInfo.CallbackURL,
		ReturnURL:         req.ReturnURL,
		MerchantID:        qrCode.MerchantInfo.ID,
		Description:       description,
		CurrencyID:        currency.ID,
		CustomerID:        customer.ID,
		ConfigVersion:     config.Version,
		WalletID:          qrCode.WalletInfo.ID,
		PaymentMethodList: paymentChannelIDs,
		SplitBill:         constant.StatusBoolNO,
		BillRefNO:         utils.GenerateCustomRandomString(utils.SmallLetters+utils.CapitalLetters+utils.Digits, 8),
	})
	if err != nil {
		cacheData.IsUsed = false
		e.cache.Set(ctx, key, cacheData) //nolint:errcheck

		return nil, err
	}

	// Set additional payment intent properties
	paymentIntent.Customer = customer
	paymentIntent.Merchant = qrCode.MerchantInfo
	paymentIntent.Currency = *currency
	paymentIntent.Wallet = qrCode.WalletInfo
	paymentIntent.TopayURL = fmt.Sprintf(e.topayURL, paymentIntent.ID.String())

	return paymentIntent, nil
}
