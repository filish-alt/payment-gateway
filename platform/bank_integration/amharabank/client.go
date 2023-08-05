package amharabank

import (
	"net/http"
	amharabank "paymentgateway/internal/constant/model/dto/bank_models/amhara_bank"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type amharaBank struct {
	config     amharabank.Config
	log        logger.Logger
	errorsp    platform.Errors
	httpClient platform.HttpClient
	token      string
}

func Init(httpClient platform.HttpClient, log logger.Logger, ac amharabank.Config) platform.AmharaBank {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.MaxIdleConns = 100
	t.MaxConnsPerHost = 100
	t.MaxIdleConnsPerHost = 100

	return &amharaBank{
		config:     ac,
		log:        log,
		httpClient: httpClient,
	}
}
