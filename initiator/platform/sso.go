package platform

import (
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
	"paymentgateway/platform/sso"

	"github.com/spf13/viper"
)

func InitSSO(logger logger.Logger) platform.SSO {
	// file read path might be different
	return sso.InitSSO(
		viper.GetString("sso.access_token_url"),
		viper.GetString("sso.user_info_url"),
		viper.GetString("sso.client_id"),
		viper.GetString("sso.client_secret"),
		viper.GetString("sso.rs_id"),
		viper.GetString("sso.rs_secret"),
		sso.DataURLs{
			UserByPhoneURL:  viper.GetString("sso.data_urls.user_by_phone_url"),
			UserByIDURL:     viper.GetString("sso.data_urls.user_by_id_url"),
			UsersByPhoneURL: viper.GetString("sso.data_urls.users_by_phone_url"),
			UsersByIDURL:    viper.GetString("sso.data_urls.users_by_id_url"),
		},
		logger.Named("sso-platform"))
}
