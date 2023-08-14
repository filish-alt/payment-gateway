package platform

import (
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	"paymentgateway/platform/httpclient"
)

func InitHTTPClient() platform.HTTPClient {
	// Read Http Client configuration
	httpClientConfig := dto.HttpTransport{}
	return httpclient.Init(httpClientConfig)
}
