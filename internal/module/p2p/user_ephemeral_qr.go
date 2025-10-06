package p2p

import (
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"image/png"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	cache "paymentgateway/platform/redis"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/dongri/phonenumber"
	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"github.com/skip2/go-qrcode"
	"go.uber.org/zap"
)

// userEphemeralQR handles business logic for user P2P ephemeral QR codes
type userEphemeralQR struct {
	logger               logit.Logger
	paymentMethodStorage storage.PaymentMethod
	paymentIntentStorage storage.PaymentIntent
	configStorage        storage.Config
	currencyStorage      storage.Currency
	checkoutURL          string
	topayURL             string
	cache                *cache.CacheService[dto.UserEphemeralQRCacheData]
}

// NewUserEphemeralQRService creates a new user ephemeral QR service instance
func NewUserEphemeralQRService(
	logger logit.Logger,
	paymentMethodStorage storage.PaymentMethod,
	paymentIntentStorage storage.PaymentIntent,
	configStorage storage.Config,
	currencyStorage storage.Currency,
	checkoutURL,
	topayURL string,
	redis *redis.Client,
) module.UserEphemeralQR {
	return &userEphemeralQR{
		logger:               logger,
		paymentMethodStorage: paymentMethodStorage,
		paymentIntentStorage: paymentIntentStorage,
		configStorage:        configStorage,
		currencyStorage:      currencyStorage,
		checkoutURL:          checkoutURL,
		topayURL:             topayURL,
		cache:                cache.NewCacheService[dto.UserEphemeralQRCacheData](redis, 15*time.Minute),
	}
}

// GenerateUserEphemeralQR creates a temporary P2P QR code for a user
func (s *userEphemeralQR) GenerateUserEphemeralQR(
	ctx context.Context,
	user *dto.UserDetail,
	req dto.UserEphemeralQRRequest,
) (*dto.UserEphemeralQRCode, error) {
	// Validate request
	if err := req.Validate(); err != nil {
		s.logger.Error(ctx, "invalid user ephemeral QR request", zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid request data")
	}

	// Use user details from context
	receiverInfo := dto.UserBasicInfo{
		UserID:      user.SsoID,
		PhoneNumber: user.Phone,
		FullName:    user.FirstName + " " + user.LastName,
	}

	qrID := uuid.NewString()
	now := time.Now()

	// Set expiry time
	expiryMinutes := req.ExpiresInMinutes
	if expiryMinutes == 0 {
		expiryMinutes = dto.GetDefaultExpiryMinutes()
	}

	expiresAt := now.Add(time.Duration(expiryMinutes) * time.Minute)

	userEphemeralQR := &dto.UserEphemeralQRCode{
		ID:          qrID,
		Amount:      req.Amount,
		Description: req.Description,
		IsUsed:      false,
		CreatedAt:   now,
		ExpiresAt:   expiresAt,
	}

	// Generate checkout URL for QR code content
	checkoutURL := fmt.Sprintf("%s/user-qr/%s", s.checkoutURL, qrID)

	imageData, _, err := generateQRCodeImage(ctx, s.logger, checkoutURL, req.Size)
	if err != nil {
		return nil, err
	}

	userEphemeralQR.ImageData = imageData

	// Create cache data with additional information
	cacheData := &dto.UserEphemeralQRCacheData{
		UserEphemeralQRCode: *userEphemeralQR,
		ReceiverInfo:        receiverInfo,
	}

	// Set cache with custom TTL
	cacheKey := fmt.Sprintf(constant.UserEphemeralQRKeyPrefix, qrID)

	if err := s.cache.SetTTL(ctx, cacheKey, cacheData, time.Until(expiresAt)); err != nil {
		s.logger.Error(ctx, "failed to store user ephemeral QR code in cache",
			zap.String("qr_id", qrID),
			zap.Error(err))

		return nil, errors.ErrInternalServerError.Wrap(err, "failed to store QR code in cache")
	}

	return userEphemeralQR, nil
}

// ScanUserEphemeralQR handles scanning of user P2P ephemeral QR codes
func (s *userEphemeralQR) ScanUserEphemeralQR(
	ctx context.Context,
	qrID string,
) (*dto.UserEphemeralQRScanResponse, error) {
	cacheKey := fmt.Sprintf(constant.UserEphemeralQRKeyPrefix, qrID)

	qrCode, err := s.cache.Get(ctx, cacheKey)
	if err != nil {
		s.logger.Error(ctx, "failed to get user ephemeral QR code from cache",
			zap.String("qr_id", qrID),
			zap.Error(err))

		return nil, errors.ErrInternalServerError.Wrap(err, "failed to retrieve QR code from cache")
	}

	if qrCode == nil {
		s.logger.Error(ctx, "user ephemeral QR code not found or expired",
			zap.String("qr_id", qrID))

		return nil, errors.ErrNoRecordFound.New("ephemeral QR code not found or expired")
	}

	// Check if already used
	if qrCode.IsUsed {
		s.cache.Delete(ctx, cacheKey) //nolint
		return nil, errors.ErrBadRequest.New("QR code has already been used")
	}

	// Check if expired
	if time.Now().After(qrCode.ExpiresAt) {
		s.cache.Delete(ctx, cacheKey) //nolint
		return nil, errors.ErrBadRequest.New("QR code has expired")
	}

	return &dto.UserEphemeralQRScanResponse{
		QRCode:         qrCode.UserEphemeralQRCode,
		Receiver:       qrCode.ReceiverInfo,
		IsFixedAmount:  qrCode.IsFixedAmount(),
		RequiredAmount: qrCode.Amount,
	}, nil
}

// ProcessUserEphemeralQRPayment processes P2P payment for ephemeral QR code
func (s *userEphemeralQR) ProcessUserEphemeralQRPayment(
	ctx context.Context,
	req dto.UserEphemeralQRPaymentRequest,
) (*dto.PaymentIntent, error) {
	cacheKey := fmt.Sprintf(constant.UserEphemeralQRKeyPrefix, req.QRCodeID)

	qrCode, err := s.cache.Get(ctx, cacheKey)
	if err != nil {
		s.logger.Error(ctx, "failed to get user ephemeral QR code from cache",
			zap.String("qr_id", req.QRCodeID),
			zap.Error(err))

		return nil, errors.ErrInternalServerError.Wrap(err, "failed to retrieve QR code from cache")
	}

	if qrCode == nil {
		s.logger.Error(ctx, "user ephemeral QR code not found or expired",
			zap.String("qr_id", req.QRCodeID))

		return nil, errors.ErrNoRecordFound.New("ephemeral QR code not found or expired")
	}

	// Check if already used
	if qrCode.IsUsed {
		s.cache.Delete(ctx, cacheKey) //nolint
		return nil, errors.ErrBadRequest.New("QR code has already been used")
	}

	// Check if expired
	if time.Now().After(qrCode.ExpiresAt) {
		s.cache.Delete(ctx, cacheKey) //nolint
		return nil, errors.ErrBadRequest.New("QR code has expired")
	}

	// Validate payment request
	if err := req.Validate(&qrCode.UserEphemeralQRCode); err != nil {
		s.logger.Error(ctx, "invalid payment request", zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid payment data")
	}

	// Validate that payer is different from receiver
	payerPhone := phonenumber.Parse(req.PayerPhoneNumber, "ET")
	if payerPhone == qrCode.ReceiverInfo.PhoneNumber {
		return nil, errors.ErrBadRequest.New("cannot pay to yourself")
	}

	// Mark QR code as used
	qrCode.IsUsed = true
	if err := s.cache.Set(ctx, cacheKey, qrCode); err != nil {
		s.logger.Error(ctx, "failed to update user ephemeral QR code in cache",
			zap.String("qr_id", req.QRCodeID),
			zap.Error(err))

		return nil, errors.ErrInternalServerError.Wrap(err, "failed to process payment")
	}

	// Determine payment amount
	paymentAmount := req.Amount
	if qrCode.IsFixedAmount() {
		paymentAmount = qrCode.Amount
	}

	// Get configuration
	config, err := s.configStorage.GetConfig(ctx)
	if err != nil {
		// Restore QR code as unused
		qrCode.IsUsed = false
		s.cache.Set(ctx, cacheKey, qrCode) //nolint:errcheck

		return nil, err
	}

	// Get currency (assuming ETB for P2P transfers)
	currency, err := s.currencyStorage.GetCurrenciesByCode(ctx, constant.ETB)
	if err != nil {
		// Restore QR code as unused
		qrCode.IsUsed = false
		s.cache.Set(ctx, cacheKey, qrCode) //nolint:errcheck

		return nil, err
	}

	// Prepare description
	description := qrCode.Description
	if description == "" {
		if req.Description != "" {
			description = req.Description
		} else {
			description = fmt.Sprintf("P2P Transfer of %s ETB", paymentAmount.String())
		}
	}

	// Generate unique reference for the transaction
	ref, err := utils.GenerateHash(uuid.NewString()+qrCode.ReceiverInfo.UserID, 8)
	if err != nil {
		s.logger.Error(ctx, "failed to generate payment reference", zap.Error(err))
		return nil, errors.ErrInternalServerError.Wrap(err, "failed to generate payment reference")
	}

	paymentIntent, err := s.paymentIntentStorage.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		PaymentType:   constant.PaymentTypeP2P,
		Status:        constant.StatusPending,
		Amount:        paymentAmount,
		ReturnURL:     req.ReturnURL,
		Description:   description,
		CurrencyID:    currency.ID,
		BillRefNO:     ref,
		ConfigVersion: config.Version,
		// PayerUserID:       param.FromUserID,
		ParticipantUserID: qrCode.ReceiverInfo.UserID,
		SplitBill:         constant.StatusBoolNO,
	})
	if err != nil {
		// Restore QR code as unused
		qrCode.IsUsed = false
		s.cache.Set(ctx, cacheKey, qrCode) //nolint:errcheck

		return nil, err
	}

	// Set additional payment intent properties for P2P
	paymentIntent.Currency = *currency
	paymentIntent.TopayURL = fmt.Sprintf(s.topayURL, paymentIntent.ID.String())

	return paymentIntent, nil
}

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
