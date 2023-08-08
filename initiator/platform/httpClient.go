package platform

import (
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	"paymentgateway/platform/httpclient"
)

func InitHttpClient() platform.HttpClient {
	// Read Http Client configuration
	httpClientConfig := dto.HttpTransport{}
	return httpclient.Init(httpClientConfig)
}
