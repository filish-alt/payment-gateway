package platform

import (
	"net/http"
	"paymentgateway/platform"
	"paymentgateway/platform/httpclient"
)

func INIT(client *http.Client) platform.HttpClient {
	return httpclient.INIT(client)
}
