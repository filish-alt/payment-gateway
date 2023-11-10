package platform

import (
	"paymentgateway/internal/constant/state"
	zemenbank_mock "paymentgateway/mock/platform/zemenbank"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/zemenbank"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitZemenBank(httpClient platform.HTTPClient,
	state state.ZemenBankConfig, log logit.Logger) platform.ZemenBank {
	return zemenbank.Init(
		httpClient,
		log.Named("zemen-bank-platform"),
		state,
	)
}

func InitZemenBankMock(httpClient platform.HTTPClient,
	state state.ZemenBankConfig, log logit.Logger) platform.ZemenBank {
	return zemenbank_mock.InitZemenBankMock(
		httpClient,
		state,
		log.Named("amhara-bank-platform"),
	)
}
