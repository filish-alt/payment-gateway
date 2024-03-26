package platform

import (
	"paymentgateway/internal/constant/state"
	mock "paymentgateway/mock/platform/sms"
	"paymentgateway/platform"
	"paymentgateway/platform/sms"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitSMS(httpClient platform.HTTPClient, log logit.Logger,
	smsConfig state.SMSCred) platform.SMS {
	return sms.InitSMS(
		log,
		httpClient,
		smsConfig,
	)
}

func InitSMSMock(httpClient platform.HTTPClient, log logit.Logger,
	smsConfig state.SMSCred) platform.SMS {
	return mock.InitSMSMock(
		log,
		httpClient,
		smsConfig,
	)
}
