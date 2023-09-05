package price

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
	"go.uber.org/zap"
)

type prices struct {
	price    storage.Price
	currency storage.Currency
	product  storage.Product
	logger   logit.Logger
}

func InitPrice(price storage.Price,
	currency storage.Currency,
	product storage.Product,
	logger logit.Logger,
) module.PriceConfig {
	return &prices{price: price,
		currency: currency,
		product:  product,
		logger:   logger,
	}
}
func (p *prices) CreatePriceConfig(ctx context.Context, req dto.CreatePriceConfigParams) (
	*dto.PriceConfig, error) {
	if err := req.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input for create price config")
		p.logger.Error(ctx,
			"invalid user input for create price config", zap.Any("Create Price Config", "Validation"), zap.Error(err))
		return nil, err
	}
	currency, err := p.currency.GetCurrenciesByID(ctx, req.CurrencyID)
	if err != nil {
		return nil, err
	}

	if currency.Status != constant.StatusActive {
		err = errors.ErrBadRequest.Wrap(err, "the chosen currency is currently "+string(currency.Status))
		p.logger.Error(ctx,
			"the chosen currency is currently "+string(currency.Status),
			zap.String("currency-id", currency.ID.String()),
			zap.Error(err),
		)
		return nil, err
	}
	product, err := p.product.GetProductByID(ctx, req.ProductID)
	if err != nil {
		return nil, err
	}
	if product.Status != constant.StatusActive {
		err = errors.ErrBadRequest.Wrap(err, "the chosen product is currently "+string(product.Status))
		p.logger.Error(ctx,
			"the chosen product is currently "+string(product.Status),
			zap.String("product-id", product.ID.String()),
			zap.Error(err),
		)
	}

	return p.price.CreatePriceConfig(ctx, req)
}
func (p *prices) GetPricesByProductID(ctx context.Context, param pagewave.PgnFltQueryParams) (
	[]dto.Price, *response.MetaData, error) {
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{string(constant.ACTIVE),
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
			Name:   "product_id",
			Type:   pagewave.String,
			DBName: "pr.product_id",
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
			Values: []string{string(constant.ACTIVE),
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
		p.logger.Info(ctx, "invalid filed provided for filter param", zap.Error(err))
		return nil, nil, err
	}
	return p.price.GetPricesByProductID(ctx, filter)
	//return nil, nil, fmt.Errorf("not implemented:%v", filter)
}
