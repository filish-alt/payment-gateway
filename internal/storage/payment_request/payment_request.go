package paymentrequest

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	sqlutil "dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type paymentRequestRepo struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func Init(persistenceQueries persistencedb.PersistenceDB, logger logit.Logger) storage.PaymentRequest {
	return &paymentRequestRepo{
		persistenceQueries: persistenceQueries,
		logger:             logger,
	}
}

// CreatePaymentRequest creates a new payment request
func (r *paymentRequestRepo) CreatePaymentRequest(
	ctx context.Context,
	param dto.CreatePaymentRequest,
	requesterID string,
) (*dto.PaymentRequest, error) {
	dbRequest, err := r.persistenceQueries.CreatePaymentRequest(ctx, db.CreatePaymentRequestParams{
		RequesterID: requesterID,
		PayerID:     param.PayerID,
		Amount:      param.Amount,
		CurrencyID:  param.CurrencyID,
		Note:        param.Note,
		ExpiresAt:   sqlutil.TimeOrNullpntr(param.ExpiresAt),
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create payment request")
		r.logger.Error(ctx, "unable to create payment request", zap.Error(err))

		return nil, err
	}

	return r.mapDBToDTO(&dbRequest), nil
}

// GetPaymentRequestByID retrieves a payment request by ID
func (r *paymentRequestRepo) GetPaymentRequestByID(
	ctx context.Context,
	id uuid.UUID,
) (*dto.PaymentRequest, error) {
	dbRequest, err := r.persistenceQueries.GetPaymentRequestByID(ctx, id)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "payment request not found")
			r.logger.Error(ctx, "payment request not found", zap.Error(err), zap.String("request-id", id.String()))

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get payment request")
		r.logger.Error(ctx, "unable to get payment request", zap.Error(err))

		return nil, err
	}

	return r.mapDBToDTO(&dbRequest), nil
}

// AcceptPaymentRequest accepts a payment request and creates/links a payment intent
func (r *paymentRequestRepo) AcceptPaymentRequest(
	ctx context.Context,
	id uuid.UUID,
) (*dto.PaymentRequest, error) {
	// Accept the payment request
	dbRequest, err := r.persistenceQueries.AcceptPaymentRequest(ctx, id)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "payment request not found or cannot be accepted")
			r.logger.Error(ctx,
				"payment request not found or cannot be accepted", zap.Error(err), zap.String("request-id", id.String()))

			return nil, err
		}

		err = errors.ErrUnableToUpdate.Wrap(err, "unable to accept payment request")
		r.logger.Error(ctx, "unable to accept payment request", zap.Error(err))

		return nil, err
	}

	return r.mapDBToDTO(&dbRequest), nil
}

// DeclinePaymentRequest declines a payment request
func (r *paymentRequestRepo) DeclinePaymentRequest(
	ctx context.Context,
	id uuid.UUID,
	reason string,
) (*dto.PaymentRequest, error) {
	dbRequest, err := r.persistenceQueries.DeclinePaymentRequest(ctx, db.DeclinePaymentRequestParams{
		ID:            id,
		DeclineReason: sqlutil.StringOrNull(reason),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "payment request not found or cannot be declined")
			r.logger.Error(ctx,
				"payment request not found or cannot be declined",
				zap.Error(err),
				zap.String("request-id", id.String()))

			return nil, err
		}

		err = errors.ErrUnableToUpdate.Wrap(err, "unable to decline payment request")
		r.logger.Error(ctx, "unable to decline payment request", zap.Error(err))

		return nil, err
	}

	return r.mapDBToDTO(&dbRequest), nil
}

// CancelPaymentRequest cancels a payment request
func (r *paymentRequestRepo) CancelPaymentRequest(
	ctx context.Context,
	id uuid.UUID,
	reason string,
) (*dto.PaymentRequest, error) {
	dbRequest, err := r.persistenceQueries.CancelPaymentRequest(ctx, db.CancelPaymentRequestParams{
		ID:           id,
		CancelReason: sqlutil.StringOrNull(reason),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "payment request not found or cannot be canceled")
			r.logger.Error(ctx,
				"payment request not found or cannot be canceled", zap.Error(err), zap.String("request-id", id.String()))

			return nil, err
		}

		err = errors.ErrUnableToUpdate.Wrap(err, "unable to cancel payment request")
		r.logger.Error(ctx, "unable to cancel payment request", zap.Error(err))

		return nil, err
	}

	return r.mapDBToDTO(&dbRequest), nil
}

// UpdatePaymentRequestStatus updates the status of a payment request
func (r *paymentRequestRepo) UpdatePaymentRequestStatus(
	ctx context.Context,
	id uuid.UUID,
	status dto.PaymentRequestStatus,
) (*dto.PaymentRequest, error) {
	dbRequest, err := r.persistenceQueries.UpdatePaymentRequestStatus(ctx, db.UpdatePaymentRequestStatusParams{
		ID:     id,
		Status: db.PaymentRequestStatusEnum(status),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "payment request not found")
			r.logger.Error(ctx, "payment request not found", zap.Error(err), zap.String("request-id", id.String()))

			return nil, err
		}

		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update payment request status")
		r.logger.Error(ctx, "unable to update payment request status", zap.Error(err))

		return nil, err
	}

	return r.mapDBToDTO(&dbRequest), nil
}

func (r *paymentRequestRepo) DeletePaymentRequest(ctx context.Context, id uuid.UUID) error {
	_, err := r.persistenceQueries.SoftDeletePaymentRequest(ctx, id)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "payment request not found")
			r.logger.Error(ctx, "payment request not found", zap.Error(err), zap.String("request-id", id.String()))

			return err
		}

		err = errors.ErrUnableToUpdate.Wrap(err, "unable to delete payment request")
		r.logger.Error(ctx, "unable to delete payment request", zap.Error(err))

		return err
	}

	return nil
}

func (r *paymentRequestRepo) ListPaymentRequests(
	ctx context.Context,
	userID string,
	param pagewave.FilterParams,
) ([]dto.PaymentRequest, *response.MetaData, error) {
	rows, metadata, err := r.persistenceQueries.ListUserPaymentRequestsWithFilter(ctx, userID, param)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get user P2P transfers")
		r.logger.Error(ctx, "unable to get user P2P transfers", zap.Error(err))

		return nil, nil, err
	}

	result := make([]dto.PaymentRequest, 0, len(rows))

	for _, row := range rows {
		paymentRequest, err := r.convertUserPaymentRequestRowToDTO(ctx, row)
		if err != nil {
			return nil, nil, err
		}

		result = append(result, *paymentRequest)
	}

	return result, metadata, nil
}

// convertUserPaymentRequestRowToDTO converts persistence row to DTO for the new method
func (r *paymentRequestRepo) convertUserPaymentRequestRowToDTO(
	ctx context.Context,
	row persistencedb.UserPaymentRequestRow,
) (*dto.PaymentRequest, error) {
	// Unmarshal user JSON data
	var requesterUser, payerUser dto.UserInfo

	if row.RequesterUser.Bytes != nil {
		if err := json.Unmarshal(row.RequesterUser.Bytes, &requesterUser); err != nil {
			r.logger.Error(ctx, "failed to unmarshal requester user", zap.Error(err))
			return nil, errors.ErrInternalServerError.Wrap(err, "failed to unmarshal requester user")
		}
	}

	if row.PayerUser.Bytes != nil {
		if err := json.Unmarshal(row.PayerUser.Bytes, &payerUser); err != nil {
			r.logger.Error(ctx, "failed to unmarshal from user", zap.Error(err))
			return nil, errors.ErrInternalServerError.Wrap(err, "failed to unmarshal from user")
		}
	}

	// Unmarshal currency JSON data
	var currency dto.Currency
	if row.Currency.Bytes != nil {
		if err := json.Unmarshal(row.Currency.Bytes, &currency); err != nil {
			r.logger.Error(ctx, "failed to unmarshal currency", zap.Error(err))
			return nil, errors.ErrInternalServerError.Wrap(err, "failed to unmarshal currency")
		}
	}

	return &dto.PaymentRequest{
		ID:            row.ID,
		RequesterID:   row.RequesterID.String,
		PayerID:       row.PayerID.String,
		Amount:        row.Amount,
		CurrencyID:    row.CurrencyID,
		Note:          row.Note,
		Status:        dto.PaymentRequestStatus(row.Status.String),
		DeclineReason: row.DeclineReason.String,
		CancelReason:  row.CancelReason.String,
		CreatedAt:     row.CreatedAt,
		UpdatedAt:     row.UpdatedAt,
		ExpiresAt:     &row.ExpiresAt.Time,
		Requester:     &requesterUser,
		Payer:         &payerUser,
		Currency:      &currency,
	}, nil
}

// Helper method to map database model to DTO
func (r *paymentRequestRepo) mapDBToDTO(dbReq *db.PaymentRequest) *dto.PaymentRequest {
	return &dto.PaymentRequest{
		ID:            dbReq.ID,
		RequesterID:   dbReq.RequesterID,
		PayerID:       dbReq.PayerID,
		Amount:        dbReq.Amount,
		CurrencyID:    dbReq.CurrencyID,
		Note:          dbReq.Note,
		Status:        dto.PaymentRequestStatus(dbReq.Status),
		CreatedAt:     dbReq.CreatedAt,
		UpdatedAt:     dbReq.UpdatedAt,
		ExpiresAt:     &dbReq.ExpiresAt.Time,
		DeclineReason: dbReq.DeclineReason.String,
		CancelReason:  dbReq.CancelReason.String,
	}
}
