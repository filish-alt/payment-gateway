package merchant

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (m merchant) CreatepartenerMerchant(ctx context.Context,
	req dto.CreatePartnerMerchant, merchantID string) (
	*dto.PartnerMerchant, error) {
	var err error
	req.ParentID, err = uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id, it should be type of valid uuid")
		m.logger.Error(ctx, "invalid merchant id", zap.Error(err),
			zap.String("merchant_id", merchantID))
		return nil, err
	}
	if err := req.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid partner merchant data")
		m.logger.Error(ctx, "invalid partner merchant data", zap.Error(err),
			zap.String("partner_id", req.PartnerID.String()),
			zap.String("third_party_id", req.ThirdPartyID),
			zap.String("parent_id", merchantID))
		return nil, err
	}
	pmerchant, err := m.merchantPersistance.CreatePartnerMerchant(ctx, req)
	if err != nil {
		return nil, err
	}
	return pmerchant, nil
}
