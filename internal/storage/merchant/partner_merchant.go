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

func (pm *merchantPersistence) CreatePartnerMerchant(ctx context.Context, req dto.CreatePartnerMerchant) (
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

func (pm *merchantPersistence) UpdateIsApproved(
	ctx context.Context, isApproved constant.StatusBool, id uuid.UUID) error {
	if err := pm.persistenceQueries.UpdateIsApproved(ctx,
		db.UpdateIsApprovedParams{
			IsApproved: db.StatusBool(isApproved),
			ID:         id,
		}); err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update is approved for merchant partnership")
		pm.logger.Error(ctx, "unable to update is approved for merchant partnership", zap.Error(err))

		return err
	}

	return nil
}

func (pm *merchantPersistence) GetPartnershipByIDAndPartnerID(
	ctx context.Context, id, partnerID uuid.UUID) (*dto.PartnerMerchant, error) {
	partnership, err := pm.persistenceQueries.GetPartnershipByIDAndPartnerID(ctx,
		db.GetPartnershipByIDAndPartnerIDParams{
			ID:        id,
			PartnerID: partnerID,
		})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err = errors.ErrNoRecordFound.Wrap(err, "merchant partnership not found")
			pm.logger.Error(ctx, "merchant partnership not found", zap.Error(err))

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get merchant partnership")
		pm.logger.Error(ctx, "unable to get merchant partnership", zap.Error(err))

		return nil, err
	}

	return &dto.PartnerMerchant{
		ID:                   partnership.ID,
		ThirdPartyID:         partnership.ThirdPartyID,
		PartnerID:            partnership.PartnerID,
		ParentID:             partnership.ParentID,
		Status:               constant.Status(partnership.Status),
		AmountType:           constant.AmountType(partnership.AmountType),
		Amount:               partnership.Amount,
		PaymentDelayInterval: partnership.PaymentDelayInterval,
		CreatedAt:            partnership.CreatedAt,
		UpdatedAt:            partnership.UpdatedAt,
		IsApproved:           constant.StatusBool(partnership.IsApproved),
	}, nil
}

func (pm *merchantPersistence) GetPartnerMerchantByPartnerAndParent(
	ctx context.Context, partnerID, parentID uuid.UUID) (*dto.PartnerMerchant, error) {
	partnership, err := pm.persistenceQueries.GetPartnerMerchantByPartnerAndParent(ctx,
		db.GetPartnerMerchantByPartnerAndParentParams{
			PartnerID: partnerID,
			ParentID:  parentID,
		})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err = errors.ErrNoRecordFound.Wrap(err, "merchant partnership not found")
			pm.logger.Error(ctx, "merchant partnership not found",
				zap.String("partner_id", partnerID.String()),
				zap.String("parent_id", parentID.String()),
				zap.Error(err))

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get merchant partnership")
		pm.logger.Error(ctx, "unable to get merchant partnership", zap.Error(err))

		return nil, err
	}

	return &dto.PartnerMerchant{
		ID:                   partnership.ID,
		ThirdPartyID:         partnership.ThirdPartyID,
		PartnerID:            partnership.PartnerID,
		ParentID:             partnership.ParentID,
		Status:               constant.Status(partnership.Status),
		AmountType:           constant.AmountType(partnership.AmountType),
		Amount:               partnership.Amount,
		PaymentDelayInterval: partnership.PaymentDelayInterval,
		CreatedAt:            partnership.CreatedAt,
		UpdatedAt:            partnership.UpdatedAt,
		IsApproved:           constant.StatusBool(partnership.IsApproved),
	}, nil
}
