package wallet

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (w *wallet) CreateTopupPaymentIntent(ctx context.Context,
	param dto.InitDeposit) (*dto.Deposit, error) {
	extra, err := json.Marshal(param.Extra)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error marshalling column extra")
		w.logger.Error(ctx, "error marshalling column extra", zap.Error(err))

		return nil, err
	}

	payment, err := w.persistenceQueries.CreateTopupPaymentIntent(ctx, db.CreateTopupPaymentIntentParams{
		ThirdPartyPaymentID: sql.StringOrNull(param.ThirdPartyPaymentID),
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
		ThirdPartyPaymentID: payment.ThirdPartyPaymentID.String,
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

func (w *wallet) UpdateTopupPaymentIntent(ctx context.Context,
	param dto.UpdateTopupPaymentIntent) (*dto.Deposit, error) {
	extra, err := json.Marshal(param.Extra)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error marshalling column extra")
		w.logger.Error(ctx, "error marshalling column extra", zap.Error(err))

		return nil, err
	}

	payment, err := w.persistenceQueries.UpdateTopupPaymentIntent(ctx, db.UpdateTopupPaymentIntentParams{
		ID:     param.ID,
		Amount: sql.DecimalOrNull(param.Amount),
		PaymentReason: db.NullPaymentReason{
			PaymentReason: db.PaymentReason(param.PaymentReason),
			Valid:         param.PaymentReason != "",
		},
		Status: db.NullPaymentStatus{
			PaymentStatus: db.PaymentStatus(param.Status),
			Valid:         param.Status != constant.Status(""),
		},
		Extra:               utils.MapJSONOrNull(extra),
		ThirdPartyPaymentID: sql.StringOrNull(param.ThirdPartyPaymentID),
		ReasonFailed:        sql.StringOrNull(param.ReasonFailed),
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to update topup payment intent")
		w.logger.Error(ctx, "unable to update topup payment intent",
			zap.String("topup-payment-intent-id", param.ID.String()),
			zap.Error(err))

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
		ThirdPartyPaymentID: payment.ThirdPartyPaymentID.String,
		Amount:              payment.Amount,
		CurrencyID:          payment.CurrencyID,
		Status:              constant.Status(payment.Status),
		PaymentReason:       constant.PaymentReason(payment.PaymentReason),
		Extra:               extraMap,
		ReturnURL:           payment.ReturnUrl,
		ReasonFailed:        payment.ReasonFailed.String,
		CreatedAt:           payment.CreatedAt,
		UpdatedAt:           payment.UpdatedAt,
	}, nil
}

func (w *wallet) CheckTopupPaymentIntentExists(ctx context.Context, id uuid.UUID) (bool, error) {
	exists, err := w.persistenceQueries.CheckTopupPaymentIntentExists(ctx, id)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "failed to query top-up payment intent with ID: %s", id)
		w.logger.Error(ctx, "database error while checking top-up payment intent existence",
			zap.String("topup_payment_intent_id", id.String()),
			zap.Error(err))

		return false, err
	}

	return exists, nil
}

func (w *wallet) GetTopupPaymentIntentByID(ctx context.Context, id uuid.UUID) (*dto.Deposit, error) {
	payment, err := w.persistenceQueries.GetTopupPaymentIntentByID(ctx, id)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "failed to retrieve top-up payment intent (id: %s)", id)
		w.logger.Error(ctx, "database error while retrieving top-up payment intent",
			zap.String("topup_payment_intent_id", id.String()),
			zap.Error(err))

		return nil, err
	}

	extraMap := make(map[string]any)
	if payment.Extra.Bytes != nil {
		if err := json.Unmarshal(payment.Extra.Bytes, &extraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "failed to parse 'extra' JSON field for top-up intent (id: %s)", id)
			w.logger.Error(ctx, "JSON unmarshal error on 'extra' field of top-up payment intent",
				zap.String("topup_payment_intent_id", id.String()),
				zap.ByteString("raw_extra", payment.Extra.Bytes),
				zap.Error(err))

			return nil, err
		}
	}

	return &dto.Deposit{
		ID:                  payment.ID,
		UserID:              payment.UserID,
		ThirdPartyPaymentID: payment.ThirdPartyPaymentID.String,
		Amount:              payment.Amount,
		CurrencyID:          payment.CurrencyID,
		Status:              constant.Status(payment.Status),
		PaymentReason:       constant.PaymentReason(payment.PaymentReason),
		Extra:               extraMap,
		ReturnURL:           payment.ReturnUrl,
		ReasonFailed:        payment.ReasonFailed.String,
		CreatedAt:           payment.CreatedAt,
		UpdatedAt:           payment.UpdatedAt,
	}, nil
}
