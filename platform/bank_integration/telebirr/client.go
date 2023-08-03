package telebirr

import (
	"context"
	"fmt"
	dto "paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type TeleBirr struct {
	httpclient    platform.HttpClient
	errorsp       platform.Errors
	paymentConfig *dto.TelebirrConfig
	log           logger.Logger
}

func INIT(httpclient platform.HttpClient, errorsp platform.Errors, paymentConfig *dto.TelebirrConfig, log logger.Logger) platform.Telebirr {
	if err := dto.ValidateTelebirrConfig(paymentConfig); err != nil {
		err := errorsp.WrapError(context.Background(), log, dto.ErrorParams{
			Error:    err,
			Msg:      "All fields are required",
			ErrType:  dto.ErrTelebirrInvalidRequest,
			LogLevel: dto.FATAL,
		})
		log.Fatal(context.Background(), fmt.Sprintf("Telebirr Config is mandatory: %v", err))
	}
	return &TeleBirr{
		httpclient:    httpclient,
		errorsp:       errorsp,
		paymentConfig: paymentConfig,
		log:           log,
	}
}
