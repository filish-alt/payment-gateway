package paymentintent

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (p *paymentIntentPersistence) CreateTransaction(ctx context.Context,
	param dto.CreateTransaction) (*dto.CreateTransaction, error) {
	transaction, err := p.persistenceQueries.CreateTransaction(ctx, db.CreateTransactionParams{
		ProviderTransID: sql.StringOrNull(param.ProviderTransID),
		Amount:          param.Amount,
		PaymentID:       param.PaymentID,
		CustomerID:      param.CustomerID,
		PaymentMethod:   param.PaymentMethodID,
		TransTime:       param.TransTime,
		Status:          db.PaymentStatus(param.Status),
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create transaction")
		p.logger.Error(ctx,
			"unable to create transaction", zap.Error(err))

		return nil, err
	}

	return &dto.CreateTransaction{
		ID:              transaction.ID,
		ProviderTransID: transaction.ProviderTransID.String,
		Amount:          transaction.Amount,
		PaymentID:       transaction.PaymentID,
		CustomerID:      transaction.CustomerID,
		PaymentMethodID: transaction.PaymentMethod,
		TransTime:       transaction.TransTime,
		Status:          constant.Status(transaction.Status),
		CreatedAt:       transaction.CreatedAt,
		UpdatedAt:       transaction.UpdatedAt,
	}, nil
}

func (p *paymentIntentPersistence) GetTransactionByID(ctx context.Context,
	id uuid.UUID) (*dto.Transaction, error) {
	transaction, err := p.persistenceQueries.GetTransactionByID(ctx, id)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create transaction")
		p.logger.Error(ctx,
			"unable to create transaction", zap.Error(err))

		return nil, err
	}

	payment := dto.PaymentIntent{}
	if err := json.Unmarshal(transaction.Payment.Bytes, &payment); err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal payment fields")
		p.logger.Error(ctx,
			"unable to unmarshal payment fields", zap.Error(err),
			zap.String("extra", string(transaction.Payment.Bytes)))

		return nil, err
	}

	customer := dto.Customer{}
	if err := json.Unmarshal(transaction.Customer.Bytes, &customer); err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal customer fields")
		p.logger.Error(ctx,
			"unable to unmarshal customer fields", zap.Error(err),
			zap.String("extra", string(transaction.Customer.Bytes)))

		return nil, err
	}

	paymentMethod := dto.PaymentMethod{}
	if err := json.Unmarshal(transaction.PaymentMethod.Bytes, &paymentMethod); err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal payment method fields")
		p.logger.Error(ctx,
			"unable to unmarshal payment method fields", zap.Error(err),
			zap.String("extra", string(transaction.PaymentMethod.Bytes)))

		return nil, err
	}

	return &dto.Transaction{
		ID:               transaction.ID,
		ProviderTransID:  transaction.ProviderTransID.String,
		Amount:           transaction.Amount,
		Payment:          payment,
		Customer:         customer,
		PaymentMethod:    paymentMethod,
		Status:           constant.Status(transaction.Status),
		CreatedAt:        transaction.CreatedAt,
		UpdatedAt:        transaction.UpdatedAt,
		AccTransactionID: transaction.AccTransactionID.UUID,
		TransTime:        transaction.TransTime,
	}, nil
}
func (p *paymentIntentPersistence) UpdateTransaction(ctx context.Context,
	param dto.CreateTransaction) (*dto.CreateTransaction, error) {
	transaction, err := p.persistenceQueries.UpdateTransaction(ctx, db.UpdateTransactionParams{
		ID:               param.ID,
		ProviderTransID:  sql.StringOrNull(param.ProviderTransID),
		Amount:           sql.DecimalOrNull(param.Amount),
		PaymentID:        sql.UUIDOrNull(param.PaymentID),
		CustomerID:       sql.UUIDOrNull(param.CustomerID),
		PaymentMethod:    sql.UUIDOrNull(param.PaymentMethodID),
		Status:           utils.PaymentStatusOrNull(string(param.Status)),
		AccTransactionID: sql.UUIDOrNull(param.AccTransactionID),
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create transaction")
		p.logger.Error(ctx,
			"unable to create transaction", zap.Error(err))

		return nil, err
	}

	return &dto.CreateTransaction{
		ID:               transaction.ID,
		ProviderTransID:  transaction.ProviderTransID.String,
		Amount:           transaction.Amount,
		PaymentID:        transaction.PaymentID,
		CustomerID:       transaction.CustomerID,
		PaymentMethodID:  transaction.PaymentMethod,
		TransTime:        transaction.TransTime,
		Status:           constant.Status(transaction.Status),
		CreatedAt:        transaction.CreatedAt,
		UpdatedAt:        transaction.UpdatedAt,
		AccTransactionID: param.AccTransactionID,
	}, nil
}

func (p *paymentIntentPersistence) CheckTransactionExists(ctx context.Context,
	param dto.CreateTransaction) (bool, error) {
	exists, err := p.persistenceQueries.CheckTransactionExists(ctx, db.CheckTransactionExistsParams{
		ProviderTransID: sql.StringOrNull(param.ProviderTransID),
		PaymentMethod:   param.PaymentMethodID,
	})
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to check provider transaction status")
		p.logger.Error(ctx,
			"unable to check provider transaction status", zap.Error(err))

		return false, err
	}

	return exists, nil
}

func (p *paymentIntentPersistence) GetTransactionByProviderTransID(ctx context.Context,
	id string) (*dto.CreateTransaction, error) {
	trX, err := p.persistenceQueries.GetTransactionByProviderTransID(ctx, sql.StringOrNull(id))
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "transaction not found")
			p.logger.Error(ctx,
				"transaction not found",
				zap.Error(err),
				zap.String("provider trans id", id),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "err unable to get transaction")
		p.logger.Error(ctx,
			"err unable to get transaction", zap.String("transaction-provider-transID", id), zap.Error(err))

		return nil, err
	}

	return &dto.CreateTransaction{
		ID:              trX.ID,
		ProviderTransID: trX.ProviderTransID.String,
		Amount:          trX.Amount,
		TransTime:       trX.TransTime,
		Status:          constant.Status(trX.Status),
		CreatedAt:       trX.CreatedAt,
		UpdatedAt:       trX.UpdatedAt,
	}, nil
}

func (p *paymentIntentPersistence) GetTransactionsByPaymentID(ctx context.Context,
	id uuid.UUID) ([]dto.Transaction, error) {
	transactions, err := p.persistenceQueries.GetTransactionsByPaymentID(ctx, id)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to get transactions by payment id")
		p.logger.Error(ctx,
			"unable to get list of transaction by payment intent id", zap.Error(err))

		return nil, err
	}

	transactionResp := []dto.Transaction{}

	for _, v := range transactions {
		paymentMethod := dto.PaymentMethod{}
		if err := json.Unmarshal(v.PaymentMethod.Bytes, &paymentMethod); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal payment method fields")
			p.logger.Error(ctx,
				"unable to unmarshal payment method fields", zap.Error(err),
				zap.String("extra", string(v.PaymentMethod.Bytes)))

			return nil, err
		}

		transaction := dto.Transaction{
			ID:               v.ID,
			ProviderTransID:  v.ProviderTransID.String,
			Amount:           v.Amount,
			Payment:          dto.PaymentIntent{ID: v.PaymentID},
			Customer:         dto.Customer{ID: v.CustomerID},
			PaymentMethod:    paymentMethod,
			TransTime:        v.TransTime,
			Status:           constant.Status(v.Status),
			CreatedAt:        v.CreatedAt,
			UpdatedAt:        v.UpdatedAt,
			AccTransactionID: v.AccTransactionID.UUID,
		}
		transactionResp = append(transactionResp, transaction)
	}

	return transactionResp, nil
}
