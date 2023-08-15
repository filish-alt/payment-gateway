package enatbank

import (
	"context"

	"paymentgateway/internal/constant/errors"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"go.uber.org/zap"
)

type enatBank struct {
	httpclient    platform.HTTPClient
	paymentConfig state.EnatBankConfig
	log           logit.Logger
}

func InitEnatBankMock(httpclient platform.HTTPClient,
	paymentConfig state.EnatBankConfig, log logit.Logger) platform.EnatBank {
	return &enatBank{
		httpclient:    httpclient,
		paymentConfig: paymentConfig,
		log:           log,
	}
}

func (e *enatBank) CreateMandate(ctx context.Context, param enatbank.SubscriptionRequest) (
	*enatbank.EBSubscriptionRespone, error) {
	if err := param.Validate(); err != nil {
		err := errors.ErrEnatBankInvalidRequest.Wrap(err,
			"All fields are required to create a new EnatBankSubscriptionRespone")
		e.log.Error(ctx, "All fields are required to create a new Enat Bank Subscription Response",
			zap.Error(err))
		return nil, err
	}
	return &enatbank.EBSubscriptionRespone{
		URL:              "https://enatbanksubscription",
		ErrorCode:        0,
		ErrorDescription: "Successfully created a new Enat BankSubscription",
	}, nil
}
