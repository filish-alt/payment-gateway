package bill_share

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type billShare struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func Init(persistenceQueries persistencedb.PersistenceDB, logger logit.Logger) storage.BillShare {
	return &billShare{
		persistenceQueries: persistenceQueries,
		logger:             logger,
	}
}

// CreateBillShare creates a new bill share with participants
func (b *billShare) CreateBillShare(
	ctx context.Context,
	req dto.CreateBillShare,
	payerID string) (*dto.BillShare, error) {
	tx, err := b.persistenceQueries.Pool.Begin(ctx)
	if err != nil {
		return nil, errors.ErrUnableToCreate.Wrap(err, "error starting transaction")
	}

	defer func() {
		if p := recover(); p != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				b.logger.Error(ctx, "error rolling back transaction", zap.Error(rbErr))
			}

			panic(p) // re-throw panic after Rollback
		} else if err != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				b.logger.Error(ctx, "error rolling back transaction", zap.Error(rbErr))
			}
		}
	}()

	tQ := b.persistenceQueries.WithTx(tx)

	billShare, err := tQ.CreateBillShare(ctx, db.CreateBillShareParams{
		PayerID:         payerID,
		Note:            sql.StringOrNull(req.Note),
		PaymentIntentID: sql.UUIDOrNull(req.PaymentIntentID),
		ShareType:       db.BillShareType(req.ShareType),
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create bill share")
		b.logger.Error(ctx, "unable to create bill share", zap.Error(err))

		return nil, err
	}

	// Create participants
	participants := []dto.BillShareParticipant{}

	for _, participant := range req.Participants {
		dbParticipant, err := tQ.CreateBillShareParticipant(ctx, db.CreateBillShareParticipantParams{
			ShareID: billShare.ID,
			UserID:  participant.UserID,
			Amount:  participant.Amount,
		})
		if err != nil {
			err = errors.ErrUnableToCreate.Wrap(err, "unable to create participant")
			b.logger.Error(ctx, "unable to create participant", zap.Error(err))

			return nil, err
		}

		participants = append(participants, dto.BillShareParticipant{
			ID:        dbParticipant.ID,
			ShareID:   dbParticipant.ShareID,
			UserID:    dbParticipant.UserID,
			Amount:    dbParticipant.Amount,
			Status:    dto.BillShareParticipantStatus(dbParticipant.Status),
			CreatedAt: dbParticipant.CreatedAt,
			UpdatedAt: dbParticipant.UpdatedAt,
		})
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, errors.ErrUnableToCreate.Wrap(err, "error committing transaction")
	}

	return &dto.BillShare{
		ID:              billShare.ID,
		PayerID:         billShare.PayerID,
		Note:            billShare.Note.String,
		ShareType:       dto.BillShareType(billShare.ShareType),
		Status:          dto.BillShareStatus(billShare.Status),
		CreatedAt:       billShare.CreatedAt,
		UpdatedAt:       billShare.UpdatedAt,
		Participants:    participants,
		PaymentIntentID: billShare.PaymentIntentID.UUID,
	}, nil
}

// GetBillShareByID retrieves a bill share with its participants and currency info
func (b *billShare) GetBillShareByID(ctx context.Context, shareID uuid.UUID) (*dto.BillShare, error) {
	billShare, err := b.persistenceQueries.GetBillshareWithParticipants(ctx, shareID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "bill share not found")
			b.logger.Error(ctx, "bill share not found", zap.Error(err), zap.String("share-id", shareID.String()))

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get bill share")
		b.logger.Error(ctx, "unable to get bill share", zap.Error(err))

		return nil, err
	}

	bsp := []dto.BillShareParticipant{}
	if err := json.Unmarshal(billShare.BillShareParticipants.Bytes, &bsp); err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to marshall bill participants")
		b.logger.Error(ctx,
			"unable to marshall bill participants", zap.Error(err),
			zap.String("extra", string(billShare.BillShareParticipants.Bytes)))

		return nil, err
	}

	return &dto.BillShare{
		ID:              billShare.ID,
		PayerID:         billShare.PayerID,
		Note:            billShare.Note.String,
		ShareType:       dto.BillShareType(billShare.ShareType),
		Status:          dto.BillShareStatus(billShare.Status),
		CreatedAt:       billShare.CreatedAt,
		UpdatedAt:       billShare.UpdatedAt,
		PaymentIntentID: billShare.PaymentIntentID.UUID,
		Participants:    bsp,
	}, nil
}

// UpdateBillShare updates bill share details
func (b *billShare) UpdateBillShare(
	ctx context.Context,
	shareID uuid.UUID,
	req dto.UpdateBillShare) (*dto.BillShare, error) {
	params := db.UpdateBillShareParams{
		ID:   shareID,
		Note: sql.StringOrNull(req.Note),
		Status: db.NullBillShareStatus{
			BillShareStatus: db.BillShareStatus(req.Status),
			Valid:           req.Status != dto.BillShareStatus(""),
		},
	}

	updatedShare, err := b.persistenceQueries.UpdateBillShare(ctx, params)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "bill share not found")
			b.logger.Error(ctx, "bill share not found", zap.Error(err), zap.String("share-id", shareID.String()))

			return nil, err
		}

		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update bill share")
		b.logger.Error(ctx, "unable to update bill share", zap.Error(err))

		return nil, err
	}

	// Convert to DTO and return
	return b.GetBillShareByID(ctx, updatedShare.ID)
}

// DeleteBillShare soft deletes a bill share
func (b *billShare) DeleteBillShare(ctx context.Context, shareID uuid.UUID) error {
	_, err := b.persistenceQueries.DeleteBillShare(ctx, shareID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "bill share not found")
			b.logger.Error(ctx, "bill share not found", zap.Error(err), zap.String("share-id", shareID.String()))

			return err
		}

		err = errors.ErrUnableToUpdate.Wrap(err, "unable to delete bill share")
		b.logger.Error(ctx, "unable to delete bill share", zap.Error(err))

		return err
	}

	return nil
}

// UpdateBillShareParticipantStatus updates participant status and payment info
func (b *billShare) UpdateBillShareParticipantStatus(
	ctx context.Context,
	participantID uuid.UUID,
	param dto.UpdateBillShareParticipant,
) (*dto.BillShareParticipant, error) {
	params := db.UpdateBillShareParticipantStatusParams{
		ID:     participantID,
		Status: db.BillShareParticipantStatus(param.Status),
		Reason: sql.StringOrNull(param.Reason),
	}

	updatedParticipant, err := b.persistenceQueries.UpdateBillShareParticipantStatus(ctx, params)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "participant not found")
			b.logger.Error(ctx, "participant not found", zap.Error(err), zap.String("participant-id", participantID.String()))

			return nil, err
		}

		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update participant status")
		b.logger.Error(ctx, "unable to update participant status", zap.Error(err))

		return nil, err
	}

	return &dto.BillShareParticipant{
		ID:        updatedParticipant.ID,
		ShareID:   updatedParticipant.ShareID,
		UserID:    updatedParticipant.UserID,
		Amount:    updatedParticipant.Amount,
		Status:    dto.BillShareParticipantStatus(updatedParticipant.Status),
		CreatedAt: updatedParticipant.CreatedAt,
		UpdatedAt: updatedParticipant.UpdatedAt,
		PaidAt:    &updatedParticipant.PaidAt.Time,
	}, nil
}

// CheckBillShareCompletion checks if bill share is complete and can be marked as completed
func (b *billShare) CheckBillShareCompletion(ctx context.Context, shareID uuid.UUID) (bool, error) {
	completion, err := b.persistenceQueries.CheckBillShareCompletion(ctx, shareID)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to check bill share completion")
		b.logger.Error(ctx, "unable to check bill share completion", zap.Error(err))

		return false, err
	}

	// A bill share is complete when all participants have completed payment
	isComplete := completion.TotalParticipants > 0 && completion.CompletedParticipants == completion.TotalParticipants

	return isComplete, nil
}

func (b *billShare) GetBillShareWithParticipant(
	ctx context.Context,
	shareID uuid.UUID,
	userID string,
) (*dto.BillShare, *dto.BillShareParticipant, error) {
	result, err := b.persistenceQueries.GetBillShareWithParticipant(ctx, shareID, userID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "bill share or participant not found")
			b.logger.Error(ctx, "bill share or participant not found", zap.Error(err),
				zap.String("share-id", shareID.String()), zap.String("user-id", userID))

			return nil, nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get bill share with participant")
		b.logger.Error(ctx, "unable to get bill share with participant", zap.Error(err))

		return nil, nil, err
	}

	billShare := &dto.BillShare{
		ID:              result.ID,
		PayerID:         result.PayerID,
		Note:            result.Note.String,
		ShareType:       dto.BillShareType(result.ShareType),
		Status:          dto.BillShareStatus(result.Status),
		CreatedAt:       result.CreatedAt,
		UpdatedAt:       result.UpdatedAt,
		PaymentIntentID: result.PaymentIntentID.UUID,
	}

	participant := &dto.BillShareParticipant{
		ID:             result.ParticipantID,
		ShareID:        shareID,
		UserID:         result.ParticipantUserID,
		Amount:         result.ParticipantAmount,
		Status:         dto.BillShareParticipantStatus(result.ParticipantStatus),
		PaidAt:         &result.ParticipantPaidAt.Time,
		CreatedAt:      result.ParticipantCreatedAt,
		UpdatedAt:      result.ParticipantUpdatedAt,
		FirstName:      result.ParticipantFirstName.String,
		LastName:       result.ParticipantLastName.String,
		MiddleName:     result.ParticipantMiddleName.String,
		PhoneNumber:    result.ParticipantPhone.String,
		Email:          result.ParticipantEmail.String,
		Gender:         result.ParticipantGender.String,
		ProfilePicture: result.ParticipantProfilePicture.String,
	}

	return billShare, participant, nil
}

// ListPayerBillShares retrieves bill shares created by the user as payer
func (b *billShare) ListPayerBillShares(
	ctx context.Context,
	payerID string,
	param pagewave.FilterParams,
) ([]dto.BillShare, *response.MetaData, error) {
	rows, metadata, err := b.persistenceQueries.ListPayerBillShares(ctx, payerID, param)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to list payer bill shares")
		b.logger.Error(ctx, "unable to list payer bill shares", zap.Error(err))

		return nil, nil, err
	}

	billShares := make([]dto.BillShare, 0, len(rows))

	for _, row := range rows {
		// Parse participants JSON
		bsp := []dto.BillShareParticipant{}
		if err := json.Unmarshal(row.BillShareParticipants.Bytes, &bsp); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal bill participants")
			b.logger.Error(ctx,
				"unable to unmarshal bill participants", zap.Error(err),
				zap.String("extra", string(row.BillShareParticipants.Bytes)))

			return nil, nil, err
		}

		billShare := dto.BillShare{
			ID:              row.ID,
			PayerID:         row.PayerID,
			Note:            row.Note.String,
			ShareType:       dto.BillShareType(row.ShareType),
			Status:          dto.BillShareStatus(row.Status),
			CreatedAt:       row.CreatedAt,
			UpdatedAt:       row.UpdatedAt,
			PaymentIntentID: row.PaymentIntentID.UUID,
			Participants:    bsp,
		}
		billShares = append(billShares, billShare)
	}

	return billShares, metadata, nil
}

func (b *billShare) GetUserBillShareRequests(
	ctx context.Context,
	userID string,
	param pagewave.FilterParams) ([]dto.BillShareRequest, *response.MetaData, error) {
	rows, metadata, err := b.persistenceQueries.GetUserBillShareRequestsWithFilter(ctx, userID, param)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get user bill share requests")
		b.logger.Error(ctx, "unable to get user bill share requests", zap.Error(err))

		return nil, nil, err
	}

	requests := make([]dto.BillShareRequest, 0, len(rows))

	for _, row := range rows {
		request := dto.BillShareRequest{
			ID:                  row.ID,
			PayerID:             row.PayerID,
			Note:                row.Note.String,
			PaymentIntentID:     row.PaymentIntentID.UUID,
			ShareType:           dto.BillShareType(row.ShareType),
			Status:              dto.BillShareStatus(row.Status),
			CreatedAt:           row.CreatedAt,
			UpdatedAt:           row.UpdatedAt,
			ParticipantAmount:   row.ParticipantAmount,
			ParticipantStatus:   constant.Status(row.ParticipantStatus),
			ParticipantPaidAt:   &row.ParticipantPaidAt.Time,
			PayerFirstName:      row.PayerFirstName.String,
			PayerLastName:       row.PayerLastName.String,
			PayerMiddleName:     row.PayerMiddleName.String,
			PayerPhone:          row.PayerPhone.String,
			PayerEmail:          row.PayerEmail.String,
			PayerProfilePicture: row.PayerProfilePicture.String,
		}
		requests = append(requests, request)
	}

	return requests, metadata, nil
}
