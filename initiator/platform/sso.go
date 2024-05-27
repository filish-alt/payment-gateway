package platform

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/state"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/platform"
	pl "paymentgateway/platform/sso"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

func InitSSO(log logit.Logger, ssoConfig state.SSOConfig) platform.SSO {
	return pl.InitSSO(log.Named("token-platform"), ssoConfig)
}
func InitSSOMock(log logit.Logger, privateKeyPath string) platform.SSO {
	ssoPrivateKey, err := utils.PrivateKey(privateKeyPath)
	if err != nil {
		log.Fatal(context.Background(), "unable to process public key", zap.Error(err))
	}

	return sso.InitMockSSO([]sso.MockTable{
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
				Sub:            "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
				ID:             "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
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
	}, viper.GetString("service.sso.client_id"), ssoPrivateKey, log)
}
