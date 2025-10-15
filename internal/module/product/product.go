package product

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type product struct {
	log                     logit.Logger
	productStorage          storage.Product
	SubscriptionPersistence storage.UserSubscription
}

func Init(log logit.Logger, productStorage storage.Product,
	SubscriptionPersistence storage.UserSubscription) module.Product {
	return &product{
		log:                     log,
		productStorage:          productStorage,
		SubscriptionPersistence: SubscriptionPersistence,
	}
}

func (p *product) CreateProduct(ctx context.Context, id string,
	param dto.CreateProduct) (*dto.Product, error) {
	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.log.Error(ctx,
			"Invalid Input", zap.Error(err))

		return nil, err
	}

	mID, err := uuid.Parse(id)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		p.log.Error(ctx, "invalid merchant id", zap.String("merchant-id", id))

		return nil, err
	}

	exist, err := p.productStorage.CheckIfProductExists(ctx, param.Name, mID, param.BranchID)
	if err != nil {
		return nil, err
	}

	if exist {
		err := errors.ErrNoRecordFound.New("product already exists")

		p.log.Error(ctx, "product already exists", zap.Any("product", param))

		return nil, err
	}

	return p.productStorage.CreateProduct(ctx, dto.Product{
		Name:        param.Name,
		BranchID:    param.BranchID,
		MerchantID:  mID,
		Description: param.Description,
	})
}

func (p *product) GetAllProducts(
	ctx context.Context,
	param pagewave.PgnFltQueryParams,
) ([]dto.Product, *response.MetaData, error) {
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:   "name",
			Type:   pagewave.String,
			DBName: "p.name",
		},
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "p.status",
		},
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "p.updated_at",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "p.created_at",
		},
		{
			Name: "price_status",
			Type: pagewave.Enum,
			Values: []string{string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "pr.status",
		},

		{
			Name:   "prices",
			Type:   pagewave.String,
			DBName: "pr.name",
		},
		{
			Name:   "service_id",
			Type:   pagewave.String,
			DBName: "pr.service_id",
		},
		{
			Name:   "amount",
			Type:   pagewave.Number,
			DBName: "pr.amount",
		},

		{
			Name:   "frequency_interval",
			Type:   pagewave.Number,
			DBName: "pr.frequency_interval",
		},
		{
			Name: "frequency",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.FrequencyMonthly),
				string(constant.FrequencyDaily),
				string(constant.FrequencyYearly),
				string(constant.FrequencyWeekly)},
			DBName: "pr.frequency",
		},
		{
			Name:   "recurring_cycle",
			Type:   pagewave.Number,
			DBName: "pr.recurring_cycle",
		},

		{
			Name:   "price_updated_at",
			Type:   pagewave.Date,
			DBName: "pr.updated_at",
		},
		{
			Name:   "currency_name",
			Type:   pagewave.String,
			DBName: "cu.name",
		},
		{
			Name:   "currency_code",
			Type:   pagewave.String,
			DBName: "cu.code",
		},
		{
			Name:   "currency_created_at",
			Type:   pagewave.Date,
			DBName: "cu.created_at",
		},
		{
			Name: "currency_status",
			Type: pagewave.Enum,
			Values: []string{string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "cu.status",
		},
		{
			Name:   "currency_updated_at",
			Type:   pagewave.Date,
			DBName: "cu.updated_at",
		},
		{
			Name:   "price_created_at",
			Type:   pagewave.Date,
			DBName: "pr.created_at",
		},
		{
			Name:   "description",
			Type:   pagewave.String,
			DBName: "p.description",
		},
		{
			Name:          "merchant_id",
			Type:          pagewave.String,
			DBName:        "p.merchant_id",
			DisableSearch: true,
		},
		{
			Name: "product_type",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.ProductTypeOneTime),
				string(constant.ProductTypeRecurring),
			},
			DBName: "p.type",
		},
		{
			Name:   "merchant_name",
			Type:   pagewave.String,
			DBName: "m.merchant_name",
		},
		{
			Name:   "merchant_email",
			Type:   pagewave.String,
			DBName: "m.email",
		},
		{
			Name:   "branch_id",
			Type:   pagewave.String,
			DBName: "p.branch_id",
		},
		{
			Name:   "product_amount",
			Type:   pagewave.Number,
			DBName: "p.amount",
		},
		{
			Name:   "picture_url",
			Type:   pagewave.String,
			DBName: "p.picture_url",
		},
		{
			Name:   "merchant_phone",
			Type:   pagewave.String,
			DBName: "m.phone_number",
		},
		{
			Name: "merchant_status",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "m.status",
		},
		{
			Name:   "merchant_address",
			Type:   pagewave.String,
			DBName: "m.address",
		},
		{
			Name:   "merchant_tin_number",
			Type:   pagewave.String,
			DBName: "m.tin_number",
		},
		{
			Name: "upgrade_policy",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.UpgradePolicyOverwrite),
				string(constant.UpgradePolicyAdded),
				string(constant.UpgradePolicyCanceled),
			},
			DBName: "p.upgrade_policy",
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 10,
	})
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
		p.log.Error(ctx, "invalid filed provided for filter param", zap.Error(err))

		return nil, nil, err
	}

	return p.productStorage.GetAllProducts(ctx, filter)
}
func (p *product) GetProductByID(ctx context.Context,
	id, merchantID string) (*dto.Product, error) {
	productID, err := uuid.Parse(id)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "unable to parse product id to uuid")
		p.log.Error(ctx, "unable to parse product id to uuid", zap.Error(err), zap.String("product-id", id))

		return nil, err
	}

	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "unable to parse merchant id to uuid")
		p.log.Error(ctx, "unable to parse merchant id to uuid", zap.Error(err), zap.String("merchant-id", merchantID))

		return nil, err
	}

	return p.productStorage.GetProductByID(ctx, productID, mID)
}

func (p *product) GetProductPricesList(ctx context.Context, param pagewave.PgnFltQueryParams,
	productID string) (
	[]dto.Price, *response.MetaData, error) {
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "pr.status",
		},
		{
			Name:   "amount",
			Type:   pagewave.Number,
			DBName: "pr.amount",
		},

		{
			Name:   "frequency_interval",
			Type:   pagewave.Number,
			DBName: "pr.frequency_interval",
		},
		{
			Name: "frequency",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.FrequencyMonthly),
				string(constant.FrequencyDaily),
				string(constant.FrequencyYearly),
				string(constant.FrequencyWeekly)},
			DBName: "pr.frequency",
		},
		{
			Name:   "recurring_cycle",
			Type:   pagewave.Number,
			DBName: "pr.recurring_cycle",
		},

		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "pr.updated_at",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "pr.created_at",
		},
		{
			Name:   "currency_name",
			Type:   pagewave.String,
			DBName: "cu.name",
		},
		{
			Name:   "currency_code",
			Type:   pagewave.String,
			DBName: "cu.code",
		},
		{
			Name:   "currency_created_at",
			Type:   pagewave.Date,
			DBName: "cu.created_at",
		},
		{
			Name: "currency_status",
			Type: pagewave.Enum,
			Values: []string{string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "cu.status",
		},
		{
			Name:   "currency_updated_at",
			Type:   pagewave.Date,
			DBName: "cu.updated_at",
		},
		{
			Name:          "merchant_id",
			Type:          pagewave.String,
			DBName:        "p.merchant_id",
			DisableSearch: true,
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 10,
	})
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
		p.log.Error(ctx, "invalid filed provided for filter param", zap.Error(err))

		return nil, nil, err
	}

	pID, err := uuid.Parse(productID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "product_id must be valid uuid")
		p.log.Error(ctx, "invalid product id", zap.String("product-id", productID), zap.Error(err))

		return nil, nil, err
	}

	return p.productStorage.GetProductPricesList(ctx, filter, pID)
}
func (p *product) UpdateProduct(ctx context.Context,
	merchantID, productID string, param dto.UpdateProduct) (*dto.Product, error) {
	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.log.Error(ctx,
			"Invalid Input", zap.Error(err))

		return nil, err
	}

	//parse product id
	pID, err := uuid.Parse(productID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid product id")

		p.log.Error(ctx, "invalid product id", zap.String("product-id", productID))

		return nil, err
	}

	//parse merchant id
	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")
		p.log.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID), zap.Error(err))

		return nil, err
	}

	return p.productStorage.UpdateProduct(ctx, pID, mID, param)
}

func (p *product) DeleteProduct(ctx context.Context, merchantID, productID string) (*dto.Product, error) {
	pID, err := uuid.Parse(productID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid product id")

		p.log.Error(ctx, "invalid product id", zap.String("product-id", productID))

		return nil, err
	}
	//parse merchant id
	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")
		p.log.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID), zap.Error(err))

		return nil, err
	}

	if _, err = p.productStorage.GetProductByID(ctx, pID, mID); err != nil {
		return nil, err
	}

	err = p.SubscriptionPersistence.CancelUserSubscriptionOnProductDelete(ctx, pID)
	if err != nil {
		return nil, err
	}

	return p.productStorage.DeleteProduct(ctx, pID)
}
