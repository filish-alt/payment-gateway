package amharabank

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	amharabank "paymentgateway/internal/constant/model/dto/bank_models/amhara_bank"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type amharaBank struct {
	config     state.AmharaBankConfig
	log        logger.Logger
	httpClient platform.HttpClient
	token      string
}

type AmharaBank interface {
	Authenticate(context.Context) error
	ValidateTransaction(context.Context, dto.PaymentIntent, dto.CustomerPayment) error
	MakeTransaction(context.Context, dto.PaymentIntent, dto.CustomerPayment, dto.CustomerConsent) (*amharabank.MakeTransactionResponseData, error)
}

func Init(httpClient platform.HttpClient, log logger.Logger,
	config state.AmharaBankConfig) AmharaBank {

	return &amharaBank{
		config:     config,
		log:        log,
		httpClient: httpClient,
	}
}
