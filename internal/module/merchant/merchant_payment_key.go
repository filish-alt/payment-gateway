package merchant

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (m *merchant) GenerateMerchantPaymentKey(ctx context.Context,
	merchantID, paymentMethodID string) (*dto.MerchantPaymentKey, error) {
	ID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")
		m.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))
		return nil, err
	}
	pID, err := uuid.Parse(paymentMethodID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid payment method id")
		m.logger.Error(ctx, "invalid payment method id", zap.String("payment-method-id", merchantID))
		return nil, err
	}
	merchant, err := m.merchantPersistance.GetMerchantByID(ctx, ID)
	if err != nil {
		return nil, err
	}
	clientID := m.pasetoToken.GenerateRandomKey()
	// generate secret key
	secretToken, tokenID, err := m.pasetoToken.CreatePasetoToken(merchant.ID,
		pID, time.Minute*time.Duration(m.tokenKeyconfig.ExpireAt))
	if err != nil {
		return nil, err
	}
	// generate webhook secret

	merchantPaymetnKey, err := m.merchantPersistance.CreateMerchantPaymentKey(ctx,
		dto.CreateMerchantPaymentKeyParams{
			TokenID:         tokenID,
			MerchantID:      ID,
			PaymentMethodID: pID,
			ClientID:        clientID,
		})
	if err != nil {
		return nil, err
	}
	merchant.SecretToken = secretToken
	merchantPaymetnKey.Merchant = *merchant
	merchantPaymetnKey.SecretKey = secretToken
	return merchantPaymetnKey, nil
}
