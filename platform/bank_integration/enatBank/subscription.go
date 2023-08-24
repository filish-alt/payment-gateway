package enatbank

import (
	"context"
	"fmt"
	"net/http"

	"paymentgateway/internal/constant/errors"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"

	"go.uber.org/zap"
)

func (e *enatBank) CreateMandate(ctx context.Context, param enatbank.SubscriptionRequest) (
	*enatbank.EBSubscriptionRespone, error) {
	// add merchant Code tp payload
	param.MerchantCode = e.paymentConfig.MerchantCode
	if err := param.Validate(); err != nil {
		err := errors.ErrEnatBankInvalidRequest.Wrap(err,
			"All fields are required to create a new EnatBankSubscriptionRespone")
		e.log.Error(ctx, "All fields are required to create a new EnatBankSubscriptionRespone", zap.Error(err))
		return nil, err
	}

	createMandateRes := enatbank.EBSubscriptionRespone{}
	_, err := e.httpclient.DoRequest(
		ctx,
		http.MethodPost,
		fmt.Sprintf("%s/%s", e.paymentConfig.BaseURL, e.paymentConfig.SubscriptionPath),
		"",
		func(r *http.Request) {
			r.Header.Add("Authorization", e.paymentConfig.TransactionAuthorization)
			r.Header.Set("Content-Type", "application/json")
			r.Header["MCODE"] = []string{e.paymentConfig.MerchantCode}
		},
		param,
		&createMandateRes,
	)
	if err != nil {
		err := errors.ErrEnatBankConn.Wrap(err, "unable to send create DDM request to Enat Bank")
		e.log.Error(ctx, "unable to send create DDM request to Enat Bank", zap.Error(err))
		return nil, err
	}

	if createMandateRes.ErrorCode != 0 {
		err := errors.ErrEnatBankConn.New(createMandateRes.ErrorDescription)
		e.log.Error(ctx, createMandateRes.ErrorDescription, zap.Error(err))
		return nil, err
	}
	return &createMandateRes, nil
}
func (e *enatBank) CancelSubscriptionEnatBank(ctx context.Context, stopRequest enatbank.EBcancelSubscriptionRequest) (
	*enatbank.SubscriptionStopResponse, error) {
	// validate input data
	stopRequest.MerchantCode = e.paymentConfig.MerchantCode
	if err := stopRequest.Validate(); err != nil {
		err := errors.ErrEnatBankInvalidRequest.Wrap(err,
			"All fields are required to Cancel Subscription in Enat Bank")
		e.log.Error(ctx, "All fields are required to Cancel Subscription in Enat Bank", zap.Error(err))
		return nil, err
	}
	resp := &enatbank.SubscriptionStopResponse{}
	_, err := e.httpclient.DoRequest(
		ctx,
		http.MethodPost,
		fmt.Sprintf("%s/%s", e.paymentConfig.BaseURL, e.paymentConfig.SubscriptionPath),
		"",
		func(r *http.Request) {
			r.Header.Add("Authorization", e.paymentConfig.TransactionAuthorization)
			r.Header.Set("Content-Type", "application/json")
			r.Header["MCODE"] = []string{e.paymentConfig.MerchantCode}
		},
		stopRequest,
		resp,
	)
	if err != nil {
		err := errors.ErrEnatBankConn.Wrap(err, "error during sending stop subscriptions to enat bank")
		e.log.Error(ctx, "error during sending stop subscriptions to enat bank", zap.Error(err))
		return nil, err
	}
	if !(resp.ErrorCode == 0) {
		err := errors.ErrEnatBankConn.New(resp.ErrorDesc)
		e.log.Error(ctx, resp.ErrorDesc, zap.Error(err))
		return nil, err
	}

	return resp, nil
}
