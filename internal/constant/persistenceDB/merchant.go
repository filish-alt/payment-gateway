package persistencedb

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (q *PersistenceDB) GetListOfMerchants(ctx context.Context,
	param pagewave.FilterParams) ([]db.Merchant, *response.MetaData, error) {
	filterParam := pagewave.GetFilterSQLWithCustomWhere("deleted_at IS NULL", param)
		sql := pagewave.GetSelectColumnsQuery([]string{
			"id",
			"name",
			"email",
			"phone_number",
			"address",
			"merchant_name",
			"merchant_code",
			"license_document",
			"license_number",
			"tin_number",
			"secret",
			"logo",
			"recurring",
			"detail",
			"return_url",
			"callback_url",
			"status",
			"created_at",
			"updated_at",
			"payment_method_list",
		}, "merchants", filterParam)

	rows, err := q.Pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}

	defer rows.Close()

	merchants := []db.Merchant{}

	var count int

	for rows.Next() {
		var i db.Merchant
		if err := rows.Scan(
			&i.ID,
			&i.Name,
			&i.Email,
			&i.PhoneNumber,
			&i.Address,
			&i.MerchantName,
			&i.MerchantCode,
			&i.LicenseDocument,
			&i.LicenseNumber,
			&i.TinNumber,
			&i.Secret,
			&i.Logo,
			&i.Recurring,
			&i.Detail,
			&i.ReturnUrl,
			&i.CallbackUrl,
			&i.Status,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.PaymentMethodList,
			&count,
		); err != nil {
			return nil, nil, err
		}

		merchants = append(merchants, i)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return merchants, &response.MetaData{Total: count, FilterParams: param}, nil
}
func (q *PersistenceDB) GenerateMerchantKey(ctx context.Context,
	req dto.CreateMerchantKeyParams) (err error) {
	tx, err := q.Pool.Begin(ctx)
	if err != nil {
		return errors.ErrUnableToCreate.Wrap(err, "error starting transaction")
	}

	defer func() {
		if p := recover(); p != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				q.log.Error(ctx, "error rolling back transaction", zap.Error(rbErr))
			}

			panic(p) // re-throw panic after Rollback
		} else if err != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				q.log.Error(ctx, "error rolling back transaction", zap.Error(rbErr))
			}
		}
	}()

	tQ := q.WithTx(tx)
	if err = tQ.InActiveMerchantKey(ctx, req.MerchantID); err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "error updating the merchant key")
		q.log.Error(ctx, "unable to update merchant key", zap.Error(err),
			zap.String("merchant-id", req.MerchantID.String()))

		return err
	}

	if _, err = tQ.CreateMerchantKey(ctx, db.CreateMerchantKeyParams{
		TokenID:       req.TokenID,
		MerchantID:    req.MerchantID,
		WebhookSecret: req.WebhookSecret,
	}); err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "error creating the merchant key")
		q.log.Error(ctx, "unable to create merchant key",
			zap.Error(err), zap.String("merchant-id", req.MerchantID.String()),
			zap.String("token-id", req.TokenID.String()))

		return err
	}

	if err = tx.Commit(ctx); err != nil {
		return errors.ErrUnableToCreate.Wrap(err, "error committing transaction")
	}

	return nil
}

func (q *PersistenceDB) GetListOfMerchantKeys(ctx context.Context,
	merchantID uuid.UUID, param pagewave.FilterParams) ([]db.MerchantKey, *response.MetaData, error) {
	filterParam := pagewave.GetFilterSQLWithCustomWhere(
		fmt.Sprintf("deleted_at IS NULL AND merchant_id = '%v'", merchantID), param)
	sql := pagewave.GetSelectColumnsQuery([]string{
		"id",
		"token_id",
		"webhook_secret",
		"merchant_id",
		"status",
		"created_at",
		"updated_at",
	}, "merchant_keys", filterParam)

	rows, err := q.Pool.Query(ctx, sql)
 	if err != nil {
		return nil, nil, err
	}

	defer rows.Close()

	merchantKeys := []db.MerchantKey{}

	var count int

	for rows.Next() {
		var i db.MerchantKey
		if err := rows.Scan(
			&i.ID,
			&i.TokenID,
			&i.WebhookSecret,
			&i.MerchantID,
			&i.Status,
			&i.CreatedAt,
			&i.UpdatedAt,
			&count,
		); err != nil {
			return nil, nil, err
		}

		merchantKeys = append(merchantKeys, i)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return merchantKeys, &response.MetaData{Total: count, FilterParams: param}, nil
}

func (q *PersistenceDB) GetListOfMerchantPaymentKeys(ctx context.Context,
	merchantID uuid.UUID, param pagewave.FilterParams) ([]db.MerchantPaymentKey, *response.MetaData, error) {
	filterParam := pagewave.GetFilterSQLWithCustomWhere(
		fmt.Sprintf("deleted_at IS NULL AND merchant_id = '%v'", merchantID), param)
	sql := pagewave.GetSelectColumnsQuery([]string{
		"id",
		"token_id",
		"client_id",
		"merchant_id",
		"payment_method_id",
		"status",
		"created_at",
		"updated_at",
	}, "merchant_payment_keys", filterParam)

	rows, err := q.Pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}

	defer rows.Close()

	merchantPaymentKeys := []db.MerchantPaymentKey{}

	var count int

	for rows.Next() {
		var i db.MerchantPaymentKey
		if err := rows.Scan(
			&i.ID,
			&i.TokenID,
			&i.ClientID,
			&i.MerchantID,
			&i.PaymentMethodID,
			&i.Status,
			&i.CreatedAt,
			&i.UpdatedAt,
			&count,
		); err != nil {
			return nil, nil, err
		}

		merchantPaymentKeys = append(merchantPaymentKeys, i)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return merchantPaymentKeys, &response.MetaData{Total: count, FilterParams: param}, nil
}
func (q *PersistenceDB) GenerateMerchantPaymentKey(ctx context.Context,
	req dto.CreateMerchantPaymentKeyParams) (*dto.MerchantPaymentKey, error) {
	tx, err := q.Pool.Begin(ctx)
	if err != nil {
		return nil, errors.ErrUnableToCreate.Wrap(err, "error starting transaction")
	}

	defer func() {
		if p := recover(); p != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				q.log.Error(ctx, "error rolling back transaction", zap.Error(rbErr))
			}

			panic(p) // re-throw panic after Rollback
		} else if err != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				q.log.Error(ctx, "error rolling back transaction", zap.Error(rbErr))
			}
		}
	}()

	tQ := q.WithTx(tx)
	if err = tQ.InActiveMerchantPaymentKey(ctx, db.InActiveMerchantPaymentKeyParams{
		MerchantID:      req.MerchantID,
		PaymentMethodID: req.PaymentMethodID,
	}); err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "error updating the merchant payment key")
		q.log.Error(ctx, "unable to update merchant payment key", zap.Error(err),
			zap.String("merchant-id", req.MerchantID.String()),
			zap.String("payment-method-id", req.PaymentMethodID.String()))

		return nil, err
	}

	merchantKey, err := tQ.CreateMerchantPaymentKey(ctx, db.CreateMerchantPaymentKeyParams{
		TokenID:         req.TokenID,
		MerchantID:      req.MerchantID,
		PaymentMethodID: req.PaymentMethodID,
		ClientID:        req.ClientID,
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "error creating the merchant payment key")
		q.log.Error(ctx, "unable to create merchant payment key",
			zap.Error(err), zap.String("merchant-id", req.MerchantID.String()),
			zap.String("token-id", req.TokenID.String()))

		return nil, err
	}

	if err = tx.Commit(ctx); err != nil {
		return nil, errors.ErrUnableToCreate.Wrap(err, "error committing transaction")
	}

	return &dto.MerchantPaymentKey{
		ID:              merchantKey.ID,
		TokenID:         merchantKey.TokenID,
		PaymentMethodID: merchantKey.PaymentMethodID,
		ClientID:        merchantKey.ClientID,
		Merchant:        dto.Merchant{ID: merchantKey.MerchantID},
		Status:          constant.Status(merchantKey.Status),
		CreatedAt:       merchantKey.CreatedAt,
	}, nil
}
