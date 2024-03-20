package airtime

import (
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type airtime struct {
	log        logit.Logger
	httpClient platform.HTTPClient
}

func Init(httpClient platform.HTTPClient, log logit.Logger) platform.Airtime {

	return &airtime{
		httpClient: httpClient,
		log:        log,
	}
}
