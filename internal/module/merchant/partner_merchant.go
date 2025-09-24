package merchant

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (m merchant) CreatePartnerMerchant(ctx context.Context,
	req dto.CreatePartnerMerchantParams, merchantID string,
	domain constant.Domain) (
	*dto.PartnerMerchant, error) {
	var err error

	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
		m.logger.Error(ctx, "invalid merchant id", zap.Error(err),
			zap.String("merchant_id", merchantID))

		return nil, err
	}

	pMerchant := dto.CreatePartnerMerchant{
		ThirdPartyID:         req.ThirdPartyID,
		PartnerID:            req.PartnerID,
		AmountType:           req.AmountType,
		Amount:               req.Amount,
		PaymentDelayInterval: req.PaymentDelayInterval,
		ParentID:             mID,
	}
	if err := pMerchant.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid partner merchant data")
		m.logger.Error(ctx, "invalid partner merchant data", zap.Error(err),
			zap.String("partner_id", pMerchant.PartnerID.String()),
			zap.String("third_party_id", pMerchant.ThirdPartyID),
			zap.String("parent_id", merchantID))

		return nil, err
	}

	var exists bool

	invite := req.PartnerID == uuid.Nil
	if invite {
		if err = req.Validate(); err != nil {
			err = errors.ErrInvalidUserInput.Wrap(err, "admin phone number is required")
			m.logger.Error(ctx, "admin phone number is required", zap.Error(err))

			return nil, err
		}
		// check if merchant exists by license number
		exists, err = m.merchantPersistence.CheckIFExist(ctx,
			dto.CheckMerchantByTINOrLicenseExists{
				TINNumber: req.TINNumber,
			})
		if err != nil {
			return nil, err
		}
	}

	if invite && exists {
		merchantExisted, err := m.merchantPersistence.GetMerchantByTinNumber(ctx, req.TINNumber, mID)
		if err != nil {
			return nil, err
		}

		pMerchant.PartnerID = merchantExisted.ID
		invite = false
	} else if invite && !exists {
		// create the partner merchant as independent merchant including creating the merchant accounts
		merchant, err := m.CreateMerchant(ctx, dto.Merchant{
			Name:         req.Name,
			Email:        req.Email,
			PhoneNumber:  req.PhoneNumber,
			Address:      req.Address,
			MerchantName: req.MerchantName,
			TINNumber:    req.TINNumber,
		}, domain)
		if err != nil {
			return nil, err
		}

		pMerchant.PartnerID = merchant.ID
	}

	if pMerchant.PartnerID == uuid.Nil {
		err := errors.ErrInternalServerError.New("failed to get partner id")
		m.logger.Error(ctx, "failed to get partner id",
			zap.String("partner id", pMerchant.PartnerID.String()),
			zap.Error(err))

		return nil, err
	}

	pmerchant, err := m.merchantPersistence.CreatePartnerMerchant(ctx, pMerchant)
	if err != nil {
		return nil, err
	}

	if invite {
		msg := dto.Message{
			To: req.AdminPhoneNumber,
			Body: fmt.Sprintf(
				"%s %s",
				m.partnerMerchantConfigs.MessageTemplate,
				m.partnerMerchantConfigs.AdminInvitationURL,
			),
			SmsType: "Unicode",
		}
		if err := m.sms.Send(ctx, msg); err != nil {
			err := errors.ErrInternalServerError.Wrap(err, "failed to send partner merchant admin invitation SMS")
			m.logger.Error(ctx, "failed to send partner merchant admin invitation SMS",
				zap.String("phone", req.AdminPhoneNumber),
				zap.Error(err))

			return nil, err
		}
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

	// Validate that the merchant exists and is active before approving partnership
	partnerMerchant, err := m.merchantPersistence.GetMerchantByID(ctx, partnerID)
	if err != nil {
		m.logger.Error(ctx, "partner merchant not found",
			zap.String("partner-id", partnerID.String()),
			zap.Error(err))

		return err
	}

	// Additional compliance check: ensure partner merchant is active and compliant
	if partnerMerchant.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("partner merchant is not active")

		m.logger.Error(ctx, "attempted to approve partnership with inactive merchant",
			zap.String("partner-id", partnerID.String()),
			zap.String("status", string(partnerMerchant.Status)))

		return err
	}

	partnership, err := m.merchantPersistence.GetPartnershipByIDAndPartnerID(ctx, id, partnerID)
	if err != nil {
		return err
	}

	if partnership.IsApproved == constant.StatusBoolYes {
		err := errors.ErrAlreadyExist.New("partnership already approved by partner")
		m.logger.Info(ctx, "partnership already approved by partner", zap.Error(err))

		return err
	}

	// Enhanced logging for audit trail
	m.logger.Info(ctx, "approving partnership",
		zap.String("partnership-id", partnershipID),
		zap.String("partner-id", partnerID.String()),
		zap.String("parent-id", partnership.ParentID.String()))

	err = m.merchantPersistence.UpdateIsApproved(ctx, constant.StatusBoolYes, id)
	if err != nil {
		return err
	}

	return nil
}
