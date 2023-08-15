package platform

import (
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	"paymentgateway/platform/httpclient"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitHTTPClient(log logit.Logger) platform.HTTPClient {
	// Read Http Client configuration
	httpClientConfig := dto.HTTPTransport{}
	return httpclient.Init(httpClientConfig, log)
}
