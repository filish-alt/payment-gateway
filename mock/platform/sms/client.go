package sms

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type sms struct {
	log        logit.Logger
	config     state.SMSCred
	httpClient platform.HTTPClient
}

func InitSMSMock(log logit.Logger,
	httpClient platform.HTTPClient,
	config state.SMSCred,
) platform.SMS {
	return &sms{
		log:        log,
		httpClient: httpClient,
		config:     config,
	}
}
