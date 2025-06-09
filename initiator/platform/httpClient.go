package platform

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"paymentgateway/platform/httpclient"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/spf13/viper"
)

func InitHTTPClient(httpConfig state.HTTPTransport, log logit.Logger) platform.HTTPClient {
	return httpclient.Init(httpConfig,
		log.Named("httpclient"),
		viper.GetUint32("circute_breaker.max_consecutive_failures"),
		viper.GetUint32("circute_breaker.half_open_max_requests"),
		viper.GetDuration("circute_breaker.circute_open_period"),
	)

}
