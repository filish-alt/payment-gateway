package platform

import (
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	"paymentgateway/platform/httpclient"
	"paymentgateway/platform/logger"
)

func InitHTTPClient(log logger.Logger) platform.HTTPClient {
	// Read Http Client configuration
	httpClientConfig := dto.HTTPTransport{}

	return httpclient.Init(httpClientConfig, log)
}
