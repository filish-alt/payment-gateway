package enatbank

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
)

func (e *enatBank) CreateMandate(ctx context.Context, param enatbank.SubscriptionRequest) (*enatbank.EnatBankSubscriptionRespone, error) {
	if err := param.Validate(); err != nil {
		return nil, e.errorsp.WrapError(ctx, e.log, dto.ErrorParams{
			Error:    err,
			Msg:      "All fields are required to create a new EnatBankSubscriptionRespone",
			ErrType:  dto.ErrEnatBankInvalidRequest,
			LogLevel: dto.ERROR,
		})
	}
	// add merchant Code tp payload
	param.MerchantCode = e.paymentConfig.MerchantCode
	payload, err := json.Marshal(param)
	if err != nil {
		return nil, e.errorsp.WrapError(ctx, e.log, dto.ErrorParams{
			Error:    err,
			Msg:      "Json Marshal Error",
			ErrType:  dto.ErrEnatBankConn,
			LogLevel: dto.ERROR,
		})
	}
	createMandateRes := &enatbank.EnatBankSubscriptionRespone{}
	if err := e.httpclient.DoRequest(
		ctx,
		http.MethodPost,
		fmt.Sprintf("%s/%s", e.paymentConfig.BaseURL, e.paymentConfig.SubscriptionPath),
		"",
		func(r *http.Request) {
			r.Header.Add("Authorization", e.paymentConfig.TransactionAuthorization)
			r.Header.Set("Content-Type", "application/json")
			r.Header["MCODE"] = []string{e.paymentConfig.MerchantCode}
		},
		payload,
		createMandateRes,
		nil,
	); err != nil {
		return nil, e.errorsp.WrapError(ctx, e.log, dto.ErrorParams{
			Error:    err,
			Msg:      "unable to send create DDM request to Enat Bank",
			ErrType:  dto.ErrEnatBankConn,
			LogLevel: dto.ERROR,
		})
	}
	return createMandateRes, nil
}
