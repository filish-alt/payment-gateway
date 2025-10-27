package wallet

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/url"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"
	"paymentgateway/platform/utils"
	"strings"
	"time"
	"unicode/utf8"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/disintegration/imaging"
	"github.com/dongri/phonenumber"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/skip2/go-qrcode"
	"go.uber.org/zap"
)

type wallet struct {
	// logger
	logger                   logit.Logger
	acc                      accounting_client.AccountingClient
	merchantPersistence      storage.Merchant
	walletPersistence        storage.Wallet
	paymentMethodPersistence storage.PaymentMethod
	accConfig                state.AccountingParams
	qRCodeConfig             state.QRCodeConfig
	paymentIntentPersistence storage.PaymentIntent
	customerPersistence      storage.Customer
	configPersistence        storage.Config
	currencyPersistence      storage.Currency
	discountPersistence      storage.Discount
	userPersistence          storage.Users
	enatBankPlatform         platform.EnatBank
	telebirrPlatform         platform.Telebirr
	mpesaPlatform            platform.MPesa
	awashPlatform            platform.Awash
}

func Init(logger logit.Logger,
	acc accounting_client.AccountingClient,
	merchantPersistence storage.Merchant,
	walletPersistence storage.Wallet,
	accConfig state.AccountingParams,
	paymentMethodPersistence storage.PaymentMethod,
	qRCodeConfig state.QRCodeConfig,
	paymentIntentPersistence storage.PaymentIntent,
	customerPersistence storage.Customer,
	configPersistence storage.Config,
	currencyPersistence storage.Currency,
	discountPersistence storage.Discount,
	userPersistence storage.Users,
	enatBankPlatform platform.EnatBank,
	telebirrPlatform platform.Telebirr,
	mpesaPlatform platform.MPesa,
	awashPlatform platform.Awash,
) module.Wallet {
	return &wallet{
		logger:                   logger,
		acc:                      acc,
		merchantPersistence:      merchantPersistence,
		walletPersistence:        walletPersistence,
		accConfig:                accConfig,
		paymentMethodPersistence: paymentMethodPersistence,
		qRCodeConfig:             qRCodeConfig,
		paymentIntentPersistence: paymentIntentPersistence,
		customerPersistence:      customerPersistence,
		configPersistence:        configPersistence,
		currencyPersistence:      currencyPersistence,
		discountPersistence:      discountPersistence,
		userPersistence:          userPersistence,
		enatBankPlatform:         enatBankPlatform,
		telebirrPlatform:         telebirrPlatform,
		mpesaPlatform:            mpesaPlatform,
		awashPlatform:            awashPlatform,
	}
}

func (w *wallet) CreateGigWallet(ctx context.Context,
	merchantID string,
	wallet dto.CreateWalletsParams) (*dto.Wallet, error) {
	pm, _, err := w.paymentMethodPersistence.GetAllPaymentMethods(ctx, pagewave.FilterParams{})
	if err != nil {
		return nil, err
	}

	err = wallet.Validate(pm)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid wallet data")
		w.logger.Error(ctx, "invalid wallet data", zap.Error(err))

		return nil, err
	}

	parsedMerchantID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		w.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, err
	}

	merchant, err := w.merchantPersistence.GetMerchantByID(ctx, parsedMerchantID)
	if err != nil {
		return nil, err
	}

	account, err := w.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
		ParentID:      w.accConfig.MerchantsAccountParentID,
		AccountHolder: merchant.ID.String(),
		Name:          (merchant.Name + " - " + wallet.Name),
		Balance:       decimal.Zero,
	})
	if err != nil {
		err = errors.ErrAccountingError.Wrap(err, "unable to create account")
		w.logger.Error(context.Background(),
			"Error Account Module, unable to create account", zap.Error(err))

		return nil, err
	}

	return w.walletPersistence.CreateWallet(ctx, dto.Wallet{
		WalletID:    account.Data.ID,
		Type:        constant.WalletTypeGig,
		MerchantID:  merchant.ID,
		Name:        wallet.Name,
		Description: wallet.Description,
	}, wallet.PaymentChannels,
	)
}

func (w *wallet) GetWallet(ctx context.Context, id string, merchantID string) (*dto.Wallet, error) {
	walletID, err := uuid.Parse(id)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid wallet id")

		w.logger.Error(ctx, "invalid wallet id", zap.String("wallet-id", id))

		return nil, err
	}

	merchantIDParsed, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		w.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, err
	}

	wallet, err := w.walletPersistence.GetWallet(ctx, walletID, merchantIDParsed)
	if err != nil {
		return nil, err
	}

	account, err := w.acc.GetAccount(ctx, wallet.WalletID)
	if err != nil {
		err = errors.ErrAccountingError.Wrap(err, "unable to get account")
		w.logger.Error(context.Background(),
			"unable to get account", zap.Error(err))

		return nil, err
	}

	wallet.AccountDetail = &dto.AccountDetail{
		ID:             account.Data.ID,
		ParentID:       account.Data.ParentID,
		Name:           account.Data.Name,
		Type:           constant.AccountType(account.Data.Type),
		AccountHolder:  account.Data.AccountHolder,
		NormalBalance:  account.Data.NormalBalance,
		Balance:        account.Data.Balance,
		Status:         constant.AccountStatus(account.Data.Status),
		OpeningBalance: account.Data.OpeningBalance,
		CanGoNegative:  account.Data.CanGoNegative,
		IsInternal:     account.Data.IsInternal,
		CreatedAt:      account.Data.CreatedAt,
		UpdatedAt:      account.Data.UpdatedAt,
	}

	for i := range wallet.QRCodes {
		if err = w.generateQRWithLogo(ctx, &wallet.QRCodes[i]); err != nil {
			return nil, err
		}
	}

	return wallet, nil
}

func (w *wallet) UpdateWallet(ctx context.Context,
	walletID, merchantID string,
	param dto.UpdateWallet) (*dto.Wallet, error) {
	merchantIDParsed, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		w.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, err
	}

	walletIDParsed, err := uuid.Parse(walletID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid wallet id")

		w.logger.Error(ctx, "invalid wallet id", zap.String("wallet-id", walletID))

		return nil, err
	}

	wallet, err := w.walletPersistence.GetWallet(ctx, walletIDParsed, merchantIDParsed)
	if err != nil {
		return nil, err
	}

	if wallet.Type == constant.WalletTypeMain {
		err := errors.ErrBadRequest.New("Not authorized to update the merchants primary wallet")
		w.logger.Error(ctx, "You can not update the merchants primary wallet detail",
			zap.String("wallet-id", walletID), zap.Error(err))

		return nil, err
	}

	pm, _, err := w.paymentMethodPersistence.GetAllPaymentMethods(ctx, pagewave.FilterParams{})
	if err != nil {
		return nil, err
	}

	if err := param.Validate(pm); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid wallet data")
		w.logger.Error(ctx, "invalid wallet data", zap.Error(err))

		return nil, err
	}

	wallet, err = w.walletPersistence.UpdateWallet(ctx, walletIDParsed, merchantIDParsed, param)
	if err != nil {
		return nil, err
	}

	wallet.PaymentChannels = pm

	return wallet, nil
}

func (w *wallet) GetMerchantWallets(ctx context.Context,
	param pagewave.PgnFltQueryParams,
	merchantID string) ([]dto.Wallet, *response.MetaData, error) {
	merchantIDParsed, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		w.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, nil, err
	}

	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "w.updated_at",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "w.created_at",
		},
		{
			Name:   "name",
			Type:   pagewave.String,
			DBName: "w.name",
		},
		{
			Name:   "description",
			Type:   pagewave.String,
			DBName: "w.description",
		},
		{
			Name:          "merchant_id",
			Type:          pagewave.String,
			DBName:        "w.merchant_id",
			DisableSearch: true,
		},
		{
			Name:   "status",
			Type:   pagewave.String,
			DBName: "w.status",
		},
		{
			Name:   "type",
			Type:   pagewave.Enum,
			DBName: "w.type",
			Values: []string{
				string(constant.WalletTypeGig),
				string(constant.WalletTypeMain),
			},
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
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid filter params")
		w.logger.Error(ctx, "invalid filter params", zap.Error(err))

		return nil, nil, err
	}

	wallets, metaData, err := w.walletPersistence.GetMerchantWallets(ctx, merchantIDParsed, filter)
	if err != nil {
		return nil, nil, err
	}

	for i, wallet := range wallets {
		account, err := w.acc.GetAccount(ctx, wallet.WalletID)
		if err != nil {
			err = errors.ErrAccountingError.Wrap(err, "unable to get account")
			w.logger.Error(context.Background(),
				"Error Account Module, unable to get account", zap.Error(err))

			return nil, nil, err
		}

		wallets[i].AccountDetail = &dto.AccountDetail{
			ID:             account.Data.ID,
			ParentID:       account.Data.ParentID,
			Name:           account.Data.Name,
			Type:           constant.AccountType(account.Data.Type),
			AccountHolder:  account.Data.AccountHolder,
			NormalBalance:  account.Data.NormalBalance,
			Balance:        account.Data.Balance,
			Status:         constant.AccountStatus(account.Data.Status),
			OpeningBalance: account.Data.OpeningBalance,
			CanGoNegative:  account.Data.CanGoNegative,
			IsInternal:     account.Data.IsInternal,
			CreatedAt:      account.Data.CreatedAt,
			UpdatedAt:      account.Data.UpdatedAt,
		}

		for j := range wallets[i].QRCodes {
			if err = w.generateQRWithLogo(ctx, &wallets[i].QRCodes[j]); err != nil {
				return nil, nil, err
			}
		}
	}

	return wallets, metaData, nil
}

func (w *wallet) DeleteWallet(ctx context.Context, merchantID, walletID string) (*dto.Wallet, error) {
	walletIDParsed, err := uuid.Parse(walletID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid wallet id")

		w.logger.Error(ctx, "invalid wallet id", zap.String("wallet-id", walletID))

		return nil, err
	}

	merchantIDParsed, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		w.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, err
	}

	wallet, err := w.walletPersistence.GetWallet(ctx, walletIDParsed, merchantIDParsed)
	if err != nil {
		return nil, err
	}

	if wallet.Type == constant.WalletTypeMain {
		err := errors.ErrBadRequest.New("cannot delete main wallet")
		w.logger.Error(ctx, "not authorized to delete the main wallet", zap.Error(err))

		return nil, err
	}

	return w.walletPersistence.DeleteWallet(ctx, merchantIDParsed, walletIDParsed)
}

func (w *wallet) GenerateQrCode(ctx context.Context, req dto.CreateQrCode, merchantID string) (*dto.QrCode, error) {
	if err := req.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid qr code data")
		w.logger.Error(ctx, "invalid qr code data", zap.Error(err))

		return nil, err
	}

	merchantIDParsed, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		w.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, err
	}

	wallet, err := w.getTargetWallet(ctx, merchantIDParsed, *req.WalletID)
	if err != nil {
		return nil, err
	}

	// Create the QR code
	qr, err := w.walletPersistence.InsertQRMetaData(ctx, req, wallet.ID)
	if err != nil {
		return nil, err
	}

	// Set wallet association and clear existing QR codes for clean response
	wallet.QRCodes = nil
	qr.Wallet = wallet

	// Generate QR code image with logo
	if err = w.generateQRWithLogo(ctx, qr); err != nil {
		return nil, err
	}

	return qr, nil
}

func (w *wallet) getTargetWallet(ctx context.Context, merchantID, walletID uuid.UUID) (*dto.Wallet, error) {
	if walletID != uuid.Nil {
		return w.walletPersistence.GetWallet(ctx, walletID, merchantID)
	}

	return w.walletPersistence.GetPrimaryWalletByMerchantID(ctx, merchantID)
}

func (w *wallet) ProcessQrCode(ctx context.Context, qrData string) (string, error) {
	qrID, receivedMAC, err := w.ParseQRData(ctx, qrData)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid QR code")
		return "", err
	}

	if !utils.VerifyHMAC(qrID.String(), receivedMAC, w.qRCodeConfig.Secret) {
		err := errors.ErrInternalServerError.New("invalid signature")
		w.logger.Error(ctx, "invalid signature", zap.String("signature", receivedMAC), zap.Error(err))

		return "", err
	}

	token, err := w.GeneratePaymentToken(ctx, qrID)
	if err != nil {
		return "", errors.ErrInternalServerError.Wrap(err, "unable to generate payment token")
	}

	return fmt.Sprintf(w.qRCodeConfig.PaymentURL, url.QueryEscape(token)), nil
}

func (w *wallet) GeneratePaymentToken(ctx context.Context, qrID uuid.UUID) (string, error) {
	// Create a JTI (unique identifier for token) using random data
	jti := utils.GenerateCustomRandomString(utils.SmallLetters+utils.CapitalLetters+utils.Digits, 32)

	// Calculate expiry time
	expires := time.Now().Add(w.qRCodeConfig.TokenExpireTime)

	// Generate token payload with HMAC
	payload := fmt.Sprintf("%s|%s|%s", qrID, jti, w.qRCodeConfig.Secret)

	// Generate secure HMAC
	signature := utils.GenerateHMAC(payload, w.qRCodeConfig.Secret)

	// Create complete token
	token := fmt.Sprintf("%s|%s|%s", qrID, jti, signature)

	// Hash the token
	hasher := sha256.New()
	hasher.Write([]byte(token))
	tokenHash := hex.EncodeToString(hasher.Sum(nil))

	// Insert token details into the database
	_, err := w.walletPersistence.CreateQRPaymentToken(ctx, dto.CreateQRPaymentToken{
		QrCodeID:  qrID,
		TokenHash: tokenHash,
		Jti:       jti,
		ExpiresAt: expires,
	})
	if err != nil {
		return "", err
	}

	return token, nil
}

func (w *wallet) ValidatePaymentToken(ctx context.Context, token string) (uuid.UUID, string, error) {
	// Hash the incoming token
	hasher := sha256.New()
	hasher.Write([]byte(token))
	tokenHash := hex.EncodeToString(hasher.Sum(nil))

	// Retrieve the token record from the database
	tokenRecord, err := w.walletPersistence.ValidateQRPaymentToken(ctx, tokenHash)
	if err != nil {
		return uuid.Nil, "", err
	}

	// Check for token usage
	if tokenRecord.IsUsed {
		err := errors.ErrBadRequest.New("token has already been used")
		w.logger.Error(ctx, "token has already been used", zap.String("token", token), zap.Error(err))

		return uuid.Nil, "", err
	}

	return tokenRecord.QrCodeID, tokenHash, nil
}

func (w *wallet) generateQRWithLogo(ctx context.Context, q *dto.QrCode) error {
	content := fmt.Sprintf(w.qRCodeConfig.ProcessURL,
		q.ID.String(),
		url.QueryEscape(utils.GenerateHMAC(q.ID.String(), w.qRCodeConfig.Secret)),
	)

	// Generate QR code
	qr, err := qrcode.New(content, qrcode.Medium)
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "failed to generate QR code")
		w.logger.Error(ctx, "QR generation failed",
			zap.String("qr_id", q.ID.String()),
			zap.Error(err),
		)

		return err
	}

	qrImg := qr.Image(256)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, w.qRCodeConfig.Logo, nil)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "Failed to prepare logo image request")
		w.logger.Error(ctx, "Failed to prepare logo image request", zap.Error(err))

		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "Failed to fetch logo image")
		w.logger.Error(ctx, "Failed to fetch logo image", zap.Error(err))

		return err
	}

	defer resp.Body.Close()

	logoImg, _, err := image.Decode(resp.Body)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "Failed to decode logo image")
		w.logger.Error(ctx, "Failed to decode logo image", zap.Error(err))

		return err
	}

	logoWidth := qrImg.Bounds().Dx() / 3
	origWidth := logoImg.Bounds().Dx()
	origHeight := logoImg.Bounds().Dy()

	scaleFactor := float64(logoWidth) / float64(origWidth)

	logoHeight := int(float64(origHeight) * scaleFactor)

	resizedLogo := imaging.Resize(logoImg, logoWidth, logoHeight, imaging.Lanczos)

	finalImg := imaging.OverlayCenter(qrImg, resizedLogo, 1.0)

	var buf bytes.Buffer
	if err := png.Encode(&buf, finalImg); err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "failed to encode PNG")
		w.logger.Error(ctx, "PNG encoding failed",
			zap.String("qr_id", q.ID.String()),
			zap.Error(err),
		)

		return err
	}

	base64Image := base64.StdEncoding.EncodeToString(buf.Bytes())
	q.ImageData = fmt.Sprintf("data:image/png;base64,%s", base64Image)

	return nil
}

func (w *wallet) ParseQRData(ctx context.Context, qrData string) (uuid.UUID, string, error) {
	const (
		prefix       = "qr_"
		minSecretLen = 32  // For base64url-encoded SHA256
		maxSecretLen = 512 // Arbitrary safety limit
	)

	// Validate prefix and minimum length
	if !strings.HasPrefix(qrData, prefix) {
		err := errors.ErrBadRequest.New("invalid QR code format: missing 'qr_' prefix")
		w.logger.Error(ctx, "invalid QR code format",
			zap.String("qrData", qrData),
			zap.Error(err),
		)

		return uuid.Nil, "", err
	}

	// Split into components
	parts := strings.SplitN(qrData, "_", 3)
	if len(parts) != 3 {
		err := errors.ErrBadRequest.New(
			fmt.Sprintf("invalid QR code format: expected 3 parts, got %d", len(parts)),
		)
		w.logger.Error(ctx, "invalid QR code parts",
			zap.String("qrData", qrData),
			zap.Int("parts", len(parts)),
			zap.Error(err),
		)

		return uuid.Nil, "", err
	}

	// Parse UUID
	qrID, err := uuid.Parse(parts[1])
	if err != nil {
		err := errors.ErrBadRequest.New(
			fmt.Sprintf("invalid UUID format: %v", err),
		)
		w.logger.Error(ctx, "invalid UUID format",
			zap.String("uuidPart", parts[1]),
			zap.Error(err),
		)

		return uuid.Nil, "", err
	}

	// Validate secret
	secret := parts[2]

	secretLen := utf8.RuneCountInString(secret)
	if secretLen < minSecretLen {
		err := errors.ErrBadRequest.New(
			fmt.Sprintf("invalid secret: too short (min %d chars)", minSecretLen),
		)
		w.logger.Error(ctx, "secret too short",
			zap.Int("length", secretLen),
			zap.Int("minLength", minSecretLen),
			zap.Error(err),
		)

		return uuid.Nil, "", err
	}

	if secretLen > maxSecretLen {
		err := errors.ErrBadRequest.New(
			fmt.Sprintf("invalid secret: too long (max %d chars)", maxSecretLen),
		)
		w.logger.Error(ctx, "secret too long",
			zap.Int("length", secretLen),
			zap.Int("maxLength", maxSecretLen),
			zap.Error(err),
		)

		return uuid.Nil, "", err
	}

	return qrID, secret, nil
}

func (w *wallet) GetQRCodeDetail(ctx context.Context, token string) (*dto.QrCode, error) {
	qrID, _, err := w.ValidatePaymentToken(ctx, token)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid token")
		return nil, err
	}

	qrCode, err := w.walletPersistence.GetQRMetaData(ctx, qrID)
	if err != nil {
		return nil, err
	}

	if !qrCode.ExpiresAt.IsZero() && time.Now().Unix() > qrCode.ExpiresAt.Unix() {
		err := errors.ErrBadRequest.New("QR code expired")
		w.logger.Error(ctx, "QR code expired", zap.String("exp", qrCode.ExpiresAt.String()), zap.Error(err))

		return nil, err
	}

	if qrCode.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New(
			fmt.Sprintf("QR code is not active (current status: %s)", qrCode.Status),
		)
		w.logger.Error(ctx,
			"cannot process inactive QR code",
			zap.String("qr_code_id", qrCode.ID.String()), // Log the QR code ID if available
			zap.String("current_status", string(qrCode.Status)),
			zap.String("required_status", string(constant.StatusActive)),
			zap.Error(err),
		)

		return nil, err
	}

	// Check if QR code has specific payment channels
	qrPaymentChannels, err := w.walletPersistence.GetQRCodePaymentChannels(ctx, qrCode.ID)
	if err != nil {
		w.logger.Error(ctx, "error getting QR code payment channels", zap.Error(err))
		// Continue with wallet payment channels if QR-specific channels fail
	}

	if len(qrPaymentChannels) > 0 {
		qrCode.Wallet.PaymentChannels = qrPaymentChannels
	} else {
		pm, _, err := w.paymentMethodPersistence.GetAllPaymentMethods(ctx, pagewave.FilterParams{})
		if err != nil {
			return nil, err
		}

		qrCode.Wallet.PaymentChannels = AllowedPaymentMethods(pm, *qrCode.Wallet)
	}

	return qrCode, nil
}

func (w *wallet) QRPayment(ctx context.Context, token string, param dto.QRPayment) (*dto.PaymentIntent, error) {
	qrID, token, err := w.ValidatePaymentToken(ctx, token)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid token")
		return nil, err
	}

	qr, err := w.walletPersistence.GetQRMetaData(ctx, qrID)
	if err != nil {
		return nil, err
	}

	if err := param.Validate(qr); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid payment data")
		w.logger.Error(ctx, "invalid payment data", zap.Error(err))

		return nil, err
	}

	if !qr.ExpiresAt.IsZero() && time.Now().Unix() > qr.ExpiresAt.Unix() {
		err := errors.ErrBadRequest.New("QR code expired")
		w.logger.Error(ctx, "QR code expired", zap.String("exp", qr.ExpiresAt.String()), zap.Error(err))

		return nil, err
	}

	if qr.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New(
			fmt.Sprintf("QR code is not active (current status: %s)", qr.Status),
		)
		w.logger.Error(ctx,
			"cannot process inactive QR code",
			zap.String("qr_code_id", qr.ID.String()),
			zap.String("current_status", string(qr.Status)),
			zap.String("required_status", string(constant.StatusActive)),
			zap.Error(err),
		)

		return nil, err
	}

	if qr.Wallet.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New(
			fmt.Sprintf("wallet is not active (current status: %s)", qr.Status),
		)
		w.logger.Error(ctx,
			"cannot process inactive wallet",
			zap.String("wallet_id", qr.Wallet.ID.String()),
			zap.String("current_status", string(qr.Status)),
			zap.String("required_status", string(constant.StatusActive)),
			zap.Error(err),
		)

		return nil, err
	}

	if qr.Type == constant.QrCodeTypeStatic {
		param.Amount = qr.Amount
	}

	if param.Reason == "" {
		param.Reason = "Payment for goods/services"
	}

	customer, err := w.customerPersistence.CreateCustomer(ctx, dto.Customer{
		PhoneNumber: phonenumber.Parse(param.PhoneNumber, "ET"),
		MerchantID:  qr.Wallet.MerchantID,
		FullName:    param.FullName,
		Email:       param.Email,
	})
	if err != nil {
		return nil, err
	}

	config, err := w.configPersistence.GetConfig(ctx)
	if err != nil {
		return nil, err
	}

	currency, err := w.currencyPersistence.GetCurrenciesByCode(ctx, constant.ETB)
	if err != nil {
		return nil, err
	}

	pc := []uuid.UUID{}
	for _, p := range qr.Wallet.PaymentChannels {
		pc = append(pc, p.ID)
	}

	// Generate unique bill reference
	ref, err := utils.GenerateHash(uuid.NewString()+token+time.Now().String(), 8)
	if err != nil {
		w.logger.Error(ctx, "failed to generate payment reference", zap.Error(err))
		return nil, errors.ErrInternalServerError.Wrap(err, "failed to generate payment reference")
	}

	pay, err := w.paymentIntentPersistence.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ThirdPartyPaymentID: token,
		PaymentType:         constant.PaymentTypeOneTime,
		Status:              constant.StatusPending,
		Amount:              param.Amount,
		CallBackURL:         qr.Wallet.Merchant.CallbackURL,
		ReturnURL:           qr.Wallet.Merchant.ReturnURL,
		MerchantID:          qr.Wallet.Merchant.ID,
		Description:         param.Reason,
		SplitBill:           constant.StatusBoolNO,
		CurrencyID:          currency.ID,
		CustomerID:          customer.ID,
		ConfigVersion:       config.Version,
		WalletID:            qr.WalletID,
		PaymentMethodList:   pc,
		BillRefNO:           ref,
	})
	if err != nil {
		return nil, err
	}

	pay.Customer = customer
	pay.Merchant = *qr.Wallet.Merchant
	pay.Currency = *currency
	pay.Wallet = *qr.Wallet

	// Everything is valid, mark token as used
	_, err = w.walletPersistence.MarkQRPaymentTokenAsUsed(ctx, token)
	if err != nil {
		return nil, err
	}

	return pay, err
}

func (w *wallet) UpdateQRCode(
	ctx context.Context,
	qrCodeID,
	merchantID string,
	param dto.UpdateQrCode,
) (*dto.QrCode, error) {
	qrCodeIDParsed, err := uuid.Parse(qrCodeID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid qr code id")

		w.logger.Error(ctx, "invalid qr code id", zap.String("qr-code-id", qrCodeID))

		return nil, err
	}

	merchantIDParsed, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		w.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, err
	}

	// Get current QR code to validate against
	currentQR, err := w.walletPersistence.GetQRMetaData(ctx, qrCodeIDParsed)
	if err != nil {
		return nil, err
	}

	// Validate the update request against current QR code data
	if err := param.Validate(currentQR); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid qr code update data")
		w.logger.Error(ctx, "invalid qr code update data", zap.Error(err))

		return nil, err
	}

	// Update the QR code
	qr, err := w.walletPersistence.UpdateQRCode(ctx, qrCodeIDParsed, merchantIDParsed, param)
	if err != nil {
		return nil, err
	}

	// Get the wallet information for response
	wallet, err := w.walletPersistence.GetWallet(ctx, qr.WalletID, merchantIDParsed)
	if err != nil {
		w.logger.Error(ctx, "unable to get wallet", zap.Error(err))
		// Don't fail the update
	} else {
		qr.Wallet = wallet
	}

	// Generate QR code image if wallet is available
	if qr.Wallet != nil {
		if err = w.generateQRWithLogo(ctx, qr); err != nil {
			w.logger.Error(ctx, "unable to generate QR image", zap.Error(err))
			// Don't fail the update, just log the error
		}
	}

	return qr, nil
}

func (w *wallet) DeleteQRCode(ctx context.Context, merchantID, qrCodeID string) (*dto.QrCode, error) {
	qrCodeIDParsed, err := uuid.Parse(qrCodeID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid wallet id")

		w.logger.Error(ctx, "invalid wallet id", zap.String("qr-code-id", qrCodeID))

		return nil, err
	}

	merchantIDParsed, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		w.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, err
	}

	return w.walletPersistence.DeleteQRCode(ctx, merchantIDParsed, qrCodeIDParsed)
}

func (w *wallet) ValidateDiscountRedemption(ctx context.Context,
	token string,
	param dto.ValidateDiscountRedemption) (*dto.Discount, error) {
	qrID, _, err := w.ValidatePaymentToken(ctx, token)
	if err != nil {
		return nil, err
	}

	if param.PhoneNumber = phonenumber.Parse(param.PhoneNumber, "ET"); param.PhoneNumber == "" {
		err := errors.ErrInvalidUserInput.New("invalid phone number")

		w.logger.Error(ctx, "invalid phone number", zap.String("phone-number", param.PhoneNumber))

		return nil, err
	}

	qrCode, err := w.walletPersistence.GetQRMetaData(ctx, qrID)
	if err != nil {
		return nil, err
	}

	if qrCode.Type == constant.QrCodeTypeStatic {
		param.Amount = qrCode.Amount
	}

	discount, ok, err := w.discountPersistence.GetActivePaymentDiscount(ctx, dto.FetchActiveDiscountParams{
		DiscountCode: param.DiscountCode,
		MerchantID:   qrCode.Wallet.MerchantID,
	})
	if err != nil {
		return nil, err
	}

	if !ok {
		return nil, errors.ErrNoRecordFound.New("discount not found")
	}

	if _, err := w.walletPersistence.ValidateDiscountRedemption(ctx,
		param,
		discount.ID,
		qrCode.Wallet.MerchantID); err != nil {
		return nil, err
	}

	return discount, nil
}

func (w *wallet) TransferBalance(ctx context.Context,
	fromMerchantID string,
	param dto.CreateWalletTransfer) (*dto.WalletTransfer, error) {
	// Validate the transfer parameters
	if err := param.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid transfer parameters")
		w.logger.Error(ctx, "invalid transfer parameters", zap.Error(err))

		return nil, err
	}

	// Parse fromMerchantID
	fromMerchantUUID, err := uuid.Parse(fromMerchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid from merchant id")

		w.logger.Error(ctx, "invalid from merchant id", zap.String("merchant-id", fromMerchantID))

		return nil, err
	}

	// Validate that the to merchant ID is different from from merchant ID
	if fromMerchantUUID == param.ToMerchantID {
		err := errors.ErrBadRequest.New("cannot transfer to the same merchant")

		w.logger.Error(ctx, "cannot transfer to the same merchant",
			zap.String("from_merchant_id", fromMerchantID),
			zap.String("to_merchant_id", param.ToMerchantID.String()))

		return nil, err
	}

	payment, err := w.paymentIntentPersistence.GetPaymentIntentDetail(ctx, param.PaymentIntentID, fromMerchantUUID)
	if err != nil {
		return nil, err
	}

	if payment.Status != constant.StatusSucceeded {
		err = errors.ErrBadRequest.New("payment is not completed")
		w.logger.Error(ctx, "payment is not completed", zap.Error(err))

		return nil, err
	}

	partnership, err := w.merchantPersistence.GetPartnerMerchantByPartnerAndParent(
		ctx,
		param.ToMerchantID,
		fromMerchantUUID)
	if err != nil {
		return nil, err
	}

	// Check if partnership is approved
	if partnership.IsApproved != constant.StatusBoolYes {
		err := errors.ErrBadRequest.New("partnership is not approved")

		w.logger.Error(ctx, "partnership not approved",
			zap.String("partnership_id", partnership.ID.String()),
			zap.String("approval_status", string(partnership.IsApproved)))

		return nil, err
	}

	// Use partnership defaults if amount or amount_type not provided
	if param.Amount.IsZero() {
		param.Amount = partnership.Amount
	}

	if param.AmountType == "" {
		param.AmountType = partnership.AmountType
	}

	// Get source merchant to validate existence
	sourceMerchant, err := w.merchantPersistence.GetMerchantByID(ctx, fromMerchantUUID)
	if err != nil {
		return nil, err
	}

	// Get destination merchant to validate existence
	destinationMerchant, err := w.merchantPersistence.GetMerchantByID(ctx, param.ToMerchantID)
	if err != nil {
		return nil, err
	}

	// Get source wallet
	fromWallet, err := w.walletPersistence.GetPrimaryWalletByMerchantID(ctx, fromMerchantUUID)
	if err != nil {
		return nil, err
	}

	// Get destination wallet
	toWallet, err := w.walletPersistence.GetPrimaryWalletByMerchantID(ctx, param.ToMerchantID)
	if err != nil {
		return nil, err
	}

	// Check wallet statuses
	if fromWallet.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("source wallet is not active")

		w.logger.Error(ctx, "source wallet is not active",
			zap.String("wallet_id", fromWallet.ID.String()),
			zap.String("status", string(fromWallet.Status)))

		return nil, err
	}

	if toWallet.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("destination wallet is not active")

		w.logger.Error(ctx, "destination wallet is not active",
			zap.String("wallet_id", toWallet.ID.String()),
			zap.String("status", string(toWallet.Status)))

		return nil, err
	}

	// Get source account balance
	fromAccount, err := w.acc.GetAccount(ctx, fromWallet.WalletID)
	if err != nil {
		err = errors.ErrAccountingError.Wrap(err, "unable to get source account")
		w.logger.Error(ctx, "unable to get source account", zap.Error(err))

		return nil, err
	}
	// Calculate actual transfer amount based on amount type
	var actualTransferAmount decimal.Decimal
	if param.AmountType == constant.AmountTypePercentage {
		// Calculate percentage of balance
		actualTransferAmount = payment.Amount.Mul(param.Amount).Div(decimal.NewFromInt(100))
	} else {
		// Use flat amount
		actualTransferAmount = param.Amount
	}

	// Validate minimum transfer amount
	if actualTransferAmount.LessThan(decimal.NewFromFloat(0.01)) {
		err := errors.ErrBadRequest.New("transfer amount too small")

		w.logger.Warn(ctx, "transfer amount too small",
			zap.String("transfer_amount", actualTransferAmount.String()))

		return nil, err
	}

	// Check if source account has sufficient balance
	if fromAccount.Data.Balance.LessThan(actualTransferAmount) {
		err := errors.ErrBadRequest.New("insufficient balance")

		w.logger.Warn(ctx, "insufficient balance",
			zap.String("current_balance", fromAccount.Data.Balance.String()),
			zap.String("transfer_amount", actualTransferAmount.String()))

		return nil, err
	}

	transfer, err := w.walletPersistence.TransferBalance(ctx, fromMerchantUUID, dto.WalletTransfer{
		ToMerchantID:         param.ToMerchantID,
		Amount:               param.Amount,
		AmountType:           param.AmountType,
		Description:          param.Description,
		ActualTransferAmount: actualTransferAmount,
		ReferenceKey:         param.ReferenceKey,
	})
	if err != nil {
		return nil, err
	}

	if payment.Amount.LessThan(actualTransferAmount) {
		err := errors.ErrBadRequest.New("insufficient balance")

		w.logger.Warn(ctx, "insufficient balance",
			zap.String("current_balance", fromAccount.Data.Balance.String()),
			zap.String("transfer_amount", actualTransferAmount.String()))

		return nil, err
	}

	if param.Description == "" {
		param.Description = "Wallet transfer"
	}

	trn, err := w.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
		Ledgers: []accounting_client.Ledgers{
			{
				AccountID:            fromWallet.WalletID,
				CreditDebitIndicator: accounting_client.BalanceTypeDebit,
				Amount:               actualTransferAmount,
			},
			{
				AccountID:            toWallet.WalletID,
				CreditDebitIndicator: accounting_client.BalanceTypeCredit,
				Amount:               actualTransferAmount,
			},
		},
		Transaction: accounting_client.Transaction{
			ProductPaymentID:       transfer.ID.String(),
			Note:                   param.Description,
			Type:                   accounting_client.TransactionTypeTransfer,
			PaymentReferenceNumber: param.ReferenceKey,
			Detail: map[string]interface{}{
				// Core identifiers
				"transfer_id":           transfer.ID,
				"type":                  constant.TransactionTypeTransfer,
				"detail_schema_version": "v2.0",

				// Source merchant information
				"merchant_id":            sourceMerchant.ID,
				"merchant_name":          sourceMerchant.Name,
				"merchant_business_name": sourceMerchant.MerchantName,
				"merchant_phone":         phonenumber.Parse(sourceMerchant.PhoneNumber, "ET"),
				"merchant_email":         sourceMerchant.Email,
				"merchant_logo":          sourceMerchant.Logo,

				// Beneficiary merchant information
				"beneficiary_merchant_id":    destinationMerchant.ID,
				"beneficiary_merchant_name":  destinationMerchant.Name,
				"beneficiary_business_name":  destinationMerchant.MerchantName,
				"beneficiary_merchant_phone": phonenumber.Parse(destinationMerchant.PhoneNumber, "ET"),
				"beneficiary_merchant_email": destinationMerchant.Email,
				"beneficiary_merchant_logo":  destinationMerchant.Logo,

				// Financial details
				"amount":          actualTransferAmount.String(),
				"original_amount": param.Amount,
				"amount_type":     param.AmountType,
				"currency":        constant.ETB,
				"vat_amount":      0,
				"service_fee":     0,
				"provider_cut":    0,
				"net_amount":      actualTransferAmount.String(),

				"updated_at":  transfer.UpdatedAt,
				"description": param.Description,
				"bill_ref_no": param.ReferenceKey,
				"created_at":  transfer.CreatedAt,

				// Wallet information
				"from_wallet_id":   fromWallet.ID,
				"from_wallet_name": fromWallet.Name,
				"to_wallet_id":     toWallet.ID,
				"to_wallet_name":   toWallet.Name,
			},
		},
	})
	if err != nil {
		if _, err := w.walletPersistence.UpdateWalletTransfer(ctx, dto.WalletTransfer{
			ID:     transfer.ID,
			Status: constant.StatusFailed,
		}); err != nil {
			return nil, err
		}

		err = errors.ErrAccountingError.Wrap(err, "unable to process transfer")
		w.logger.Error(ctx, "unable to process transfer", zap.Error(err))

		return nil, err
	}

	return w.walletPersistence.UpdateWalletTransfer(ctx, dto.WalletTransfer{
		ID:            transfer.ID,
		TransactionID: trn.Data.Transaction.ID,
		Status:        constant.StatusCompleted,
	})
}

func AllowedPaymentMethods(pm []dto.PaymentMethod,
	wallet dto.Wallet) []dto.PaymentMethod {
	if len(wallet.PaymentChannels) > 0 {
		pc := []uuid.UUID{}
		for _, p := range wallet.PaymentChannels {
			pc = append(pc, p.ID)
		}

		return FilterPaymentMethods(pm, pc)
	} else if len(wallet.Merchant.PaymentMethodList) > 0 {
		return FilterPaymentMethods(pm, wallet.Merchant.PaymentMethodList)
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
