package platform

import (
	"context"
	"crypto/rsa"
	"log"
	"os"
	"paymentgateway/initiator/foundation"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/mock/platform/telebirr"
	"paymentgateway/platform"
	"paymentgateway/platform/httpclient"
	"paymentgateway/platform/token"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/opa.git/mock"
	"github.com/golang-jwt/jwt"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type Layer struct {
	SSO        platform.SSO
	Telebirr   platform.Telebirr
	MPesa      platform.MPesa
	Enatbank   platform.EnatBank
	Acc        accounting_client.AccountingClient
	Token      token.PassetoMaker
	HTTPClient platform.HTTPClient
	Opa        opa.Client
}

func InitPlatform(log logit.Logger, state foundation.State, publicKeyPath string) Layer {
	httpClient := InitHTTPClient(state.HTTPConfig, log)
	return Layer{
		Telebirr:   InitTelebirr(httpClient, log, state.TelebirrConfig),
		MPesa:      InitMPesa(httpClient, log, state.Mpesa),
		Enatbank:   InitEnatBank(httpClient, state.EnatbankConfig, log),
		Acc:        InitAccounting(),
		Token:      InitToken(state.TokenConfig, log, publicKey(publicKeyPath)),
		HTTPClient: httpclient.Init(state.HTTPConfig, log),
		SSO:        InitSSO(log, state.SSOConfig),
		Opa:        opa.Init(state.OpaConfig.ServiceID, state.OpaConfig.Password, state.OpaConfig.Host),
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
		SSO: sso.InitMockSSO([]sso.MockTable{
			{
				UserInfo: dto.UserInfo{
					Sub:            "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
					ID:             "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
					FirstName:      "Teddy",
					MiddleName:     "Michael",
					LastName:       "David",
					Email:          "teddy@gmail.com",
					Phone:          "0912121212",
					Gender:         "male",
					ProfilePicture: "profile-picture-for-user-1",
				},
				AccessToken:  "access-token-for-user-1",
				RefreshToken: "refresh-token-for-user-1",
				IDToken:      "id-token-for-user-1",
				Code:         "code-for-user-1",
				RedirectURI:  "redirect-uri-for-user-1",
			},
			{
				UserInfo: dto.UserInfo{
					Sub:            "9c175888-d898-4761-b7eb-3bf3ab6a22ea",
					ID:             "9c175888-d898-4761-b7eb-3bf3ab6a22ea",
					FirstName:      "John",
					MiddleName:     "Junior",
					LastName:       "Dough",
					Email:          "john@gmail.com",
					Phone:          "0913131313",
					Gender:         "male",
					ProfilePicture: "profile-picture-for-user-2",
				},
				AccessToken:  "access-token-for-user-2",
				RefreshToken: "refresh-token-for-user-2",
				IDToken:      "id-token-for-user-2",
				Code:         "code-for-user-2",
				RedirectURI:  "redirect-uri-for-user-2",
			},

			{
				UserInfo: dto.UserInfo{
					Sub:            "dffd558e-63c6-4f94-a9ce-03d85f3c462a",
					ID:             "dffd558e-63c6-4f94-a9ce-03d85f3c462a",
					FirstName:      "Teddy",
					MiddleName:     "Michael",
					LastName:       "David",
					Email:          "teddy@gmail.com",
					Phone:          "251928023386",
					Gender:         "male",
					ProfilePicture: "profile-picture-for-user-1",
				},
				AccessToken:  "access-token-for-user-1",
				RefreshToken: "refresh-token-for-user-1",
				IDToken:      "id-token-for-user-1",
				Code:         "code-for-user-1",
				RedirectURI:  "redirect-uri-for-user-1",
			},
			{
				UserInfo: dto.UserInfo{
					Sub:            "42f0ba99-e5c0-4292-a515-6ccc439372b0",
					ID:             "42f0ba99-e5c0-4292-a515-6ccc439372b0",
					FirstName:      "Teddy",
					MiddleName:     "Michael",
					LastName:       "David",
					Email:          "teddy@gmail.com",
					Phone:          "251962712157",
					Gender:         "male",
					ProfilePicture: "profile-picture-for-user-1",
				},
				AccessToken:  "access-token-for-user-1",
				RefreshToken: "refresh-token-for-user-1",
				IDToken:      "id-token-for-user-1",
				Code:         "code-for-user-1",
				RedirectURI:  "redirect-uri-for-user-1",
			},

			{
				UserInfo: dto.UserInfo{
					Sub:            "63c01e0c-b4f8-4ec4-b67e-ef7fce6f9c5c",
					ID:             "63c01e0c-b4f8-4ec4-b67e-ef7fce6f9c5c",
					FirstName:      "Teddy",
					MiddleName:     "Michael",
					LastName:       "David",
					Email:          "teddy@gmail.com",
					Phone:          "251944294981",
					Gender:         "male",
					ProfilePicture: "profile-picture-for-user-1",
				},
				AccessToken:  "access-token-for-user-1",
				RefreshToken: "refresh-token-for-user-1",
				IDToken:      "id-token-for-user-1",
				Code:         "code-for-user-1",
				RedirectURI:  "redirect-uri-for-user-1",
			},
			{
				UserInfo: dto.UserInfo{
					Sub:            "a186462b-6e96-4bea-827e-e94124bd2e2e",
					ID:             "a186462b-6e96-4bea-827e-e94124bd2e2e",
					FirstName:      "Teddy",
					MiddleName:     "Michael",
					LastName:       "David",
					Email:          "teddy@gmail.com",
					Phone:          "251910222324",
					Gender:         "male",
					ProfilePicture: "profile-picture-for-user-1",
				},
				AccessToken:  "access-token-for-user-1",
				RefreshToken: "refresh-token-for-user-1",
				IDToken:      "id-token-for-user-1",
				Code:         "code-for-user-1",
				RedirectURI:  "redirect-uri-for-user-1",
			},
		}, viper.GetString("service.sso.client_id"), privateKey(privateKeyPath), log),
		Opa: mock.Init(state.OpaConfig.ServiceID, state.OpaConfig.Password, state.OpaConfig.Admin),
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
