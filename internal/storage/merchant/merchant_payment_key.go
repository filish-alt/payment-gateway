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

func (m *merchantPersistence) GetMerchantPaymentKeyByMerchantID(ctx context.Context, merchantID, paymentID uuid.UUID) (
	*dto.MerchantPaymentKey, error) {
	merchantKey, err := m.persistenceQueries.GetMerchantPaymentKeyByMerchantPaymentID(ctx,
		db.GetMerchantPaymentKeyByMerchantPaymentIDParams{
			MerchantID:      merchantID,
			PaymentMethodID: paymentID,
		})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "merchant-key not found")
			m.logger.Error(ctx,
				"merchant-key not found",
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
		ID:              merchantKey.ID,
		TokenID:         merchantKey.TokenID,
		ClientID:        merchantKey.ClientID,
		PaymentMethodID: merchantKey.PaymentMethodID,
		Status:          constant.Status(merchantKey.Status),
		CreatedAt:       merchantKey.CreatedAt,
		Merchant: dto.Merchant{
			ID:                merchantKey.MerchantID,
			Name:              merchantKey.MerchantName,
			Email:             merchantKey.MerchantEmail,
			PhoneNumber:       merchantKey.MerchantPhoneNumber,
			Address:           merchantKey.MerchantAddress,
			MerchantName:      merchantKey.MerchantMerchantName.String,
			Logo:              merchantKey.MerchantLogo.String,
			ReturnURL:         merchantKey.MerchantReturnUrl.String,
			CreatedAt:         merchantKey.MerchantCreatedAt,
			Status:            constant.Status(merchantKey.MerchantStatus),
			Recurring:         constant.StatusBool(merchantKey.MerchantRecurring.String),
			CallbackURL:       merchantKey.MerchantCallbackUrl.String,
			ServiceFee:        merchantKey.MerchantServiceFee.Decimal,
			UpdatedAt:         merchantKey.MerchantUpdatedAt,
			PaymentMethodList: merchantKey.PaymentMethodList,
			MerchantCode:      merchantKey.MerchantCode.String,
		},
	}, nil
}
func (m *merchantPersistence) CreateMerchantPaymentKey(ctx context.Context, req dto.CreateMerchantPaymentKeyParams) (
	*dto.MerchantPaymentKey, error) {
	merchantKey, err := m.persistenceQueries.GenerateMerchantPaymentKey(ctx, req)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "Unable to create merchant key")
		m.logger.Error(ctx, "Error creating merchant key", zap.Error(err))

		return nil, err
	}

	return merchantKey, nil
}
func (m merchantPersistence) InActiveMerchantPaymentKey(ctx context.Context,
	merchantID, paymentMethodID uuid.UUID) error {
	err := m.persistenceQueries.InActiveMerchantPaymentKey(ctx,
		db.InActiveMerchantPaymentKeyParams{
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
