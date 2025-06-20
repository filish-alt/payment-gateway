package enatbank

import (
	"context"

	"paymentgateway/internal/constant/errors"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	enatbankPlatform "paymentgateway/platform/bank_integration/enatBank"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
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

func (e *enatBank) CreateMandate(ctx context.Context, param enatbank.SubscriptionRequest,
	_ *state.EnatBankConfig) (
	*enatbank.EBSubscriptionRespone, error) {
	payload := enatbank.SubscriptionRequestPayload{
		PhoneNumber:      param.PhoneNumber,
		SubscriptionID:   param.SubscriptionID,
		ConversationID:   param.SubscriptionID,
		Frequency:        param.Frequency,
		Amount:           param.Amount,
		Currency:         param.Currency,
		RequestDateTime:  param.RequestDateTime,
		Remark:           param.Remark,
		SubscriptionType: param.SubscriptionType,
		EffectiveDate:    param.EffectiveDate,
		NumberOfCycles:   param.NumberOfCycles,
		MerchantCode:     e.paymentConfig.MerchantCode,
		ReturnURL:        e.paymentConfig.ReturnURL,
		ServiceCode:      e.paymentConfig.ServiceCode,
	}

	numberOfDays, err := enatbankPlatform.GetDuration(param.Frequency, param.FrequencyInterval)
	if err != nil {
		e.log.Error(ctx, "invalid frequency provided", zap.Error(err))
		return nil, err
	}

	payload.NumberOfDays = numberOfDays
	if err := payload.Validate(); err != nil {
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
func (e *enatBank) CancelSubscriptionEnatBank(ctx context.Context,
	stopRequest enatbank.EBcancelSubscriptionRequest, _ *state.EnatBankConfig) (
	*enatbank.SubscriptionStopResponse, error) {
	// validate input data
	stopRequest.MerchantCode = e.paymentConfig.MerchantCode
	if err := stopRequest.Validate(); err != nil {
		err := errors.ErrEnatBankInvalidRequest.Wrap(err,
			"All fields are required to Cancel Subscription in Enat Bank")
		e.log.Error(ctx, "All fields are required to Cancel Subscription in Enat Bank", zap.Error(err))

		return nil, err
	}

	resp := &enatbank.SubscriptionStopResponse{
		ErrorCode:         0,
		ErrorDesc:         "Stop Subscription Success",
		SubscriptionID:    stopRequest.SubscriptionID,
		TerminationMethod: "stop",
	}
	if resp.ErrorCode != 0 {
		err := errors.ErrEnatBankError.New(resp.ErrorDesc)
		e.log.Error(ctx, resp.ErrorDesc, zap.Error(err))

		return nil, err
	}

	return resp, nil
}

func (e *enatBank) Payout(
	_ context.Context,
	param enatbank.PayOut,
	_ *state.EnatBankConfig,
) (*enatbank.CashoutRequestResponse, error) {
	return &enatbank.CashoutRequestResponse{
		RequestID: param.ID.String(),
		RespCode:  "0",
		RespDesc:  "successful payout",
		CBSID:     uuid.NewString(),
	}, nil
}

func (e *enatBank) WebPay(_ context.Context,
	_ enatbank.WebPay, _ *state.EnatBankConfig) (*enatbank.WebPayResponse, error) {
	return &enatbank.WebPayResponse{
		URL:              "https://enatbanksubscription",
		ErrorCode:        0,
		ErrorDescription: "Successfully created a new Enat BankSubscription",
	}, nil
}
