package amharabank

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	amharabank "paymentgateway/internal/constant/model/dto/BankIntegration/amhara_bank"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type amharaBank struct {
	config     state.AmharaBankConfig
	log        logit.Logger
	httpClient platform.HTTPClient
	token      string
}

type AmharaBank interface {
	Authenticate(context.Context) error
	ValidateTransaction(context.Context, dto.PaymentIntent, dto.CustomerPayment) error
	MakeTransaction(context.Context, dto.PaymentIntent,
		dto.CustomerPayment, dto.CustomerConsent) (*amharabank.MakeTransactionResponseData, error)
}

func Init(httpClient platform.HTTPClient, log logit.Logger,
	config state.AmharaBankConfig) AmharaBank {

	return &amharaBank{
		config:     config,
		log:        log.Named("amhara_bank"),
		httpClient: httpClient,
	}
}
