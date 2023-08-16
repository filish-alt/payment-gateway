package mpesa

import (
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type mpesa struct {
	log           logit.Logger
	mpesaPlatform platform.MPesa
	mpesaStorage  storage.MPesa
	driver        struct {
		ShortCode   string
		DriverPhone string
		Amount      float64
	}
}

func Init(log logit.Logger, mpesaStorage storage.MPesa, mpesaPlatform platform.MPesa) module.MPesa {
	return &mpesa{
		log:           log,
		mpesaStorage:  mpesaStorage,
		mpesaPlatform: mpesaPlatform,
		driver: struct {
			ShortCode   string
			DriverPhone string
			Amount      float64
		}{
			ShortCode:   "445566",
			Amount:      100,
			DriverPhone: "0703105184",
		},
	}
}
