package platform

import (
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	"paymentgateway/platform/httpclient"
)

func INITHttpClient(client dto.HttpTransport) platform.HttpClient {
	return httpclient.INIT(client)
}
