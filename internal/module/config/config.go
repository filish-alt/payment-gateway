package config

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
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
		c.log.Info(ctx, "invalid user input", zap.Error(err))
		return nil, err
	}
	return c.configStorage.AddConfig(ctx, param)
}
