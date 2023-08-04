package platform

import (
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	"paymentgateway/platform/httpclient"
)

func InitHttpClient() platform.HttpClient {
	return httpclient.Init(dto.HttpTransport{})
}
