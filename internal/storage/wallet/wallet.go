package wallet

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type wallet struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func NewWallet(persistence persistencedb.PersistenceDB, logger logit.Logger) storage.Wallet {
	return &wallet{
		persistenceQueries: persistence,
		logger:             logger,
	}
}

func (w *wallet) CreateWallet(ctx context.Context, req dto.Wallet, paymentChannels uuid.UUIDs) (*dto.Wallet, error) {
	wallet, err := w.persistenceQueries.CreateWallet(ctx, db.CreateWalletParams{
		MerchantID:  req.MerchantID,
		WalletID:    req.WalletID,
		Type:        db.WalletType(req.Type),
		Name:        req.Name,
		Description: sql.StringOrNull(req.Description),
	}, paymentChannels)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create wallet")
		w.logger.Error(ctx, "unable to create wallet", zap.Error(err))

		return nil, err
	}

	return &dto.Wallet{
		ID:          wallet.ID,
		MerchantID:  wallet.MerchantID,
		WalletID:    wallet.WalletID,
		Type:        constant.WalletType(wallet.Type),
		Name:        wallet.Name,
		Description: wallet.Description.String,
		CreatedAt:   wallet.CreatedAt,
		UpdatedAt:   wallet.UpdatedAt,
		Status:      constant.Status(wallet.Status),
	}, nil
}

func (w *wallet) GetPrimaryWalletByMerchantID(ctx context.Context, merchantID uuid.UUID) (*dto.Wallet, error) {
	wallet, err := w.persistenceQueries.GetPrimaryWalletByMerchantID(ctx, merchantID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "wallet not found")
			w.logger.Error(ctx,
				"wallet not found",
				zap.Error(err),
				zap.String("merchant-id", merchantID.String()),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "Unable to get wallet")
		w.logger.Error(ctx, "Error getting wallet", zap.Error(err))

		return nil, err
	}

	pm := []dto.PaymentMethod{}
	if wallet.PaymentMethods.Bytes != nil {
		if err := json.Unmarshal(wallet.PaymentMethods.Bytes, &pm); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal payment channels fields")
			w.logger.Error(ctx,
				"unable to unmarshal payment channels fields", zap.Error(err),
				zap.String("payment channels", string(wallet.PaymentMethods.Bytes)))

			return nil, err
		}
	}

	qrCodes := []dto.QrCode{}
	if wallet.QrCodes.Bytes != nil {
		if err := json.Unmarshal(wallet.QrCodes.Bytes, &qrCodes); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal qr code fields")
			w.logger.Error(ctx,
				"unable to unmarshal qr code fields", zap.Error(err),
				zap.String("qr code", string(wallet.QrCodes.Bytes)))

			return nil, err
		}
	}

	return &dto.Wallet{
		ID:              wallet.ID,
		Name:            wallet.Name,
		MerchantID:      wallet.MerchantID,
		Description:     wallet.Description.String,
		Type:            constant.WalletType(wallet.Type),
		WalletID:        wallet.WalletID,
		Status:          constant.Status(wallet.Status),
		CreatedAt:       wallet.CreatedAt,
		UpdatedAt:       wallet.UpdatedAt,
		PaymentChannels: pm,
		QRCodes:         qrCodes,
	}, nil
}

func (w *wallet) GetWallet(ctx context.Context, wID, merchantID uuid.UUID) (*dto.Wallet, error) {
	wallet, err := w.persistenceQueries.GetWalletByID(ctx, db.GetWalletByIDParams{
		MerchantID: sql.UUIDOrNull(merchantID),
		ID:         wID,
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "wallet not found")
			w.logger.Error(ctx,
				"wallet not found",
				zap.Error(err),
				zap.String("merchant-id", merchantID.String()),
				zap.String("wallet-id", wID.String()),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "Unable to get wallet")
		w.logger.Error(ctx, "Error getting wallet", zap.Error(err))

		return nil, err
	}

	pm := []dto.PaymentMethod{}
	if wallet.PaymentMethods.Bytes != nil {
		if err := json.Unmarshal(wallet.PaymentMethods.Bytes, &pm); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal payment channels fields")
			w.logger.Error(ctx,
				"unable to unmarshal payment channels fields", zap.Error(err),
				zap.String("payment channels", string(wallet.PaymentMethods.Bytes)))

			return nil, err
		}
	}

	qrCodes := []dto.QrCode{}
	if wallet.QrCodes.Bytes != nil {
		if err := json.Unmarshal(wallet.QrCodes.Bytes, &qrCodes); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal qr code fields")
			w.logger.Error(ctx,
				"unable to unmarshal qr code fields", zap.Error(err),
				zap.String("qr code", string(wallet.QrCodes.Bytes)))

			return nil, err
		}
	}

	return &dto.Wallet{
		ID:              wallet.ID,
		Name:            wallet.Name,
		MerchantID:      wallet.MerchantID,
		Description:     wallet.Description.String,
		Type:            constant.WalletType(wallet.Type),
		WalletID:        wallet.WalletID,
		Status:          constant.Status(wallet.Status),
		CreatedAt:       wallet.CreatedAt,
		UpdatedAt:       wallet.UpdatedAt,
		PaymentChannels: pm,
		QRCodes:         qrCodes,
	}, nil
}

func (w *wallet) UpdateWallet(ctx context.Context,
	walletID,
	merchantID uuid.UUID,
	param dto.UpdateWallet) (*dto.Wallet, error) {
	wallet, err := w.persistenceQueries.UpdateWallet(ctx, db.UpdateWalletParams{
		ID:          walletID,
		MerchantID:  merchantID,
		Status:      db.NullStatus{Status: db.Status(param.Status), Valid: param.Status != ""},
		Name:        sql.StringOrNull(param.Name),
		Description: sql.StringOrNull(param.Description),
	}, param.PaymentChannels)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "wallet not found")
			w.logger.Error(ctx,
				"wallet not found",
				zap.Error(err),
				zap.String("wallet-id", walletID.String()),
			)

			return nil, err
		}

		err := errors.ErrUnableToUpdate.Wrap(err, "error updating the wallet")
		w.logger.Error(ctx, "unable to update the wallet", zap.Error(err), zap.Any("wallet", param))

		return nil, err
	}

	return &dto.Wallet{
		ID:          wallet.ID,
		MerchantID:  wallet.MerchantID,
		Name:        wallet.Name,
		Description: wallet.Description.String,
		Type:        constant.WalletType(wallet.Type),
		Status:      constant.Status(wallet.Status),
		CreatedAt:   wallet.CreatedAt,
		UpdatedAt:   wallet.UpdatedAt,
		WalletID:    wallet.WalletID,
	}, nil
}

func (w *wallet) GetMerchantWallets(ctx context.Context,
	merchantID uuid.UUID,
	param pagewave.FilterParams) ([]dto.Wallet, *response.MetaData, error) {
	wallets, metaData, err := w.persistenceQueries.GetMerchantWallets(ctx, param, merchantID)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "Unable to get wallet")
		w.logger.Error(ctx, "Error getting wallet", zap.Error(err))

		return nil, nil, err
	}

	walletList := []dto.Wallet{}

	for _, wallet := range wallets {
		pm := []dto.PaymentMethod{}
		if wallet.PaymentMethods.Bytes != nil {
			if err := json.Unmarshal(wallet.PaymentMethods.Bytes, &pm); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal payment channels fields")
				w.logger.Error(ctx,
					"unable to unmarshal payment channels fields", zap.Error(err),
					zap.String("payment channels", string(wallet.PaymentMethods.Bytes)))

				return nil, nil, err
			}
		}

		qrCodes := []dto.QrCode{}
		if wallet.QrCode.Bytes != nil {
			if err := json.Unmarshal(wallet.QrCode.Bytes, &qrCodes); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal qr code fields")
				w.logger.Error(ctx,
					"unable to unmarshal qr code fields", zap.Error(err),
					zap.String("qr code", string(wallet.QrCode.Bytes)))

				return nil, nil, err
			}
		}

		walletList = append(walletList, dto.Wallet{
			ID:              wallet.ID,
			Name:            wallet.Name,
			MerchantID:      wallet.MerchantID,
			Description:     wallet.Description.String,
			Type:            constant.WalletType(wallet.Type),
			WalletID:        wallet.WalletID,
			Status:          constant.Status(wallet.Status),
			CreatedAt:       wallet.CreatedAt,
			UpdatedAt:       wallet.UpdatedAt,
			PaymentChannels: pm,
			QRCodes:         qrCodes,
		})
	}

	return walletList, metaData, nil
}

func (w *wallet) DeleteWallet(ctx context.Context, merchantID, walletID uuid.UUID) (*dto.Wallet, error) {
	wallet, err := w.persistenceQueries.DeleteWallet(ctx, db.DeleteWalletParams{
		MerchantID: merchantID,
		ID:         walletID,
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "wallet not found")
			w.logger.Error(ctx,
				"wallet not found",
				zap.Error(err),
				zap.String("wallet-id", walletID.String()),
			)

			return nil, err
		}

		err := errors.ErrUnableToUpdate.Wrap(err, "error deleting the wallet")
		w.logger.Error(ctx,
			"unable to delete the wallet",
			zap.Error(err),
			zap.Any("wallet-id", walletID),
			zap.Any("merchant-id", merchantID),
		)

		return nil, err
	}

	return &dto.Wallet{
		ID:          wallet.ID,
		MerchantID:  wallet.MerchantID,
		Name:        wallet.Name,
		Description: wallet.Description.String,
		Type:        constant.WalletType(wallet.Type),
		Status:      constant.Status(wallet.Status),
		CreatedAt:   wallet.CreatedAt,
		UpdatedAt:   wallet.UpdatedAt,
		WalletID:    wallet.WalletID,
	}, nil
}

func (w *wallet) InsertQRMetaData(ctx context.Context,
	param dto.CreateQrCode,
	walletID uuid.UUID) (*dto.QrCode, error) {
	qr, err := w.persistenceQueries.InsertQRMetaData(ctx, param, walletID)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create qr meta data")
		w.logger.Error(ctx, "unable to create qr meta data", zap.String("wallet-id", walletID.String()), zap.Error(err))

		return nil, err
	}

	return &dto.QrCode{
		ID:          qr.ID,
		WalletID:    qr.WalletID,
		Type:        constant.QrCodeType(qr.Type),
		CreatedAt:   qr.CreatedAt,
		UpdatedAt:   qr.UpdatedAt,
		Status:      constant.Status(qr.Status),
		Amount:      qr.Amount.Decimal,
		ExpiresAt:   qr.ExpiresAt.Time,
		Name:        qr.Name.String,
		Description: qr.Description.String,
	}, nil
}
func (w *wallet) GetQRMetaData(ctx context.Context, id uuid.UUID) (*dto.QrCode, error) {
	qr, err := w.persistenceQueries.GetQRMetaData(ctx, id)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "qr meta data not found")
			w.logger.Error(ctx,
				"qr meta data not found",
				zap.Error(err),
				zap.String("qr-id", id.String()),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "Unable to get qr meta data")
		w.logger.Error(ctx, "Error getting qr meta data", zap.Error(err))

		return nil, err
	}

	wallet := dto.Wallet{}
	if qr.Wallet.Bytes != nil {
		if err := json.Unmarshal(qr.Wallet.Bytes, &wallet); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal wallet fields")
			w.logger.Error(ctx,
				"unable to unmarshal wallet fields", zap.Error(err),
				zap.String("payment channels", string(qr.Wallet.Bytes)))

			return nil, err
		}
	}

	return &dto.QrCode{
		ID:          qr.ID,
		WalletID:    qr.WalletID,
		Type:        constant.QrCodeType(qr.Type),
		Wallet:      &wallet,
		CreatedAt:   qr.CreatedAt,
		UpdatedAt:   qr.UpdatedAt,
		Status:      constant.Status(qr.Status),
		Amount:      qr.Amount.Decimal,
		ExpiresAt:   qr.ExpiresAt.Time,
		Name:        qr.Name.String,
		Description: qr.Description.String,
	}, nil
}

func (w *wallet) UpdateQRCode(
	ctx context.Context,
	qrCodeID,
	merchantID uuid.UUID,
	param dto.UpdateQrCode,
) (*dto.QrCode, error) {
	qr, err := w.persistenceQueries.UpdateQRCode(ctx, qrCodeID, merchantID, param)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "qr-code not found")
			w.logger.Error(ctx,
				"qr-code not found",
				zap.Error(err),
				zap.String("qr-code-id", qrCodeID.String()),
			)

			return nil, err
		}

		err := errors.ErrUnableToUpdate.Wrap(err, "error updating the qr-code")
		w.logger.Error(ctx,
			"unable to update the qr-code",
			zap.Error(err),
			zap.Any("qr-code-id", qrCodeID),
			zap.Any("merchant-id", merchantID),
		)

		return nil, err
	}

	return &dto.QrCode{
		ID:          qr.ID,
		WalletID:    qr.WalletID,
		Type:        constant.QrCodeType(qr.Type),
		CreatedAt:   qr.CreatedAt,
		UpdatedAt:   qr.UpdatedAt,
		Status:      constant.Status(qr.Status),
		Amount:      qr.Amount.Decimal,
		ExpiresAt:   qr.ExpiresAt.Time,
		Name:        qr.Name.String,
		Description: qr.Description.String,
	}, nil
}

func (w *wallet) DeleteQRCode(ctx context.Context, merchantID, qrCodeID uuid.UUID) (*dto.QrCode, error) {
	qr, err := w.persistenceQueries.DeleteQrCode(ctx, db.DeleteQrCodeParams{
		MerchantID: merchantID,
		ID:         qrCodeID,
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "qr-code not found")
			w.logger.Error(ctx,
				"qr-code not found",
				zap.Error(err),
				zap.String("qr-code-id", qrCodeID.String()),
			)

			return nil, err
		}

		err := errors.ErrUnableToUpdate.Wrap(err, "error deleting the qr-code")
		w.logger.Error(ctx,
			"unable to delete the qr-code",
			zap.Error(err),
			zap.Any("qr-code-id", qrCodeID),
			zap.Any("merchant-id", merchantID),
		)

		return nil, err
	}

	return &dto.QrCode{
		ID:          qr.ID,
		WalletID:    qr.WalletID,
		Type:        constant.QrCodeType(qr.Type),
		CreatedAt:   qr.CreatedAt,
		UpdatedAt:   qr.UpdatedAt,
		Status:      constant.Status(qr.Status),
		Amount:      qr.Amount.Decimal,
		ExpiresAt:   qr.ExpiresAt.Time,
		Name:        qr.Name.String,
		Description: qr.Description.String,
	}, nil
}

func (w *wallet) ValidateDiscountRedemption(ctx context.Context,
	req dto.ValidateDiscountRedemption,
	discountID,
	merchantID uuid.UUID) (bool, error) {
	if _, err := w.persistenceQueries.ValidateDiscountRedemption(ctx, db.ValidateDiscountRedemptionParams{
		DiscountID:  discountID,
		Amount:      req.Amount,
		PhoneNumber: req.PhoneNumber,
		MerchantID:  merchantID,
	}); err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err,
				"Discount may not be applicable due to expiration or reaching maximum usage")
			w.logger.Error(ctx,
				"Discount may not be applicable due to expiration or reaching maximum usage",
				zap.Error(err),
				zap.String("discount-id", discountID.String()))

			return false, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to check discount usage")
		w.logger.Error(ctx,
			"unable to check discount usage",
			zap.String("discount-id", discountID.String()),
			zap.Error(err))

		return false, err
	}

	return true, nil
}

func (w *wallet) TransferBalance(ctx context.Context,
	fromMerchantID uuid.UUID,
	param dto.WalletTransfer) (*dto.WalletTransfer, error) {
	transfer, err := w.persistenceQueries.CreateWalletTransfer(ctx, db.CreateWalletTransferParams{
		FromMerchantID:       fromMerchantID,
		ToMerchantID:         param.ToMerchantID,
		Amount:               param.Amount,
		AmountType:           db.AmountType(param.AmountType),
		Description:          sql.StringOrNull(param.Description),
		ActualTransferAmount: param.ActualTransferAmount,
		ReferenceKey:         param.ReferenceKey,
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create wallet transfer record")
		w.logger.Error(ctx, "unable to create wallet transfer record", zap.Error(err))

		return nil, err
	}

	return &dto.WalletTransfer{
		ID:                   transfer.ID,
		FromMerchantID:       transfer.FromMerchantID,
		ToMerchantID:         transfer.ToMerchantID,
		Amount:               transfer.Amount,
		AmountType:           constant.AmountType(transfer.AmountType),
		Description:          transfer.Description.String,
		ActualTransferAmount: transfer.ActualTransferAmount,
		Status:               constant.Status(transfer.Status),
		CreatedAt:            transfer.CreatedAt,
		UpdatedAt:            transfer.UpdatedAt,
		ReferenceKey:         transfer.ReferenceKey,
	}, nil
}

func (w *wallet) UpdateWalletTransfer(ctx context.Context, param dto.WalletTransfer) (*dto.WalletTransfer, error) {
	transfer, err := w.persistenceQueries.UpdateWalletTransfer(ctx, db.UpdateWalletTransferParams{
		ID:            param.ID,
		Status:        db.NullStatus{Status: db.Status(param.Status), Valid: param.Status != constant.Status("")},
		TransactionID: sql.UUIDOrNull(param.TransactionID),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "transfer request not found")
			w.logger.Error(ctx,
				"transfer request not found",
				zap.Error(err),
				zap.String("request-id", param.ID.String()),
			)

			return nil, err
		}

		err := errors.ErrUnableToUpdate.Wrap(err, "error updating the transfer request")
		w.logger.Error(ctx, "unable to update the transfer request", zap.Error(err), zap.Any("request-id", param))

		return nil, err
	}

	return &dto.WalletTransfer{
		ID:                   transfer.ID,
		FromMerchantID:       transfer.FromMerchantID,
		ToMerchantID:         transfer.ToMerchantID,
		Amount:               transfer.Amount,
		AmountType:           constant.AmountType(transfer.AmountType),
		Description:          transfer.Description.String,
		ActualTransferAmount: transfer.ActualTransferAmount,
		Status:               constant.Status(transfer.Status),
		CreatedAt:            transfer.CreatedAt,
		UpdatedAt:            transfer.UpdatedAt,
		TransactionID:        transfer.TransactionID.UUID,
		ReferenceKey:         transfer.ReferenceKey,
	}, nil
}

// GetQRCodePaymentChannels retrieves payment channels for a QR code
func (w *wallet) GetQRCodePaymentChannels(ctx context.Context, qrCodeID uuid.UUID) ([]dto.PaymentMethod, error) {
	paymentMethods, err := w.persistenceQueries.GetQRCodePaymentChannels(ctx, qrCodeID)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "Unable to get QR code payment channels")
		w.logger.Error(ctx, "Error getting QR code payment channels", zap.Error(err))

		return nil, err
	}

	pms := make([]dto.PaymentMethod, len(paymentMethods))
	for i, pm := range paymentMethods {
		pms[i] = dto.PaymentMethod{
			ID:                       pm.ID,
			Label:                    pm.Label,
			Name:                     constant.PaymentProvider(pm.Name),
			Logo:                     pm.Logo,
			Status:                   constant.Status(pm.Status),
			WebSupport:               constant.StatusBool(pm.WebSupport),
			BillSupport:              constant.StatusBool(pm.BillSupport),
			RecurringSupport:         constant.StatusBool(pm.RecurringSupport),
			PayoutSupport:            constant.StatusBool(pm.PayoutSupport),
			RequirePaymentInitiation: constant.StatusBool(pm.RequirePaymentInitiation),
			RequireAccount:           constant.StatusBool(pm.RequireAccount),
			CreatedAt:                pm.CreatedAt,
			UpdatedAt:                pm.UpdatedAt,
		}
	}

	return pms, nil
}

// QR Payment Token management methods
func (w *wallet) CreateQRPaymentToken(
	ctx context.Context,
	param dto.CreateQRPaymentToken,
) (*dto.QrPaymentToken, error) {
	tokenRecord, err := w.persistenceQueries.CreateQRPaymentToken(ctx, db.CreateQRPaymentTokenParams(param))
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create QR payment token")
		w.logger.Error(ctx, "unable to create QR payment token", zap.Error(err))

		return nil, err
	}

	return &dto.QrPaymentToken{
		ID:        tokenRecord.ID,
		QrCodeID:  tokenRecord.QrCodeID,
		TokenHash: tokenRecord.TokenHash,
		CreatedAt: tokenRecord.CreatedAt,
		Jti:       tokenRecord.Jti,
		ExpiresAt: tokenRecord.ExpiresAt,
		UsedAt:    tokenRecord.UsedAt.Time,
		IsUsed:    tokenRecord.IsUsed,
		UpdatedAt: tokenRecord.UpdatedAt,
	}, nil
}

func (w *wallet) ValidateQRPaymentToken(ctx context.Context, tokenHash string) (*dto.QrPaymentToken, error) {
	tokenRecord, err := w.persistenceQueries.ValidateQRPaymentToken(ctx, tokenHash)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err = errors.ErrNoRecordFound.Wrap(err, "invalid or expired token")
			w.logger.Error(ctx, "invalid or expired token", zap.Error(err))

			return nil, err
		}

		err := errors.ErrUnableToGet.Wrap(err, "unable to validate token")
		w.logger.Error(ctx, "unable to validate token", zap.Error(err))

		return nil, err
	}

	return &dto.QrPaymentToken{
		ID:        tokenRecord.ID,
		QrCodeID:  tokenRecord.QrCodeID,
		TokenHash: tokenRecord.TokenHash,
		CreatedAt: tokenRecord.CreatedAt,
		Jti:       tokenRecord.Jti,
		ExpiresAt: tokenRecord.ExpiresAt,
		UsedAt:    tokenRecord.UsedAt.Time,
		IsUsed:    tokenRecord.IsUsed,
		UpdatedAt: tokenRecord.UpdatedAt,
	}, nil
}

func (w *wallet) MarkQRPaymentTokenAsUsed(ctx context.Context, tokenHash string) (*dto.QrPaymentToken, error) {
	tokenRecord, err := w.persistenceQueries.MarkQRPaymentTokenAsUsed(ctx, tokenHash)
	if err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to mark token as used")
		w.logger.Error(ctx, "unable to mark token as used", zap.Error(err))

		return nil, err
	}

	return &dto.QrPaymentToken{
		ID:        tokenRecord.ID,
		QrCodeID:  tokenRecord.QrCodeID,
		TokenHash: tokenRecord.TokenHash,
		CreatedAt: tokenRecord.CreatedAt,
		Jti:       tokenRecord.Jti,
		ExpiresAt: tokenRecord.ExpiresAt,
		UsedAt:    tokenRecord.UsedAt.Time,
		IsUsed:    tokenRecord.IsUsed,
		UpdatedAt: tokenRecord.UpdatedAt,
	}, nil
}
