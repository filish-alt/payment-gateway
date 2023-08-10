package platform

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	enatbankp "paymentgateway/platform/bank_integration/enatBank"
	"paymentgateway/platform/logger"
)

func InitEnatBank(httpclient platform.HttpClient, enatbankConfig state.EnatBankConfig, log logger.Logger) platform.EnatBank {
	// read Enat bank Config from config file like yaml
	return enatbankp.InitEnatBank(httpclient, enatbankConfig, log.Named("enat-bank-platform"))
}
