package telebirr

import (
	"context"
	"fmt"

	"go.uber.org/zap"
	"paymentgateway/internal/constant/errors"
	dto "paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type TeleBirr struct {
	httpClient    platform.HTTPClient
	paymentConfig dto.TelebirrConfig
	log           logger.Logger
}

func Init(httpClient platform.HTTPClient, paymentConfig dto.TelebirrConfig, log logger.Logger) platform.Telebirr {
	if err := dto.ValidateTelebirrConfig(paymentConfig); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		log.Fatal(context.Background(), fmt.Sprintf("Telebirr Config is mandatory: %v", err), zap.Any("PaymentConfig", paymentConfig))
	}
	return &TeleBirr{
		httpClient:    httpClient,
		paymentConfig: paymentConfig,
		log:           log,
	}
}
