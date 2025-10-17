package product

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

type product struct {
	log logit.Logger
	db  persistencedb.PersistenceDB
}

func Init(log logit.Logger, db persistencedb.PersistenceDB) storage.Product {
	return &product{
		log: log,
		db:  db,
	}
}

func (p *product) CreateProduct(ctx context.Context, param dto.Product) (*dto.Product, error) {
	product, err := p.db.CreateProduct(ctx, db.CreateProductParams{
		MerchantID:  param.MerchantID,
		Name:        param.Name,
		Description: sql.StringOrNull(param.Description),
		BranchID:    sql.UUIDOrNull(param.BranchID),
		PictureUrl:  sql.StringOrNull(param.PictureURL),
		Amount:      sql.DecimalOrNull(param.Amount),
		Type: db.NullProductType{
			ProductType: db.ProductType(param.ProductType),
			Valid:       param.ProductType != ""},
	})
	if err != nil {
		err := errors.ErrUnableToCreate.Wrap(err, "error creating the product")
		p.log.Error(ctx, "unable to create the product", zap.Error(err), zap.Any("product", param))

		return nil, err
	}

	return &dto.Product{
		ID:          product.ID,
		Name:        product.Name,
		BranchID:    product.BranchID.UUID,
		MerchantID:  product.MerchantID,
		Description: product.Description.String,
		Amount:      product.Amount.Decimal,
		ProductType: constant.ProductType(product.Type.ProductType),
		Status:      constant.Status(product.Status),
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	}, nil
}

func (p *product) CheckIfProductExists(ctx context.Context, name string, merchantID, branchID uuid.UUID) (bool, error) {
	count, err := p.db.CheckIfProductExist(ctx, db.CheckIfProductExistParams{
		Lower:      name,
		MerchantID: merchantID,
		BranchID:   sql.UUIDOrNull(branchID),
	})
	if err != nil {
		err := errors.ErrUnableToGet.Wrap(err, "unable to check if the product exist")
		p.log.Error(ctx, "unable to check if the product exist", zap.Error(err), zap.Any("product-name", name))

		return false, err
	}

	return count, nil
}

func (p *product) GetProductByID(ctx context.Context, id, merchantID uuid.UUID) (*dto.Product, error) {
	product, err := p.db.GetProductByID(ctx, db.GetProductByIDParams{
		ID:         id,
		MerchantID: merchantID,
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "product not found")
			p.log.Error(ctx,
				"product not found",
				zap.Error(err),
				zap.String("product-id", id.String()),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get currency")
		p.log.Error(ctx,
			"unable to get product", zap.Any("product-id", id), zap.Error(err))

		return nil, err
	}

	prices := []dto.Price{}
	if err := json.Unmarshal(product.Prices.Bytes, &prices); err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal product prices fields")
		p.log.Error(ctx,
			"unable to unmarshal product prices fields", zap.Error(err),
			zap.String("extra", string(product.Prices.Bytes)))

		return nil, err
	}

	return &dto.Product{
		ID:            product.ID,
		Name:          product.Name,
		BranchID:      product.BranchID.UUID,
		MerchantID:    product.MerchantID,
		Description:   product.Description.String,
		Status:        constant.Status(product.Status),
		CreatedAt:     product.CreatedAt,
		UpdatedAt:     product.UpdatedAt,
		UpgradePolicy: constant.UpgradePolicy(product.UpgradePolicy),
		PictureURL:    product.PictureUrl.String,
		Amount:        product.Amount.Decimal,
		ProductType:   constant.ProductType(product.Type.ProductType),
		Prices:        prices,
	}, nil
}

func (p *product) GetAllProducts(ctx context.Context,
	param pagewave.FilterParams) ([]dto.Product, *response.MetaData, error) {
	products, metadata, err := p.db.GetAllProducts(ctx, param)
	if err != nil {
		err := errors.ErrUnableToGet.Wrap(err, "unable to get products")
		p.log.Error(ctx, "unable to get products", zap.Error(err))

		return nil, nil, err
	}

	productsResp := []dto.Product{}

	for _, v := range products {
		price := []dto.Price{}

		for _, pr := range v.Prices {
			extraMap := make(map[string]any)
			if pr.Extra.Bytes != nil {
				if err := json.Unmarshal(pr.Extra.Bytes, &extraMap); err != nil {
					err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
					p.log.Error(ctx,
						"unable to unmarshal extra fields", zap.Error(err),
						zap.String("extra", string(pr.Extra.Bytes)))

					return nil, nil, err
				}
			}

			price = append(price, dto.Price{
				ID:        pr.ID,
				Name:      pr.Name,
				ProductID: v.ID,
				Currency: &dto.Currency{
					ID:        pr.Currency.ID,
					Name:      pr.Currency.Name,
					Code:      pr.Currency.Code,
					Status:    constant.Status(pr.Currency.Status),
					CreatedAt: pr.Currency.CreatedAt,
					UpdatedAt: pr.Currency.UpdatedAt},
				CurrencyID:             pr.Currency.ID,
				Description:            pr.Description,
				Amount:                 pr.Amount,
				Status:                 constant.Status(pr.Status),
				Frequency:              constant.Frequency(pr.Frequency),
				RecurringCycle:         pr.RecurringCycle,
				GracePeriod:            pr.GracePeriod,
				FrequencyInterval:      pr.FrequencyInterval,
				CreatedAt:              pr.CreatedAt,
				UpdatedAt:              pr.UpdatedAt,
				ServiceID:              pr.ServiceID,
				Extra:                  extraMap,
				ImmediateCancelRequire: constant.StatusBool(pr.ImmediateCancelRequire),
			})
		}

		productsResp = append(productsResp, dto.Product{
			ID:            v.ID,
			Name:          v.Name.String,
			BranchID:      v.BranchID.UUID,
			MerchantID:    v.MerchantID,
			Merchant:      v.Merchant,
			Description:   v.Description.String,
			Status:        constant.Status(v.Status),
			PictureURL:    v.PictureURL.String,
			CreatedAt:     v.CreatedAt,
			UpdatedAt:     v.UpdatedAt,
			ProductType:   constant.ProductType(v.Type.ProductType),
			Amount:        v.Amount.Decimal,
			Prices:        price,
			UpgradePolicy: constant.UpgradePolicy(v.UpgradePolicy),
		})
	}

	return productsResp, metadata, nil
}
func (p *product) GetProductPricesList(ctx context.Context, param pagewave.FilterParams,
	productID uuid.UUID) (
	[]dto.Price, *response.MetaData, error) {
	result, metadata, err := p.db.GetAllProductPrices(ctx, param, productID)
	if err != nil {
		err := errors.ErrUnableToGet.Wrap(err, "unable to get prices")
		p.log.Error(ctx, "unable to get prices", zap.Error(err))

		return nil, nil, err
	}

	prices := []dto.Price{}

	for _, price := range result {
		extraMap := make(map[string]any)
		if price.Extra.Bytes != nil {
			if err := json.Unmarshal(price.Extra.Bytes, &extraMap); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
				p.log.Error(ctx,
					"unable to unmarshal extra fields", zap.Error(err),
					zap.String("extra", string(price.Extra.Bytes)))

				return nil, nil, err
			}
		}
		//bind product data to dto
		prices = append(prices, dto.Price{
			ID:                     price.ID,
			Name:                   price.Name,
			ProductID:              price.ProductID,
			Description:            price.Description.String,
			Amount:                 price.Amount.Decimal,
			Expiration:             price.Expiration.Time,
			Status:                 constant.Status(price.Status),
			Frequency:              constant.Frequency(price.Frequency),
			FrequencyInterval:      price.FrequencyInterval.Int64,
			RecurringCycle:         price.RecurringCycle.Int64,
			GracePeriod:            price.GracePeriod,
			ImmediateCancelRequire: constant.StatusBool(price.ImmediateCancelRequire),
			SurchargeMerchant:      constant.StatusBool(price.SurchargeMerchant),
			ServiceID:              price.ServiceID.String,
			Extra:                  extraMap,
			CreatedAt:              price.CreatedAt,
			UpdatedAt:              price.UpdatedAt,
			Product: &dto.Product{
				ID:          price.Product.ID,
				Name:        price.Product.Name,
				BranchID:    price.Product.BranchID,
				MerchantID:  price.Product.MerchantID,
				Description: price.Product.Description,
				Status:      constant.Status(price.Product.Status),
				PictureURL:  price.Product.PictureURL.String,
				CreatedAt:   price.Product.CreatedAt,
				UpdatedAt:   price.Product.UpdatedAt,
			},
			Currency: &dto.Currency{
				ID:        price.Currency.ID,
				Name:      price.Currency.Name,
				Code:      price.Currency.Code,
				Status:    constant.Status(price.Currency.Status),
				CreatedAt: price.Currency.CreatedAt,
				UpdatedAt: price.Currency.UpdatedAt,
			},
		})
	}

	return prices, metadata, nil
}
func (p *product) UpdateProduct(
	ctx context.Context,
	productID,
	merchantID uuid.UUID,
	param dto.UpdateProduct) (*dto.Product, error) {
	product, err := p.db.UpdateProduct(ctx, db.UpdateProductParams{
		ID:          productID,
		MerchantID:  merchantID,
		Name:        sql.StringOrNull(param.Name),
		Description: sql.StringOrNull(param.Description),
		Status:      db.NullStatus{Status: db.Status(param.Status), Valid: param.Status != ""},
		Amount:      sql.DecimalOrNull(param.Amount),
		Type: db.NullProductType{ProductType: db.ProductType(param.ProductType),
			Valid: param.ProductType != ""},
		UpgradePolicy: db.NullUpgradePolicy{UpgradePolicy: db.UpgradePolicy(param.UpgradePolicy),
			Valid: param.UpgradePolicy != ""},
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "product not found")
			p.log.Error(ctx,
				"product not found",
				zap.Error(err),
				zap.String("product-id", productID.String()),
			)

			return nil, err
		}

		err := errors.ErrUnableToUpdate.Wrap(err, "error updating the product")
		p.log.Error(ctx, "unable to update the product", zap.Error(err), zap.Any("product", param))

		return nil, err
	}

	return &dto.Product{
		ID:            product.ID,
		Name:          product.Name,
		BranchID:      product.BranchID.UUID,
		MerchantID:    product.MerchantID,
		Description:   product.Description.String,
		Status:        constant.Status(product.Status),
		UpgradePolicy: constant.UpgradePolicy(product.UpgradePolicy),
		PictureURL:    product.PictureUrl.String,
		Amount:        product.Amount.Decimal,
		ProductType:   constant.ProductType(product.Type.ProductType),
		CreatedAt:     product.CreatedAt,
		UpdatedAt:     product.UpdatedAt,
	}, nil
}
func (p *product) DeleteProduct(ctx context.Context, productID uuid.UUID) (*dto.Product, error) {
	product, err := p.db.DeleteProduct(ctx, productID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "product not found")
			p.log.Error(ctx,
				"product not found",
				zap.Error(err),
				zap.String("product-id", productID.String()),
			)

			return nil, err
		}

		err := errors.ErrUnableToUpdate.Wrap(err, "error deleting the product")
		p.log.Error(ctx, "unable to deleting the product", zap.Error(err), zap.Any("product-id", productID))

		return nil, err
	}

	return &dto.Product{
		ID:            product.ID,
		Name:          product.Name,
		BranchID:      product.BranchID.UUID,
		MerchantID:    product.MerchantID,
		Description:   product.Description.String,
		Status:        constant.Status(product.Status),
		UpgradePolicy: constant.UpgradePolicy(product.UpgradePolicy),
		PictureURL:    product.PictureUrl.String,
		CreatedAt:     product.CreatedAt,
		UpdatedAt:     product.UpdatedAt,
	}, nil
}
