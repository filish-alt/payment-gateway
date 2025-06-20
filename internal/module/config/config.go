package config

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

type config struct {
	log           logit.Logger
	configStorage storage.Config
}

func Init(log logit.Logger, configStorage storage.Config) module.Config {
	return &config{
		log:           log,
		configStorage: configStorage,
	}
}

func (c *config) AddConfig(ctx context.Context, param dto.CreateConfig) (*dto.Config, error) {
	err := param.Validate()
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		c.log.Error(ctx, "invalid user input", zap.Error(err))

		return nil, err
	}

	return c.configStorage.AddConfig(ctx, param)
}

func (c *config) GetConfigs(ctx context.Context,
	param pagewave.PgnFltQueryParams) ([]dto.Config, *response.MetaData, error) {
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:   "max_payout",
			Type:   pagewave.Number,
			DBName: "max_payout",
		},
		{
			Name:   "min_payout",
			Type:   pagewave.Number,
			DBName: "min_payout",
		},
		{
			Name:   "tax",
			Type:   pagewave.Number,
			DBName: "tax",
		},
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.StatusActive),
				string(constant.StatusInactive),
			},
			DBName: "status",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "created_at",
		},
		{
			Name: "vat",
			Type: pagewave.Number,

			DBName: "vat",
		},
		{
			Name:   "service_fee",
			Type:   pagewave.Number,
			DBName: "service_fee",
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
		c.log.Error(ctx, "invalid filed provided for filter param", zap.Error(err))

		return nil, nil, err
	}

	return c.configStorage.GetConfigs(ctx, filter)
}
