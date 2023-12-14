package amharabank

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	amharabank "paymentgateway/internal/constant/model/dto/BankIntegration/amhara_bank"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type amharaBank struct {
	httpclient    platform.HTTPClient
	paymentConfig state.AmharaBankConfig
	log           logit.Logger
}

func InitAmharaBankMock(httpclient platform.HTTPClient,
	paymentConfig state.AmharaBankConfig, log logit.Logger) platform.AmharaBank {
	return &amharaBank{
		httpclient:    httpclient,
		paymentConfig: paymentConfig,
		log:           log,
	}
}

func (a *amharaBank) Authenticate(context.Context) error {
	return nil
}

func (a *amharaBank) ValidateTransaction(_ context.Context,
	_ dto.PaymentIntent,
	_ dto.ValidateCustomerConsent) error {
	return nil
}

func (a *amharaBank) MakeTransaction(_ context.Context,
	pi dto.PaymentIntent,
	concent dto.CustomerConsent) (*amharabank.MakeTransactionResponseData, error) {

	return &amharabank.MakeTransactionResponseData{
		OrderID:               pi.ID.String(),
		TransactionID:         "1234567890",
		TransactionDate:       time.Now().Format("2006-01-02 15:04:05"),
		TransactionAmount:     int(pi.Amount.InexactFloat64()),
		CustomerAccountNumber: concent.AccountNumber,
	}, nil

}
