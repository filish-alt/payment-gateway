package telebirr

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant/errors"
	dto "paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"

	"go.uber.org/zap"
)

type TeleBirr struct {
	httpClient    platform.HttpClient
	paymentConfig dto.TelebirrConfig
	log           logger.Logger
}

func Init(httpClient platform.HttpClient, paymentConfig dto.TelebirrConfig, log logger.Logger) platform.Telebirr {
	if err := dto.ValidateTelebirrConfig(paymentConfig); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required",
			zap.Any("PaymentConfig", paymentConfig))
		log.Named("Telebirr Platform").Fatal(context.Background(), fmt.Sprintf("Telebirr Config is mandatory: %v", err))
	}
	return &TeleBirr{
		httpClient:    httpClient,
		paymentConfig: paymentConfig,
		log:           log,
	}
}
