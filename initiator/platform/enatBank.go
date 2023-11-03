package platform

import (
	"paymentgateway/internal/constant/state"
	enatbank_mock "paymentgateway/mock/platform/enatbank"
	"paymentgateway/platform"
	enatbankp "paymentgateway/platform/bank_integration/enatBank"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitEnatBank(httpclient platform.HTTPClient, enatbankConfig state.EnatBankConfig,
	log logit.Logger,
) platform.EnatBank {
	return enatbankp.InitEnatBank(httpclient, enatbankConfig, log.Named("enat-bank-platform"))
}

func InitEnatBankMock(httpclient platform.HTTPClient, enatbankConfig state.EnatBankConfig,
	log logit.Logger,
) platform.EnatBank {
	return enatbank_mock.InitEnatBankMock(httpclient, enatbankConfig, log.Named("enat-bank-platform"))
}
