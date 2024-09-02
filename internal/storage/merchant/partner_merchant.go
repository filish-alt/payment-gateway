package merchant

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"

	"go.uber.org/zap"
)

func (pm *merchantPersistance) CreatePartnerMerchant(ctx context.Context, req dto.CreatePartnerMerchant) (
	*dto.PartnerMerchant, error) {
	pmerchant, err := pm.persistenceQueries.CreatePartnerMerchant(ctx, db.CreatePartnerMerchantParams{
		ThirdPartyID:         req.ThirdPartyID,
		PartnerID:            req.PartnerID,
		ParentID:             req.ParentID,
		AmountType:           db.AmountType(req.AmountType),
		Amount:               req.Amount,
		PaymentDelayInterval: req.PaymentDelayInterval,
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create partner merchant")
		pm.logger.Error(ctx, "unable to create partner merchant", zap.Error(err),
			zap.String("partner_id", req.PartnerID.String()), zap.String("third_party_id",
				req.ThirdPartyID), zap.String("parent_id", req.ParentID.String()))
		return nil, err
	}
	return &dto.PartnerMerchant{
		ID:                   pmerchant.ID,
		ThirdPartyID:         pmerchant.ThirdPartyID,
		PartnerID:            pmerchant.PartnerID,
		ParentID:             pmerchant.ParentID,
		Status:               constant.Status(pmerchant.Status),
		AmountType:           constant.AmountType(pmerchant.AmountType),
		Amount:               pmerchant.Amount,
		PaymentDelayInterval: pmerchant.PaymentDelayInterval,
		CreatedAt:            pmerchant.CreatedAt,
		UpdatedAt:            pmerchant.UpdatedAt,
	}, nil
}
func (pm *merchantPersistance) GetMerchant(req dto.GetPartnerMerchantByPartnerAndParent) (
	*dto.PartnerMerchant, error) {
	return nil, nil
}
