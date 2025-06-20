package enatbank

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform/utils"

	"go.uber.org/zap"
)

func (e *enatBank) CreateMandate(ctx context.Context, param enatbank.SubscriptionRequest,
	providerConfig *state.EnatBankConfig) (
	*enatbank.EBSubscriptionRespone, error) {
	if providerConfig == nil {
		providerConfig = &e.paymentConfig
	}

	payload := enatbank.SubscriptionRequestPayload{
		PhoneNumber:      param.PhoneNumber,
		SubscriptionID:   param.SubscriptionID,
		ConversationID:   utils.GenerateConversationID(),
		Frequency:        "daily",
		Amount:           param.Amount,
		Currency:         param.Currency,
		RequestDateTime:  time.Now().Format(constant.REQUESTTIME),
		Remark:           param.Remark,
		SubscriptionType: param.SubscriptionType,
		EffectiveDate:    param.EffectiveDate,
		NumberOfCycles:   param.NumberOfCycles,
		MerchantCode:     providerConfig.MerchantCode,
		ReturnURL:        providerConfig.ReturnURL,
		ServiceCode:      providerConfig.ServiceCode,
		Discount:         param.Discount,
	}

	numberOfDays, err := GetDuration(param.Frequency, param.FrequencyInterval)
	if err != nil {
		e.log.Error(ctx, "invalid frequency provided", zap.Error(err))
		return nil, err
	}

	payload.NumberOfDays = numberOfDays
	if err := payload.Validate(); err != nil {
		err := errors.ErrEnatBankInvalidRequest.Wrap(err,
			"All fields are required to create a new EnatBankSubscriptionRespone")
		e.log.Error(ctx, "All fields are required to create a new EnatBankSubscriptionRespone", zap.Error(err))

		return nil, err
	}

	createMandateRes := enatbank.EBSubscriptionRespone{}
	res, err := e.httpclient.DoRequest(
		ctx,
		http.MethodPost,
		fmt.Sprintf("%s/%s", providerConfig.BaseURL, providerConfig.SubscriptionPath),
		"",
		func(r *http.Request) {
			r.Header.Set("Authorization", providerConfig.TransactionAuthorization)
			r.Header.Set("Content-Type", "application/json")
			r.Header["MCODE"] = []string{providerConfig.MerchantCode}
		},
		payload,
		&createMandateRes,
	)

	if err != nil {
		err := errors.ErrEnatBankError.Wrap(err, "unable to send create subscription request to Enat Bank")
		e.log.Error(ctx, "unable to send create subscription request to Enat Bank", zap.Error(err))

		return nil, err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			e.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if createMandateRes.ErrorCode != 0 {
		err := errors.ErrEnatBankError.New(createMandateRes.ErrorDescription)
		e.log.Error(ctx, createMandateRes.ErrorDescription, zap.Error(err))

		return nil, err
	}

	return &createMandateRes, nil
}

func GetDuration(frequency string, duration int64) (string, error) {
	switch frequency {
	case string(constant.FrequencyDaily):
		return fmt.Sprint(1 * duration), nil
	case string(constant.FrequencyWeekly):
		return fmt.Sprint(7 * duration), nil
	case string(constant.FrequencyMonthly):
		return fmt.Sprint(30 * duration), nil
	case string(constant.FrequencyYearly):
		return fmt.Sprint(365 * duration), nil
	default:
		return "", errors.ErrEnatBankInvalidRequest.New("invalid frequency provided")
	}
}
func (e *enatBank) CancelSubscriptionEnatBank(ctx context.Context, stopRequest enatbank.EBcancelSubscriptionRequest,
	providerConfig *state.EnatBankConfig) (
	*enatbank.SubscriptionStopResponse, error) {
	if providerConfig == nil {
		providerConfig = &e.paymentConfig
	}
	// validate input data
	stopRequest.MerchantCode = providerConfig.MerchantCode
	if err := stopRequest.Validate(); err != nil {
		err := errors.ErrEnatBankInvalidRequest.Wrap(err,
			"All fields are required to Cancel Subscription in Enat Bank")
		e.log.Error(ctx, "All fields are required to Cancel Subscription in Enat Bank", zap.Error(err))

		return nil, err
	}

	resp := &enatbank.SubscriptionStopResponse{}
	res, err := e.httpclient.DoRequest(
		ctx,
		http.MethodPost,
		fmt.Sprintf("%s/%s", providerConfig.BaseURL, providerConfig.CancellationPath),
		"",
		func(r *http.Request) {
			r.Header.Add("Authorization", providerConfig.TransactionAuthorization)
			r.Header.Set("Content-Type", "application/json")
			r.Header["MCODE"] = []string{providerConfig.MerchantCode}
		},
		stopRequest,
		resp,
	)

	if err != nil {
		err := errors.ErrEnatBankError.Wrap(err, "error during sending stop subscriptions to enat bank")
		e.log.Error(ctx, "error during sending stop subscriptions to enat bank", zap.Error(err))

		return nil, err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			e.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if resp.ErrorCode != 0 {
		err := errors.ErrEnatBankError.New(resp.ErrorDesc)
		e.log.Error(ctx, resp.ErrorDesc, zap.Error(err))

		return nil, err
	}

	return resp, nil
}
