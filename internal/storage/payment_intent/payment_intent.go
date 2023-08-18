package paymentintent

import (
	"context"
	"encoding/json"

	// "database/sql"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"github.com/google/uuid"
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
	param dto.PaymentIntent) (*dto.PaymentIntent, error) {
	extra, err := json.Marshal(param.Extra)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error marshalling column extra")
		p.logger.Error(ctx, "error marshalling column extra", zap.Error(err))
		return nil, err
	}

	paymentIntent, err := p.persistenceQueries.CreatePaymentIntent(ctx, db.CreatePaymentIntentParams{
		ThirdPartyPaymentID: sql.StringOrNull(param.ThirdPartyPaymentID),
		UserSubscriptionID:  sql.UUIDOrNull(param.UserSubscriptionID),
		PaymentType:         string(param.PaymentType),
		Amount:              param.Amount,
		StatusCode:          sql.StringOrNull(param.StatusCode),
		ReasonFailed:        sql.StringOrNull(param.ReasonFailed),
		CurrencyID:          param.CurrencyID,
		CallbackUrl:         sql.StringOrNull(param.CallBackURL),
		ReturnUrl:           sql.StringOrNull(param.ReturnURL),
		BranchID:            sql.UUIDOrNull(param.BranchID),
		Description:         sql.StringOrNull(param.Description),
		Extra:               sql.MapJSONOrNull(extra),
		CustomerPhone:       param.Customer.PhoneNumber,
		SplitBill:           db.StatusBool(param.SplitBill),
		Status:              db.PaymentStatus(param.Status),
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
		PaymentType:         dto.PaymentType(paymentIntent.PaymentType),
		Amount:              paymentIntent.Amount,
		StatusCode:          paymentIntent.StatusCode.String,
		ReasonFailed:        paymentIntent.ReasonFailed.String,
		CurrencyID:          paymentIntent.CurrencyID,
		CallBackURL:         paymentIntent.CallbackUrl.String,
		ReturnURL:           paymentIntent.ReturnUrl.String,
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
	param dto.PaymentIntent) (*dto.PaymentIntent, error) {
	extra, err := json.Marshal(param.Extra)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error marshalling column extra")
		p.logger.Error(ctx, "error marshalling column extra", zap.Error(err))
		return nil, err
	}

	paymentIntent, err := p.persistenceQueries.UpdatePaymentIntent(ctx, db.UpdatePaymentIntentParams{
		ID:                  param.ID,
		ThirdPartyPaymentID: sql.StringOrNull(param.ThirdPartyPaymentID),
		UserSubscriptionID:  sql.UUIDOrNull(param.UserSubscriptionID),
		PaymentType:         sql.StringOrNull(string(param.PaymentType)),
		Amount:              sql.DecimalOrNull(param.Amount),
		StatusCode:          sql.StringOrNull(param.StatusCode),
		ReasonFailed:        sql.StringOrNull(param.ReasonFailed),
		CurrencyID:          sql.UUIDOrNull(param.CurrencyID),
		CallbackUrl:         sql.StringOrNull(param.CallBackURL),
		ReturnUrl:           sql.StringOrNull(param.ReturnURL),
		BranchID:            sql.UUIDOrNull(param.BranchID),
		Description:         sql.StringOrNull(param.Description),
		Extra:               sql.MapJSONOrNull(extra),
		CustomerPhone:       sql.StringOrNull(param.Customer.PhoneNumber),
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
		PaymentType:         dto.PaymentType(paymentIntent.PaymentType),
		Amount:              paymentIntent.Amount,
		StatusCode:          paymentIntent.StatusCode.String,
		ReasonFailed:        paymentIntent.ReasonFailed.String,
		CurrencyID:          paymentIntent.CurrencyID,
		CallBackURL:         paymentIntent.CallbackUrl.String,
		ReturnURL:           paymentIntent.ReturnUrl.String,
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

func (p *paymentIntentPersistance) GetPaymentIntentByID(ctx context.Context,
	id uuid.UUID, subscriptionID uuid.UUID) (*dto.PaymentIntent, error) {

	paymentIntent, err := p.persistenceQueries.GetPaymentIntentByConversationID(ctx, db.GetPaymentIntentByConversationIDParams{
		ID:                 id,
		UserSubscriptionID: sql.UUIDOrNull(subscriptionID),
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
		PaymentType:         dto.PaymentType(paymentIntent.PaymentType),
		Amount:              paymentIntent.Amount,
		StatusCode:          paymentIntent.StatusCode.String,
		ReasonFailed:        paymentIntent.ReasonFailed.String,
		CurrencyID:          paymentIntent.CurrencyID,
		CallBackURL:         paymentIntent.CallbackUrl.String,
		ReturnURL:           paymentIntent.ReturnUrl.String,
		BranchID:            paymentIntent.BranchID.UUID,
		Description:         paymentIntent.Description.String,
		Extra:               string(paymentIntent.Extra.Bytes),
		Customer: &dto.Customer{
			PhoneNumber: paymentIntent.CustomerPhone,
		},
		BillRefNO: paymentIntent.BillRefNo.String,
		SplitBill: dto.StatusBool(paymentIntent.SplitBill),
		CreatedAt: paymentIntent.CreatedAt,
		UpdatedAt: paymentIntent.UpdatedAt,
		Status:    dto.PaymentStatus(paymentIntent.Status),
	}, nil
}
