package paymentlink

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

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	sqlcustom "dev.azure.com/2f-capital/go-packages/utils.git/sql"

	"dev.azure.com/2f-capital/go-packages/logit.git"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

type paymentLinkPersistence struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func Init(persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.PaymentLink {
	return &paymentLinkPersistence{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}

func (s *paymentLinkPersistence) CreatePaymentLink(ctx context.Context, mID uuid.UUID,
	param dto.CreatePaymentLink) (*dto.PaymentLink, error) {
	tx, err := s.persistenceQueries.Pool.Begin(ctx)
	if err != nil {
		return nil, errors.ErrUnableToCreate.Wrap(err, "error starting transaction")
	}

	defer func() {
		if p := recover(); p != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				s.logger.Error(ctx, "error rolling back transaction", zap.Error(rbErr))
			}

			panic(p) // re-throw panic after Rollback
		} else if err != nil {
			if rbErr := tx.Rollback(ctx); rbErr != nil {
				s.logger.Error(ctx, "error rolling back transaction", zap.Error(rbErr))
			}
		}
	}()

	tQ := s.persistenceQueries.WithTx(tx)

	link, err := tQ.CreatePaymentLink(ctx, db.CreatePaymentLinkParams{
		MerchantID:        mID,
		Code:              param.Code,
		Title:             param.Title,
		Description:       sqlcustom.StringOrNull(param.Description),
		CurrencyID:        param.CurrencyID,
		CustomerPhone:     sqlcustom.StringOrNull(param.CustomerPhone),
		CustomerName:      sqlcustom.StringOrNull(param.CustomerName),
		CustomerEmail:     sqlcustom.StringOrNull(param.CustomerEmail),
		LinkUrl:           param.LinkURL,
		ExpiresAt:         sqlcustom.TimeOrNullpntr(param.ExpiresAt),
		MaxUsage:          sqlcustom.Int64OrNull(param.MaxUsage),
		IsProductBased:    db.StatusBool(param.IsProductBased),
		TotalAmount:       sqlcustom.DecimalOrNull(param.TotalAmount),
		WalletID:          sqlcustom.UUIDOrNull(param.WalletID),
		PaymentMethodList: param.PaymentMethodList,
	})
	if err != nil {
		err := errors.ErrUnableToCreate.Wrap(err, "error creating the payment link")
		s.logger.Error(ctx, "unable to create the payment link",
			zap.Error(err), zap.Any("payment link", param))

		return nil, err
	}

	for _, item := range param.Items {
		err := tQ.AddProductToPaymentLink(ctx, db.AddProductToPaymentLinkParams{
			PaymentLinkID:         link.ID,
			ProductID:             item.ProductID,
			MerchantQuantity:      int32(item.Quantity), //nolint:gosec
			AllowCustomerQuantity: item.CustomerCanAdjust,
			MinQuantity:           sqlcustom.Int64OrNull(item.MinQuantity),
			MaxQuantity:           sqlcustom.Int64OrNull(item.MaxQuantity),
		})
		if err != nil {
			err := errors.ErrUnableToCreate.Wrap(err, "failed to add payment link item")
			s.logger.Error(ctx, "failed to add payment link item", zap.Error(err), zap.Any("product", param))

			return nil, err
		}
	}

	if err = tx.Commit(ctx); err != nil {
		s.logger.Error(ctx, "error adding the product to the payment link")
		return nil, errors.ErrUnableToCreate.Wrap(err, "error committing transaction")
	}

	return &dto.PaymentLink{
		ID:                link.ID,
		MerchantID:        link.MerchantID,
		Title:             link.Title,
		Description:       link.Description.String,
		TotalAmount:       link.TotalAmount.Decimal,
		CurrencyID:        link.CurrencyID,
		CustomerPhone:     link.CustomerPhone.String,
		CustomerName:      link.CustomerName.String,
		CustomerEmail:     link.CustomerEmail.String,
		LinkURL:           link.LinkUrl,
		Code:              link.Code,
		Status:            constant.Status(link.Status),
		PaymentMethodList: link.PaymentMethodList,
		CreatedAt:         link.CreatedAt.Time,
		UpdatedAt:         link.UpdatedAt,
		ExpiresAt:         &link.ExpiresAt.Time,
		MaxUsage:          link.MaxUsage.Int64,
		IsProductBased:    constant.StatusBool(link.IsProductBased),
	}, nil
}

func (p *paymentLinkPersistence) GetPaymentLinkByID(
	ctx context.Context,
	id,
	merchantID uuid.UUID) (*dto.PaymentLink, error) {
	row, err := p.persistenceQueries.GetPaymentLinkByID(ctx, db.GetPaymentLinkByIDParams{
		ID:         id,
		MerchantID: merchantID,
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "payment link not found")
			p.logger.Error(ctx,
				"payment link not found",
				zap.Error(err),
				zap.String("payment-link-id", id.String()))

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to retrieve payment link")
		p.logger.Error(ctx, "unable to retrieve payment link", zap.Error(err))

		return nil, err
	}

	// Parse products from JSON aggregation - no more N+1 queries!
	products := []dto.PaymentLinkProduct{}
	if row.Products.Bytes != nil {
		if err := json.Unmarshal(row.Products.Bytes, &products); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal products fields")
			p.logger.Error(ctx, "unable to unmarshal products fields",
				zap.Error(err), zap.String("products", string(row.Products.Bytes)))

			return nil, err
		}
	}

	merchant := dto.Merchant{}
	if row.Merchant.Bytes != nil {
		if err := json.Unmarshal(row.Merchant.Bytes, &merchant); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal merchant fields")
			p.logger.Error(ctx,
				"unable to unmarshal merchant fields", zap.Error(err),
				zap.String("merchant", string(row.Merchant.Bytes)))

			return nil, err
		}
	}

	currency := dto.Currency{}
	if row.Currency.Bytes != nil {
		if err := json.Unmarshal(row.Currency.Bytes, &currency); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal currency fields")
			p.logger.Error(ctx,
				"unable to unmarshal currency fields", zap.Error(err),
				zap.String("currency", string(row.Currency.Bytes)))

			return nil, err
		}
	}

	wallet := dto.Wallet{}
	if row.Wallet.Bytes != nil {
		if err := json.Unmarshal(row.Wallet.Bytes, &wallet); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal wallet fields")
			p.logger.Error(ctx,
				"unable to unmarshal wallet fields", zap.Error(err),
				zap.String("wallet", string(row.Wallet.Bytes)))

			return nil, err
		}
	}

	paymentLink := &dto.PaymentLink{
		ID:                row.ID,
		MerchantID:        row.MerchantID,
		Title:             row.Title,
		Description:       row.Description.String,
		TotalAmount:       row.TotalAmount.Decimal,
		CurrencyID:        row.CurrencyID,
		CustomerPhone:     row.CustomerPhone.String,
		CustomerName:      row.CustomerName.String,
		CustomerEmail:     row.CustomerEmail.String,
		LinkURL:           row.LinkUrl,
		Code:              row.Code,
		ExpiresAt:         &row.ExpiresAt.Time,
		Status:            constant.Status(row.Status),
		PaymentMethodList: row.PaymentMethodList,
		CreatedAt:         row.CreatedAt.Time,
		UpdatedAt:         row.UpdatedAt,
		Merchant:          merchant,
		Wallet:            wallet,
		Products:          products,
		MaxUsage:          row.MaxUsage.Int64,
		IsProductBased:    constant.StatusBool(row.IsProductBased),
		Currency:          currency,
	}

	return paymentLink, nil
}

func (p *paymentLinkPersistence) GetPaymentLinkByShortCode(
	ctx context.Context,
	shortCode string) (*dto.PaymentLink, error) {
	row, err := p.persistenceQueries.GetPaymentLinkByShortCode(ctx, shortCode)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "payment link not found")
			p.logger.Error(ctx,
				"payment link not found",
				zap.Error(err),
				zap.String("short-code", shortCode))

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to retrieve payment link")
		p.logger.Error(ctx, "unable to retrieve payment link", zap.Error(err))

		return nil, err
	}

	// Parse products from JSON aggregation - no more N+1 queries!
	products := []dto.PaymentLinkProduct{}
	if row.Products.Bytes != nil {
		if err := json.Unmarshal(row.Products.Bytes, &products); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal products fields")
			p.logger.Error(ctx, "unable to unmarshal products fields",
				zap.Error(err), zap.String("products", string(row.Products.Bytes)))

			return nil, err
		}
	}

	wallet := dto.Wallet{}
	if row.Wallet.Bytes != nil {
		if err := json.Unmarshal(row.Wallet.Bytes, &wallet); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal wallet fields")
			p.logger.Error(ctx,
				"unable to unmarshal wallet fields", zap.Error(err),
				zap.String("wallet", string(row.Wallet.Bytes)))

			return nil, err
		}
	}

	merchant := dto.Merchant{}
	if row.Merchant.Bytes != nil {
		if err := json.Unmarshal(row.Merchant.Bytes, &merchant); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal merchant fields")
			p.logger.Error(ctx,
				"unable to unmarshal merchant fields", zap.Error(err),
				zap.String("merchant", string(row.Merchant.Bytes)))

			return nil, err
		}
	}

	currency := dto.Currency{}
	if row.Currency.Bytes != nil {
		if err := json.Unmarshal(row.Currency.Bytes, &currency); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal currency fields")
			p.logger.Error(ctx,
				"unable to unmarshal currency fields", zap.Error(err),
				zap.String("currency", string(row.Currency.Bytes)))

			return nil, err
		}
	}

	paymentLink := &dto.PaymentLink{
		ID:                row.ID,
		MerchantID:        row.MerchantID,
		Title:             row.Title,
		Description:       row.Description.String,
		TotalAmount:       row.TotalAmount.Decimal,
		CurrencyID:        row.CurrencyID,
		CustomerPhone:     row.CustomerPhone.String,
		CustomerName:      row.CustomerName.String,
		CustomerEmail:     row.CustomerEmail.String,
		LinkURL:           row.LinkUrl,
		Code:              row.Code,
		ExpiresAt:         &row.ExpiresAt.Time,
		Status:            constant.Status(row.Status),
		PaymentMethodList: row.PaymentMethodList,
		Products:          products,
		Wallet:            wallet,
		Merchant:          merchant,
		CreatedAt:         row.CreatedAt.Time,
		UpdatedAt:         row.UpdatedAt,
		MaxUsage:          row.MaxUsage.Int64,
		IsProductBased:    constant.StatusBool(row.IsProductBased),
		Currency:          currency,
	}

	return paymentLink, nil
}

func (p *paymentLinkPersistence) GetPaymentLinksByMerchant(ctx context.Context,
	merchantID uuid.UUID,
	param pagewave.FilterParams) ([]dto.PaymentLink, *response.MetaData, error) {
	rows, metadata, err := p.persistenceQueries.GetPaymentLinksByMerchant(ctx, merchantID, param)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to retrieve payment links")
		p.logger.Error(ctx, "unable to retrieve payment links", zap.Error(err))

		return nil, nil, err
	}

	paymentLinks := make([]dto.PaymentLink, len(rows))

	for i, row := range rows {
		// Parse products from JSON aggregation - no more N+1 queries!
		products := []dto.PaymentLinkProduct{}
		if row.Products.Bytes != nil {
			if err := json.Unmarshal(row.Products.Bytes, &products); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal products fields")
				p.logger.Error(ctx, "unable to unmarshal products fields",
					zap.Error(err), zap.String("products", string(row.Products.Bytes)))

				return nil, nil, err
			}
		}

		wallet := dto.Wallet{}
		if row.Wallet.Bytes != nil {
			if err := json.Unmarshal(row.Wallet.Bytes, &wallet); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal wallet fields")
				p.logger.Error(ctx,
					"unable to unmarshal wallet fields", zap.Error(err),
					zap.String("wallet", string(row.Wallet.Bytes)))

				return nil, nil, err
			}
		}

		merchant := dto.Merchant{}
		if row.Merchant.Bytes != nil {
			if err := json.Unmarshal(row.Merchant.Bytes, &merchant); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal merchant fields")
				p.logger.Error(ctx,
					"unable to unmarshal merchant fields", zap.Error(err),
					zap.String("merchant", string(row.Merchant.Bytes)))

				return nil, nil, err
			}
		}

		currency := dto.Currency{}
		if row.Currency.Bytes != nil {
			if err := json.Unmarshal(row.Currency.Bytes, &currency); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal currency fields")
				p.logger.Error(ctx,
					"unable to unmarshal currency fields", zap.Error(err),
					zap.String("currency", string(row.Currency.Bytes)))

				return nil, nil, err
			}
		}

		paymentLinks[i] = dto.PaymentLink{
			ID:                row.ID,
			MerchantID:        row.MerchantID,
			Title:             row.Title,
			Description:       row.Description.String,
			TotalAmount:       row.TotalAmount.Decimal,
			CurrencyID:        row.CurrencyID,
			CustomerPhone:     row.CustomerPhone.String,
			CustomerName:      row.CustomerName.String,
			CustomerEmail:     row.CustomerEmail.String,
			LinkURL:           row.LinkUrl,
			Code:              row.Code,
			ExpiresAt:         &row.ExpiresAt.Time,
			Status:            constant.Status(row.Status),
			PaymentMethodList: row.PaymentMethodList,
			CreatedAt:         row.CreatedAt.Time,
			UpdatedAt:         row.UpdatedAt,
			Wallet:            wallet,
			Merchant:          merchant,
			Products:          products,
			MaxUsage:          row.MaxUsage.Int64,
			IsProductBased:    row.IsProductBased,
			Currency:          currency,
		}
	}

	return paymentLinks, metadata, nil
}

func (p *paymentLinkPersistence) UpdatePaymentLink(
	ctx context.Context,
	id uuid.UUID,
	merchanID uuid.UUID,
	params dto.UpdatePaymentLink) (*dto.PaymentLink, error) {
	updateParams := db.UpdatePaymentLinkParams{
		ID:          id,
		Title:       sqlcustom.StringOrNull(params.Title),
		Description: sqlcustom.StringOrNull(params.Description),
		Status:      db.NullStatus{Status: db.Status(params.Status), Valid: params.Status != constant.Status("")},
		ExpiresAt:   sqlcustom.TimeOrNullpntr(params.ExpiresAt),
		MerchantID:  merchanID,
		MaxUsage:    sqlcustom.Int64OrNull(params.MaxUsage),
	}

	if _, err := p.persistenceQueries.UpdatePaymentLink(ctx, updateParams); err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update payment link")
		p.logger.Error(ctx, "unable to update payment link",
			zap.Error(err), zap.String("payment_link_id", id.String()))

		return nil, err
	}

	return p.GetPaymentLinkByID(ctx, id, merchanID)
}

func (p *paymentLinkPersistence) CheckShortCodeExists(ctx context.Context, code string) (bool, error) {
	exists, err := p.persistenceQueries.CheckShortCodeExists(ctx, code)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to check short code existence")
		p.logger.Error(ctx, "unable to check short code existence", zap.Error(err))

		return false, err
	}

	return exists, nil
}

func (p *paymentLinkPersistence) CountSuccessfulPaymentsByPaymentLink(ctx context.Context,
	id uuid.UUID) (int64, error) {
	paymentLinkID := sqlcustom.UUIDOrNull(id)

	count, err := p.persistenceQueries.CountSuccessfulPaymentsByPaymentLink(ctx, paymentLinkID)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to count successful payments for payment link")
		p.logger.Error(ctx, "unable to count successful payments for payment link",
			zap.String("payment_link_id", paymentLinkID.UUID.String()),
			zap.Error(err))

		return 0, err
	}

	return count, nil
}

func (p *paymentLinkPersistence) DeletePaymentLink(ctx context.Context,
	id uuid.UUID,
	merchantID uuid.UUID) error {
	err := p.persistenceQueries.DeletePaymentLink(ctx, db.DeletePaymentLinkParams{
		ID:         id,			
		MerchantID: merchantID,
	})	
	if err != nil {		err = errors.ErrUnableToUpdate.Wrap(err, "unable to delete payment link")
		p.logger.Error(ctx, "unable to delete payment link",
			zap.Error(err), zap.String("payment_link_id", id.String()))	
    return err
	}	

	return nil
}	