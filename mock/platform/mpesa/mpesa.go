package mpesa

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type mpesa struct {
	httpClient platform.HTTPClient
	config     state.MPesaConfig
	log        logit.Logger
}

func Init(httpClient platform.HTTPClient, config state.MPesaConfig, log logit.Logger) platform.MPesa {

	return &mpesa{
		httpClient: httpClient,
		config:     config,
		log:        log,
	}

}
func (m *mpesa) InitiateOC(_ context.Context, _ dto.MpesaOcInitiate,
	paymentID string) (*dto.MpesaOcInitiateResponse, error) {
	return &dto.MpesaOcInitiateResponse{}, nil
}
