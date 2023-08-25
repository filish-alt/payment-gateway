package platform

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"paymentgateway/platform/httpclient"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitHTTPClient(httpConfig state.HTTPTransport, log logit.Logger) platform.HTTPClient {
	return httpclient.Init(httpConfig, log)
}
