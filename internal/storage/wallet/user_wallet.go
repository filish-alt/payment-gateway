package wallet

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/utils"

	"go.uber.org/zap"
)

func (w *wallet) CreateTopupPaymentIntent(ctx context.Context, param dto.InitDeposit) (*dto.Deposit, error) {
	extra, err := json.Marshal(param.Extra)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error marshalling column extra")
		w.logger.Error(ctx, "error marshalling column extra", zap.Error(err))

		return nil, err
	}
	payment, err := w.persistenceQueries.CreateTopupPaymentIntent(ctx, db.CreateTopupPaymentIntentParams{
		ThirdPartyPaymentID: param.ThirdPartyPaymentID,
		UserID:              param.UserID,
		Amount:              param.Amount,
		CurrencyID:          param.CurrencyID,
		Status:              db.PaymentStatus(param.Status),
		PaymentReason:       db.PaymentReason(param.PaymentReason),
		Extra:               utils.MapJSONOrNull(extra),
		ReturnUrl:           param.ReturnURL,
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create topup payment intent")
		w.logger.Error(ctx, "unable to create topup payment intent",
			zap.Error(err), zap.String("user_id", param.UserID))

		return nil, err
	}

	extraMap := make(map[string]any)
	if payment.Extra.Bytes != nil {
		if err := json.Unmarshal(payment.Extra.Bytes, &extraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
			w.logger.Error(ctx,
				"unable to unmarshal extra fields", zap.Error(err),
				zap.String("extra", string(payment.Extra.Bytes)))

			return nil, err
		}
	}

	return &dto.Deposit{
		ID:                  payment.ID,
		UserID:              payment.UserID,
		ThirdPartyPaymentID: payment.ThirdPartyPaymentID,
		Amount:              payment.Amount,
		CurrencyID:          payment.CurrencyID,
		Status:              constant.Status(payment.Status),
		PaymentReason:       constant.PaymentReason(payment.PaymentReason),
		Extra:               extraMap,
		ReturnURL:           payment.ReturnUrl,
		CreatedAt:           payment.CreatedAt,
		UpdatedAt:           payment.UpdatedAt,
	}, nil
}
