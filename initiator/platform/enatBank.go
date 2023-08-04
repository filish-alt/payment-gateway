package platform

import (
	enatbank "paymentgateway/internal/constant/model/dto/bankIntegration/enatBank"
	"paymentgateway/platform"
	enatbankp "paymentgateway/platform/bank_integration/enatBank"
	"paymentgateway/platform/logger"
)

func InitEnatBank(httpclient platform.HttpClient, errorsp platform.Errors, log logger.Logger) platform.EnatBank {
	// read Enat bank Config from config file like yaml
	enatbankConfig := enatbank.EnatBankConfig{}
	return enatbankp.InitEnatBank(httpclient, errorsp, enatbankConfig, log.Named("Enat Bank Platform"))
}
