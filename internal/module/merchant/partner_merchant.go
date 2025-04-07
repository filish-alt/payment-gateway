package merchant

import (
	"context"
	"paymentgateway/internal/constant"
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
		})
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

func (m *merchant) ApprovePartnership(ctx context.Context, partnershipID, merchantID string) error {
	id, err := uuid.Parse(partnershipID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid partnership id")
		m.logger.Error(ctx, "invalid partnership id", zap.String("partnership-id", partnershipID))
		return err
	}

	partnerID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")
		m.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))
		return err
	}

	partnership, err := m.merchantPersistence.GetPartnershipByIDAndPartnerID(ctx, id, partnerID)
	if err != nil {
		err := errors.ErrUnableToGet.Wrap(err, "unable to get partnership")
		m.logger.Info(ctx, "unable to get partnership", zap.Error(err))
		return err
	}

	if partnership.IsApproved == constant.StatusBoolYes {
		err := errors.ErrAlreadyExist.New("partnership already approved by partner")
		m.logger.Info(ctx, "partnership already approved by partner", zap.Error(err))
		return err
	}

	err = m.merchantPersistence.UpdateIsApproved(ctx, constant.StatusBoolYes, id)
	if err != nil {
		err := errors.ErrUnableToUpdate.Wrap(err, "unable to update approval status")
		m.logger.Info(ctx, "unable to update approval status", zap.Error(err))
		return err
	}

	return nil
}
