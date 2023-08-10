package enatbank

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"

	"go.uber.org/zap"
)

func (e *enatBank) CreateMandate(ctx context.Context, param enatbank.SubscriptionRequest) (*enatbank.EnatBankSubscriptionRespone, error) {
	if err := param.Validate(); err != nil {
		err := errors.ErrEnatBankInvalidRequest.Wrap(err, "All fields are required to create a new EnatBankSubscriptionRespone")
		e.log.Error(ctx, "All fields are required to create a new EnatBankSubscriptionRespone", zap.Error(err))
		return nil, err
	}
	// add merchant Code tp payload
	param.MerchantCode = e.paymentConfig.MerchantCode
	payload, err := json.Marshal(param)
	if err != nil {
		err := errors.ErrParsingError.Wrap(err, "Json Marshal Error")
		e.log.Error(ctx, "Json Marshal Error", zap.Error(err))
		return nil, err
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
		err := errors.ErrEnatBankConn.Wrap(err, "unable to send create DDM request to Enat Bank")
		e.log.Error(ctx, "unable to send create DDM request to Enat Bank", zap.Error(err))
		return nil, err
	}
	return createMandateRes, nil
}
