package mpesa

import (
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type mpesa struct {
	contextTimeout time.Duration
	mpesaModule    module.MPesa
	log            logit.Logger
}

func Init(mpesaModule module.MPesa, log logit.Logger, timeout time.Duration) rest.MPesa {
	return &mpesa{
		contextTimeout: timeout,
		mpesaModule:    mpesaModule,
		log:            log,
	}
}
