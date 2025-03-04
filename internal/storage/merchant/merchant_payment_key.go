package merchant

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (m *merchantPersistance) GetMerchantPaymentKeyByMerchantID(ctx context.Context, merchantID, paymentID uuid.UUID) (
	*dto.MerchantPaymentKey, error) {
	merchantkey, err := m.persistenceQueries.GetMerchantPaymentKeyByMerchantPaymentID(ctx,
		db.GetMerchantPaymentKeyByMerchantPaymentIDParams{
			MerchantID:      merchantID,
			PaymentMethodID: paymentID,
		})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "merchant-key is not found")
			m.logger.Error(ctx,
				"merchant-key is not found",
				zap.Error(err),
				zap.String("merchant-id", merchantID.String()),
			)
			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "Unable to get merchant key")
		m.logger.Error(ctx, "Error get merchant key", zap.Error(err))
		return nil, err
	}
	return &dto.MerchantPaymentKey{
		ID:              merchantkey.ID,
		TokenID:         merchantkey.TokenID,
		ClientID:        merchantkey.ClientID,
		PaymentMethodID: merchantkey.PaymentMethodID,
		Status:          constant.Status(merchantkey.Status),
		CreatedAt:       merchantkey.CreatedAt,
		Merchant: dto.Merchant{
			ID:                merchantkey.MerchantID,
			Name:              merchantkey.MerchantName,
			Email:             merchantkey.MerchantEmail,
			PhoneNumber:       merchantkey.MerchantPhoneNumber,
			Address:           merchantkey.MerchantAddress,
			MerchantName:      merchantkey.MerchantName,
			Logo:              merchantkey.MerchantLogo.String,
			ReturnURL:         merchantkey.MerchantReturnUrl.String,
			WalletID:          merchantkey.MerchantWalletID.String,
			CreatedAt:         merchantkey.MerchantCreatedAt,
			Status:            constant.Status(merchantkey.MerchantStatus),
			Recurring:         constant.StatusBool(merchantkey.MerchantRecurring.String),
			CallbackURL:       merchantkey.MerchantCallbackUrl.String,
			ServiceFee:        merchantkey.MerchantServiceFee.Decimal,
			UpdatedAt:         merchantkey.MerchantUpdatedAt,
			PaymentMethodList: merchantkey.PaymentMethodList,
		},
	}, nil
}
func (m *merchantPersistance) CreateMerchantPaymentKey(ctx context.Context, req dto.CreateMerchantPaymentKeyParams) (
	*dto.MerchantPaymentKey, error) {
	merchantkey, err := m.persistenceQueries.CreateMerchantPaymentKey(ctx, db.CreateMerchantPaymentKeyParams{
		MerchantID:      req.MerchantID,
		TokenID:         req.TokenID,
		ClientID:        req.ClientID,
		PaymentMethodID: req.PaymentMethodID,
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "Unable to create merchant key")
		m.logger.Error(ctx, "Error creating merchant key", zap.Error(err))
		return nil, err
	}
	return &dto.MerchantPaymentKey{
		ID:              merchantkey.ID,
		TokenID:         merchantkey.TokenID,
		PaymentMethodID: merchantkey.PaymentMethodID,
		ClientID:        merchantkey.ClientID,
		Merchant:        dto.Merchant{ID: merchantkey.MerchantID},
		Status:          constant.Status(merchantkey.Status),
		CreatedAt:       merchantkey.CreatedAt,
	}, nil
}
func (m merchantPersistance) InActiveMerchantPaymentkey(ctx context.Context,
	merchantID, paymentMethodID uuid.UUID) error {
	err := m.persistenceQueries.InActiveMerchantPaymentkey(ctx,
		db.InActiveMerchantPaymentkeyParams{
			MerchantID:      merchantID,
			PaymentMethodID: paymentMethodID,
		})
	if err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err,
			"error updating the merchant key")
		m.logger.Error(ctx,
			"unable to update merchant key",
			zap.Error(err),
			zap.String("token-id", merchantID.String()),
		)
	}
	return err
}
