package platform

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"paymentgateway/platform/httpclient"
)

func InitHTTPClient(httpConfig state.HTTPTransport) platform.HTTPClient {
	return httpclient.Init(httpConfig)
}
