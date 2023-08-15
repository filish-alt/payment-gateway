package mpesa

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type"`
	ExpiresIn   string `json:"expires_in"`
}

type AuthToken struct {
	Token  string
	Expiry time.Time
}

type mpesa struct {
	httpClient platform.HTTPClient
	config     state.MPesaConfig
	log        logit.Logger
	AuthToken
}

func Init(httpClient platform.HTTPClient, config state.MPesaConfig, log logit.Logger) platform.MPesa {

	mpesa := mpesa{
		httpClient: httpClient,
		config:     config,
		log:        log,
	}

	if err := mpesa.refresh(context.Background()); err != nil {
		log.Fatal(context.Background(), fmt.Sprintf("Unable to generate a token: %v", err))
	}

	return &mpesa
}
