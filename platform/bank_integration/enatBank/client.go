package enatbank

import (
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type enatBank struct {
	httpclient    platform.HttpClient
	paymentConfig enatbank.EnatBankConfig
	log           logger.Logger
}

func InitEnatBank(httpclient platform.HttpClient, paymentConfig enatbank.EnatBankConfig, log logger.Logger) platform.EnatBank {
	// if err := paymentConfig.Validate(); err != nil {
	// 	err := errors.ErrTelebirrConn.Wrap(err, "invalid payment config")
	// 	log.Error(context.Background(), "unable to send create DDM request", zap.Error(err))
	// 	log.Fatal(context.Background(), fmt.Sprintf("Telebirr Config is mandatory: %v", err))
	// }
	return &enatBank{
		httpclient:    httpclient,
		paymentConfig: paymentConfig,
		log:           log,
	}
}
