package platform

import (
	"context"
	"crypto/rsa"
	"log"
	"os"
	"paymentgateway/initiator/foundation"
	"paymentgateway/mock/platform/telebirr"
	"paymentgateway/platform"
	"paymentgateway/platform/asset"
	"paymentgateway/platform/httpclient"
	"paymentgateway/platform/token"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/opa.git/mock"
	"github.com/golang-jwt/jwt"
	"go.uber.org/zap"
)

type Layer struct {
	SSO        platform.SSO
	Telebirr   platform.Telebirr
	MPesa      platform.MPesa
	Enatbank   platform.EnatBank
	Acc        accounting_client.AccountingClient
	Token      token.Maker
	HTTPClient platform.HTTPClient
	AmharaBank platform.AmharaBank
	ZemenBank  platform.ZemenBank
	Opa        opa.Client
	Asset      platform.Asset
	EtSwitch   platform.EtSwitch
}

func InitPlatform(log logit.Logger, state foundation.State, publicKeyPath string) Layer {
	httpClient := InitHTTPClient(state.HTTPConfig, log)
	return Layer{
		Telebirr:   InitTelebirr(httpClient, log, state.TelebirrConfig),
		MPesa:      InitMPesa(httpClient, log, state.Mpesa),
		Enatbank:   InitEnatBank(httpClient, state.EnatbankConfig, log),
		AmharaBank: InitAmharaBank(httpClient, state.AmharaBankConfig, log),
		ZemenBank:  InitZemenBank(httpClient, state.Zemen, log),
		Acc:        InitAccounting(),
		Token:      InitToken(state.TokenConfig, log, publicKey(publicKeyPath)),
		HTTPClient: httpclient.Init(state.HTTPConfig, log),
		SSO:        InitSSO(log, state.SSOConfig),
		Opa:        opa.Init(state.OpaConfig.ServiceID, state.OpaConfig.Password, state.OpaConfig.Host),
		// Asset: asset.InitDigitalOceanAsset(log.Named("asset-platform"),
		// 	viper.GetString("digital_ocean.space.key"),
		// 	viper.GetString("digital_ocean.space.secret"),
		// 	viper.GetString("digital_ocean.space.url"),
		// 	viper.GetString("digital_ocean.space.bucket"),
		// ),
		EtSwitch: InitEtSwitch(httpClient, log, state.EtSwitch),
	}
}
func InitPlatformMock(
	state foundation.State,
	publicKeyPath,
	privateKeyPath string,
	log logit.Logger) Layer {
	httpClient := InitHTTPClient(state.HTTPConfig, log)
	return Layer{
		Telebirr:   telebirr.InitTelebirrTest(httpClient, state.TelebirrConfig, log),
		MPesa:      InitMpesaMock(httpClient, state.Mpesa, log),
		Enatbank:   InitEnatBankMock(httpClient, state.EnatbankConfig, log),
		Acc:        InitMockAccounting(),
		Token:      InitToken(state.TokenConfig, log, publicKey(publicKeyPath)),
		HTTPClient: httpClient,
		SSO:        InitSSOMock(log, privateKeyPath),
		AmharaBank: InitAmharaBankMock(httpClient, state.AmharaBankConfig, log),
		ZemenBank:  InitZemenBankMock(httpClient, state.Zemen, log),
		Opa: mock.Init([]string{
			state.AuthDomains.Merchant.ID,
			state.AuthDomains.System.ID,
		}, state.OpaConfig.Admin),
		Asset: asset.Init(log.Named("asset-platform"), "../../../../assets"),
	}
}

func publicKey(publicKeyPath string) *rsa.PublicKey {
	certificate, err := os.ReadFile(publicKeyPath)
	if err != nil {
		log.Fatal(context.Background(), "Error reading own certificate : \n", zap.Error(err))
	}
	ssoPublicKey, err := jwt.ParseRSAPublicKeyFromPEM(certificate)
	if err != nil {
		log.Fatal(context.Background(), "Error parsing own certificate : \n", zap.Error(err))
	}
	return ssoPublicKey
}
func privateKey(privateKeyPath string) *rsa.PrivateKey {
	keyFile, err := os.ReadFile(privateKeyPath)
	if err != nil {
		log.Fatal(context.Background(), "failed to read private key", zap.Error(err))
	}

	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(keyFile)
	if err != nil {
		log.Fatal(context.Background(), "failed to parse private key", zap.Error(err))
	}
	return privateKey
}
