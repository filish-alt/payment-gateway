package zemenbank

import (
	"context"
	zemenbank "paymentgateway/internal/constant/model/dto/BankIntegration/zemen_bank"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type zemenBank struct {
	httpclient    platform.HTTPClient
	paymentConfig state.ZemenBankConfig
	log           logit.Logger
}

func InitZemenBankMock(httpclient platform.HTTPClient,
	paymentConfig state.ZemenBankConfig, log logit.Logger) platform.ZemenBank {
	return &zemenBank{
		httpclient:    httpclient,
		paymentConfig: paymentConfig,
		log:           log,
	}
}

func (z *zemenBank) ValidateCustomer(context.Context, zemenbank.ValidateCustomer) error {
	return nil
}

func (z *zemenBank) MakeTransaction(_ context.Context, req zemenbank.RequestPayment) (*zemenbank.PaymentResponse, error) {
	return &zemenbank.PaymentResponse{
		PaymentInfo: zemenbank.PaymentResponseInfo{
			AccountNumber:   req.PaymentInfo.AccountNumber,
			ReferenceNumber: utils.GenerateConversationID(),
			Status:          "OK",
		},
	}, nil
}
