package merchant

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (m merchant) CreatePartnerMerchant(ctx context.Context,
	req dto.CreatePartnerMerchantParams, merchantID string) (
	*dto.PartnerMerchant, error) {
	var err error
	if req.PartnerID == uuid.Nil {
		// create the partner merchant as independent merchant including creating the merchant accounts
		merchant, err := m.CreateMerchant(ctx, dto.Merchant{
			Name:         req.Name,
			Email:        req.Email,
			PhoneNumber:  req.PhoneNumber,
			Address:      req.Address,
			MerchantName: req.MerchantName,
			TINNumber:    req.TINNumber,
		}, true)
		if err != nil {
			return nil, err
		}
		req.PartnerID = merchant.ID
	}

	pMerchant := dto.CreatePartnerMerchant{
		ThirdPartyID:         req.ThirdPartyID,
		PartnerID:            req.PartnerID,
		AmountType:           req.AmountType,
		Amount:               req.Amount,
		PaymentDelayInterval: req.PaymentDelayInterval,
	}
	pMerchant.ParentID, err = uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id, it should be type of valid uuid")
		m.logger.Error(ctx, "invalid merchant id", zap.Error(err),
			zap.String("merchant_id", merchantID))
		return nil, err
	}
	if err := pMerchant.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid partner merchant data")
		m.logger.Error(ctx, "invalid partner merchant data", zap.Error(err),
			zap.String("partner_id", pMerchant.PartnerID.String()),
			zap.String("third_party_id", pMerchant.ThirdPartyID),
			zap.String("parent_id", merchantID))
		return nil, err
	}
	pmerchant, err := m.merchantPersistence.CreatePartnerMerchant(ctx, pMerchant)
	if err != nil {
		return nil, err
	}
	return pmerchant, nil
}
