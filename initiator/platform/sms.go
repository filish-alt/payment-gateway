package platform

import (
	"paymentgateway/internal/constant/state"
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
