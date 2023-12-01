package config

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"go.uber.org/zap"
)

type configPersistance struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func Init(persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.Config {
	return &configPersistance{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}

func (c *configPersistance) AddConfig(ctx context.Context, param dto.CreateConfig) (*dto.Config, error) {

	createdConfig, err := c.persistenceQueries.AddConfig(ctx,
		db.AddConfigParams{
			MaxPayout:  param.MaxPayout,
			MinPayout:  param.MinPayout,
			Tax:        param.Tax,
			Vat:        param.Vat,
			ServiceFee: param.ServiceFee,
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create config")
		c.logger.Error(ctx,
			"unable to create config", zap.Error(err))
		return nil, err
	}

	err = c.persistenceQueries.UpdateConfig(ctx, createdConfig.Version-1)
	if err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update config")
		c.logger.Error(ctx,
			"unable to update config", zap.Error(err))
		return nil, err
	}

	return &dto.Config{
		ID:         createdConfig.ID,
		MaxPayout:  createdConfig.MaxPayout,
		MinPayout:  createdConfig.MinPayout,
		Tax:        createdConfig.Tax,
		Vat:        createdConfig.Vat,
		ServiceFee: createdConfig.ServiceFee,
		CreatedAt:  createdConfig.CreatedAt,
		Version:    createdConfig.Version,
		Status:     constant.Status(createdConfig.Status),
	}, nil
}

func (c *configPersistance) GetConfigs(ctx context.Context,
	param pagewave.FilterParams) ([]dto.Config, *response.MetaData, error) {
	config, metadata, err := c.persistenceQueries.GetConfigs(ctx, param)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get config")
		c.logger.Error(ctx,
			"unable to get config", zap.Error(err))
		return nil, nil, err
	}

	return config, metadata, nil
}
