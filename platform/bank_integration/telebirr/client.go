package telebirr

import (
	"bytes"
	"context"
	"net/http"
	"paymentgateway/internal/constant/model/dto/platform/bankIntegration/telebirr"
	"paymentgateway/internal/constant/model/dto/platform/errorsp"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type TeleBirr struct {
	httpclient    platform.HttpClient
	errorsp       platform.Errors
	paymentConfig *telebirr.TelebirrConfig
	log           logger.Logger
}

func INIT(httpclient platform.HttpClient, errorsp platform.Errors, paymentConfig *telebirr.TelebirrConfig, log logger.Logger) platform.Telebirr {
	return &TeleBirr{
		httpclient:    httpclient,
		errorsp:       errorsp,
		paymentConfig: paymentConfig,
		log:           log,
	}
}
func (T *TeleBirr) CreateDDM(ctx context.Context, createReq telebirr.CreateDDMRequest) (*telebirr.CreateDDMResponse, error) {
	payload := bytes.NewBuffer([]byte(createReq.String(T.paymentConfig)))
	createDDMRes := &telebirr.DDMCreateResponse{}
	if err := T.httpclient.DoRequest(
		ctx, http.MethodPost,
		T.paymentConfig.DDMUrl.DDMURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		createDDMRes,
		nil,
	); err != nil {
		return nil, T.errorsp.WrapError(ctx, T.log, errorsp.ErrorParams{
			Error:    err,
			Msg:      "unable to send create DDM request",
			ErrType:  errorsp.ErrTelebirrConn,
			LogLevel: errorsp.ERROR,
		})
	}
	return createDDMRes.Body.Response, nil
}

func (T *TeleBirr) InitTransDDMRequest(ctx context.Context, initTrans telebirr.DDMInitTransDDMRequest) (*telebirr.InitTransactionResponse, error) {
	payload := bytes.NewBuffer([]byte(initTrans.String(T.paymentConfig)))
	initTransRes := &telebirr.DDMInitTransactionResponse{}

	if err := T.httpclient.DoRequest(
		ctx,
		http.MethodPost,
		T.paymentConfig.DDMUrl.DDMURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		initTrans,
		nil,
	); err != nil {
		return nil, T.errorsp.WrapError(ctx, T.log, errorsp.ErrorParams{
			Error:    err,
			Msg:      "unable to send InitTrans request",
			ErrType:  errorsp.ErrTelebirrConn,
			LogLevel: errorsp.ERROR,
		})
	}
	return initTransRes.Body.Response, nil
}

func (T *TeleBirr) CancelDDMSubscription(ctx context.Context, cancelReq telebirr.CancelDDMRequest) (*telebirr.CancelResponse, error) {
	payload := bytes.NewBuffer([]byte(cancelReq.String(T.paymentConfig)))
	res := &telebirr.DDMCancelResponse{}
	if err := T.httpclient.DoRequest(
		ctx,
		http.MethodPost,
		T.paymentConfig.DDMUrl.DDMURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		res,
		nil,
	); err != nil {
		return nil, T.errorsp.WrapError(ctx, T.log, errorsp.ErrorParams{
			Error:    err,
			Msg:      "unable to send cancel ddm request",
			ErrType:  errorsp.ErrTelebirrConn,
			LogLevel: errorsp.ERROR,
		})
	}

	return res.Body.Response, nil
}

func (T *TeleBirr) QueryDDMSubscription(ctx context.Context, query telebirr.QueryDDMRequest) (*telebirr.QueryResponse, error) {
	payload := bytes.NewBuffer([]byte(query.String(T.paymentConfig)))
	res := &telebirr.DDMQueryResponse{}
	if err := T.httpclient.DoRequest(
		ctx,
		http.MethodPost,
		T.paymentConfig.DDMUrl.DDMURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		res,
		nil,
	); err != nil {
		return nil, T.errorsp.WrapError(ctx, T.log, errorsp.ErrorParams{
			Error:    err,
			Msg:      "unable to send cancel ddm request",
			ErrType:  errorsp.ErrTelebirrConn,
			LogLevel: errorsp.ERROR,
		})
	}
	return res.Body.Response, nil
}
