package platform

import (
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	enatbank "paymentgateway/platform/bank_integration/enatBank"
	"paymentgateway/platform/logger"
)

func InitEnatBank(httpclient platform.HttpClient, errorsp platform.Errors, log logger.Logger) platform.EnatBank {
	// read Enat bank Config from config file like yaml
	enatbankConfig := &dto.EnatBankConfig{}
	return enatbank.InitEnatBank(httpclient, errorsp, enatbankConfig, log)
}
