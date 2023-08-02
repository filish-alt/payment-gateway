package telebirr

import (
	"bytes"
	"context"
	"net/http"
	"paymentprocessor/platform/errorsp"
	"paymentprocessor/platform/httpclient"
	"paymentprocessor/platform/logger"
)

type SubscriptionManagementUseCase struct {
	errorsp       errorsp.Errors
	paymentConfig *TelebirrConfig
	log           logger.Logger
}

func (smu *SubscriptionManagementUseCase) CreateDDM(ctx context.Context, createReq CreateDDMRequest) (*CreateDDMResponse, error) {
	payload := bytes.NewBuffer([]byte(createReq.String(smu.paymentConfig)))
	createDDMRes := &DDMCreateResponse{}
	if err := httpclient.DoRequest(
		ctx, http.MethodPost,
		smu.paymentConfig.DDMUrl.DDMURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		createDDMRes,
		nil,
	); err != nil {
		return nil, smu.errorsp.WrapError(ctx, smu.log, errorsp.ErrorParams{
			Error:    err,
			Msg:      "unable to send create DDM request",
			ErrType:  errorsp.ErrTelebirrConn,
			LogLevel: errorsp.ERROR,
		})
	}
	return createDDMRes.Body.Response, nil
}

func (smu *SubscriptionManagementUseCase) InitTransDDMRequest(ctx context.Context, initTrans DDMInitTransDDMRequest) (*InitTransactionResponse, error) {
	payload := bytes.NewBuffer([]byte(initTrans.String(smu.paymentConfig)))
	initTransRes := &DDMInitTransactionResponse{}

	if err := httpclient.DoRequest(
		ctx,
		http.MethodPost,
		smu.paymentConfig.DDMUrl.DDMURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		initTrans,
		nil,
	); err != nil {
		return nil, smu.errorsp.WrapError(ctx, smu.log, errorsp.ErrorParams{
			Error:    err,
			Msg:      "unable to send InitTrans request",
			ErrType:  errorsp.ErrTelebirrConn,
			LogLevel: errorsp.ERROR,
		})
	}
	return initTransRes.Body.Response, nil
}

func (smu *SubscriptionManagementUseCase) CancelDDMSubscription(ctx context.Context, cancelReq CancelDDMRequest) (*CancelResponse, error) {
	payload := bytes.NewBuffer([]byte(cancelReq.String(smu.paymentConfig)))
	res := &DDMCancelResponse{}
	if err := httpclient.DoRequest(
		ctx,
		http.MethodPost,
		smu.paymentConfig.DDMUrl.DDMURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		res,
		nil,
	); err != nil {
		return nil, smu.errorsp.WrapError(ctx, smu.log, errorsp.ErrorParams{
			Error:    err,
			Msg:      "unable to send cancel ddm request",
			ErrType:  errorsp.ErrTelebirrConn,
			LogLevel: errorsp.ERROR,
		})
	}

	return res.Body.Response, nil
}

func (smu *SubscriptionManagementUseCase) QueryDDMSubscription(ctx context.Context, query QueryDDMRequest) (*QueryResponse, error) {
	payload := bytes.NewBuffer([]byte(query.String(smu.paymentConfig)))
	res := &DDMQueryResponse{}
	if err := httpclient.DoRequest(
		ctx,
		http.MethodPost,
		smu.paymentConfig.DDMUrl.DDMURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		res,
		nil,
	); err != nil {
		return nil, smu.errorsp.WrapError(ctx, smu.log, errorsp.ErrorParams{
			Error:    err,
			Msg:      "unable to send cancel ddm request",
			ErrType:  errorsp.ErrTelebirrConn,
			LogLevel: errorsp.ERROR,
		})
	}
	return res.Body.Response, nil
}
