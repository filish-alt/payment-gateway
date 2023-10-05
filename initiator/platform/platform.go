package platform

import (
	"paymentgateway/initiator/foundation"
	"paymentgateway/mock/platform/telebirr"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/amharabank"
	"paymentgateway/platform/httpclient"
	"paymentgateway/platform/token"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type Layer struct {
	SSO        platform.SSO
	Telebirr   platform.Telebirr
	MPesa      platform.MPesa
	Enatbank   platform.EnatBank
	Acc        accounting_client.AccountingClient
	Token      token.PassetoMaker
	HTTPClient platform.HTTPClient
	AmharaBank amharabank.AmharaBank
}

func InitPlatform(log logit.Logger, state foundation.State) Layer {
	httpClient := InitHTTPClient(state.HTTPConfig, log)
	return Layer{
		Telebirr:   InitTelebirr(httpClient, log, state.TelebirrConfig),
		MPesa:      InitMPesa(httpClient, log, state.Mpesa),
		Enatbank:   InitEnatBank(httpClient, state.EnatbankConfig, log),
		Acc:        InitAccounting(),
		Token:      InitToken(state.TokenConfig, log),
		HTTPClient: httpclient.Init(state.HTTPConfig, log),
	}
}
func InitPlatformMock(log logit.Logger, state foundation.State) Layer {
	httpClient := InitHTTPClient(state.HTTPConfig, log)
	return Layer{
		Telebirr:   telebirr.InitTelebirrTest(httpClient, state.TelebirrConfig, log),
		MPesa:      InitMpesaMock(httpClient, state.Mpesa, log),
		Enatbank:   InitEnatBankMock(httpClient, state.EnatbankConfig, log),
		Acc:        InitMockAccounting(),
		Token:      InitToken(state.TokenConfig, log),
		HTTPClient: httpClient,
		AmharaBank: InitAmharaBank(httpClient, state.AmharaBankConfig, log.Named("amhara-bank-platform")),
	}
}
