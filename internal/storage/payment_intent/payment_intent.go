package paymentintent

import (
	"context"
	"database/sql"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type paymentIntentPersistance struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func InitPaymentIntent(persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.PaymentIntent {
	return &paymentIntentPersistance{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}

func (p *paymentIntentPersistance) CreatePaymentIntent(ctx context.Context,
	param *dto.PaymentIntent) (*dto.PaymentIntent, error) {

	paymentIntent, err := p.persistenceQueries.CreatePaymentIntent(ctx, db.CreatePaymentIntentParams{
		ThirdPartyPaymentID: sql.NullString{
			String: param.ThirdPartyPaymentID, Valid: param.ThirdPartyPaymentID != ""},
		UserSubscriptionID: uuid.NullUUID{
			UUID: param.UserSubscriptionID, Valid: param.UserSubscriptionID != uuid.Nil},
		PaymentType: param.PaymentType,
		Amount:      param.Amount,
		StatusCode: sql.NullString{
			String: param.StatusCode, Valid: param.StatusCode != ""},
		ReasonFailed: sql.NullString{
			String: param.ReasonFailed, Valid: param.ReasonFailed != ""},
		CurrencyID: param.CurrencyID,
		CallBackUrl: sql.NullString{
			String: param.CallBackUrl, Valid: param.CallBackUrl != ""},
		ReturnUrl: sql.NullString{
			String: param.ReturnUrl, Valid: param.ReturnUrl != ""},
		BranchID: uuid.NullUUID{
			UUID: param.BranchID, Valid: param.BranchID != uuid.Nil},
		Description: sql.NullString{
			String: param.Description, Valid: param.Description != ""},
		Extra:         pgtype.JSON{Bytes: []byte(param.Extra), Status: pgtype.Present},
		CustomerPhone: param.Customer.PhoneNumber,
		SplitBill:     db.StatusBool(param.SplitBill),
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create payment intent")
		p.logger.Named("Create Payment Intent Storage").Error(ctx,
			"unable to create payment intent", zap.Error(err))
		return nil, err
	}

	return &dto.PaymentIntent{
		ID:                  paymentIntent.ID,
		ThirdPartyPaymentID: paymentIntent.ThirdPartyPaymentID.String,
		UserSubscriptionID:  paymentIntent.UserSubscriptionID.UUID,
		PaymentType:         paymentIntent.PaymentType,
		Amount:              paymentIntent.Amount,
		StatusCode:          paymentIntent.StatusCode.String,
		ReasonFailed:        paymentIntent.ReasonFailed.String,
		CurrencyID:          paymentIntent.CurrencyID,
		CallBackUrl:         paymentIntent.CallBackUrl.String,
		ReturnUrl:           paymentIntent.ReturnUrl.String,
		BranchID:            paymentIntent.BranchID.UUID,
		Description:         paymentIntent.Description.String,
		Extra:               string(paymentIntent.Extra.Bytes),
		Customer: &dto.Customer{
			ID:          paymentIntent.CurrencyID,
			PhoneNumber: paymentIntent.CustomerPhone,
		},
		BillRefNO: paymentIntent.BillRefNo.String,
		SplitBill: dto.StatusBool(paymentIntent.SplitBill),
		CreatedAt: paymentIntent.CreatedAt,
		UpdatedAt: paymentIntent.UpdatedAt,
	}, nil
}

func (p *paymentIntentPersistance) UpdatePaymentIntent(ctx context.Context,
	param *dto.PaymentIntent) (*dto.PaymentIntent, error) {

	paymentIntent, err := p.persistenceQueries.UpdatePaymentIntent(ctx, db.UpdatePaymentIntentParams{
		ID: param.ID,
		ThirdPartyPaymentID: sql.NullString{
			String: param.ThirdPartyPaymentID, Valid: param.ThirdPartyPaymentID != ""},
		UserSubscriptionID: uuid.NullUUID{
			UUID: param.UserSubscriptionID, Valid: param.UserSubscriptionID != uuid.Nil},
		PaymentType: sql.NullString{
			String: param.PaymentType, Valid: param.PaymentType != ""},
		Amount: decimal.NewNullDecimal(param.Amount),
		StatusCode: sql.NullString{
			String: param.StatusCode, Valid: param.StatusCode != ""},
		ReasonFailed: sql.NullString{
			String: param.ReasonFailed, Valid: param.ReasonFailed != ""},
		CurrencyID: uuid.NullUUID{
			UUID: param.CurrencyID, Valid: param.CurrencyID != uuid.Nil},
		CallBackUrl: sql.NullString{
			String: param.CallBackUrl, Valid: param.CallBackUrl != ""},
		ReturnUrl: sql.NullString{
			String: param.ReturnUrl, Valid: param.ReturnUrl != ""},
		BranchID: uuid.NullUUID{
			UUID: param.BranchID, Valid: param.BranchID != uuid.Nil},
		Description: sql.NullString{
			String: param.Description, Valid: param.Description != ""},
		Extra: pgtype.JSON{Bytes: []byte(param.Extra), Status: pgtype.Present},
		CustomerPhone: sql.NullString{
			String: param.Customer.PhoneNumber, Valid: param.Customer.PhoneNumber != ""},
		SplitBill: db.NullStatusBool{
			StatusBool: db.StatusBool(param.SplitBill), Valid: param.SplitBill != ""},
	})
	if err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update payment intent")
		p.logger.Named("Update Payment Intent Storage").Error(ctx,
			"unable to create payment payment intent", zap.Error(err))
		return nil, err
	}

	return &dto.PaymentIntent{
		ID:                  paymentIntent.ID,
		ThirdPartyPaymentID: paymentIntent.ThirdPartyPaymentID.String,
		UserSubscriptionID:  paymentIntent.UserSubscriptionID.UUID,
		PaymentType:         paymentIntent.PaymentType,
		Amount:              paymentIntent.Amount,
		StatusCode:          paymentIntent.StatusCode.String,
		ReasonFailed:        paymentIntent.ReasonFailed.String,
		CurrencyID:          paymentIntent.CurrencyID,
		CallBackUrl:         paymentIntent.CallBackUrl.String,
		ReturnUrl:           paymentIntent.ReturnUrl.String,
		BranchID:            paymentIntent.BranchID.UUID,
		Description:         paymentIntent.Description.String,
		Extra:               string(paymentIntent.Extra.Bytes),
		Customer: &dto.Customer{
			ID:          paymentIntent.CurrencyID,
			PhoneNumber: paymentIntent.CustomerPhone,
		},
		BillRefNO: paymentIntent.BillRefNo.String,
		SplitBill: dto.StatusBool(paymentIntent.SplitBill),
		CreatedAt: paymentIntent.CreatedAt,
		UpdatedAt: paymentIntent.UpdatedAt,
	}, nil
}
