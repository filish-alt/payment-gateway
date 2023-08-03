package platform

import (
	"net/http"
	"paymentgateway/platform"
	"paymentgateway/platform/httpclient"
)

func INITHttpClient(client *http.Client) platform.HttpClient {
	return httpclient.INIT(client)
}
