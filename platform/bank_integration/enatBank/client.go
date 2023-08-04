package enatbank

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type enatBank struct {
	httpclient    platform.HttpClient
	errorsp       platform.Errors
	paymentConfig enatbank.EnatBankConfig
	log           logger.Logger
}

func InitEnatBank(httpclient platform.HttpClient, errorsp platform.Errors, paymentConfig enatbank.EnatBankConfig, log logger.Logger) platform.EnatBank {
	if err := paymentConfig.Validate(); err != nil {
		err := errorsp.WrapError(context.Background(), log, dto.ErrorParams{
			Error:    err,
			Msg:      "All fields are required",
			ErrType:  dto.ErrEnatBankInvalidRequest,
			LogLevel: dto.ERROR,
		})
		log.Fatal(context.Background(), fmt.Sprintf("Telebirr Config is mandatory: %v", err))
	}
	return &enatBank{
		httpclient:    httpclient,
		errorsp:       errorsp,
		paymentConfig: paymentConfig,
		log:           log,
	}
}
