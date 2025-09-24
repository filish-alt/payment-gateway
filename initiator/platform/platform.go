package platform

import (
	"context"
	"paymentgateway/initiator/foundation"
	"paymentgateway/mock/platform/telebirr"
	"paymentgateway/platform"
	"paymentgateway/platform/asset"
	"paymentgateway/platform/token"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/opa.git/mock"
	"github.com/go-redsync/redsync/v4"
	goredislib "github.com/redis/go-redis/v9"
	"github.com/spf13/viper"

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
	Pubsub     platform.PubSub
	Airtime    platform.Airtime
	SMS        platform.SMS
	Awash      platform.Awash
	WebAuthn   platform.WebAuthn
}

func InitPlatform(ctx context.Context, log logit.Logger, state foundation.State,
	publicKeyPath string, redisClient *goredislib.Client, rs *redsync.Redsync) Layer {
	httpClient := InitHTTPClient(state.HTTPConfig, log)

	tokenPublicKey, err := utils.PublicKey(publicKeyPath)
	if err != nil {
		log.Fatal(context.Background(), "unable to process public key", zap.Error(err))
	}

	return Layer{
		Telebirr:   InitTelebirr(httpClient, log.Named("tellebirr"), state.TelebirrConfig),
		MPesa:      InitMPesa(httpClient, log.Named("mpesa"), state.Mpesa),
		Enatbank:   InitEnatBank(httpClient, state.EnatbankConfig, log.Named("enat-bank")),
		AmharaBank: InitAmharaBank(httpClient, state.AmharaBankConfig, log.Named("amhara-bank")),
		ZemenBank:  InitZemenBank(httpClient, state.Zemen, log.Named("zemen-bank")),
		Acc:        InitAccounting(),
		Token:      InitToken(state.TokenConfig, log.Named("token"), tokenPublicKey),
		HTTPClient: httpClient,
		SSO:        InitSSO(log.Named("sso"), state.SSOConfig),
		Opa:        opa.Init(state.OpaConfig.ServiceID, state.OpaConfig.Password, state.OpaConfig.Host),
		Asset: asset.InitDigitalOceanAsset(log.Named("asset-platform"),
			viper.GetString("digital_ocean.space.key"),
			viper.GetString("digital_ocean.space.secret"),
			viper.GetString("digital_ocean.space.url"),
			viper.GetString("digital_ocean.space.bucket"),
		),
		EtSwitch: InitEtSwitch(httpClient, log.Named("etswith"), state.EtSwitch),
		Pubsub:   InitPubSub(redisClient, rs, log.Named("pubsub-client")),
		Airtime:  InitAirtime(httpClient, log.Named("airtime"), state.AirtimeConfig),
		SMS:      InitSMS(httpClient, log.Named("sms"), state.SMSCred),
		Awash:    InitAwash(httpClient, log.Named("awash"), state.AwashConfig),
		WebAuthn: InitWebAuthn(ctx, log.Named("webauthn"), state.BiometricConfig),
	}
}

func InitPlatformMock(
	state foundation.State,
	publicKeyPath,
	privateKeyPath string,
	log logit.Logger,
	redisClient *goredislib.Client, _ *redsync.Redsync) Layer {
	httpClient := InitHTTPClient(state.HTTPConfig, log)

	tokenPublicKey, err := utils.PublicKey(publicKeyPath)
	if err != nil {
		log.Fatal(context.Background(), "unable to process public key", zap.Error(err))
	}

	return Layer{
		Telebirr:   telebirr.InitTelebirrTest(httpClient, state.TelebirrConfig, log),
		MPesa:      InitMpesaMock(httpClient, state.Mpesa, log),
		Enatbank:   InitEnatBankMock(httpClient, state.EnatbankConfig, log),
		Acc:        InitMockAccounting(),
		Token:      InitToken(state.TokenConfig, log, tokenPublicKey),
		HTTPClient: httpClient,
		SSO:        InitSSOMock(log, privateKeyPath),
		AmharaBank: InitAmharaBankMock(httpClient, state.AmharaBankConfig, log),
		ZemenBank:  InitZemenBankMock(httpClient, state.Zemen, log),
		Opa: mock.Init([]string{
			state.AuthDomains.Merchant.ID,
			state.AuthDomains.System.ID,
		}, state.OpaConfig.Admin),
		Asset:    asset.Init(log.Named("asset-platform"), "../../../../assets"),
		Pubsub:   InitPubSubMock(redisClient, log.Named("pubsub-client")),
		Airtime:  InitAirtimeMock(httpClient, log.Named("airtime"), state.AirtimeConfig),
		SMS:      InitSMSMock(httpClient, log.Named("sms"), state.SMSCred),
		Awash:    InitAwashMock(httpClient, log.Named("awash"), state.AwashConfig),
		WebAuthn: InitWebAuthnMock(log.Named("webauthn"), state.BiometricConfig),
	}
}
