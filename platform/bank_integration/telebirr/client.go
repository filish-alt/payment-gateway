package telebirr

import (
	"bytes"
	"context"
	"net/http"
	dto "paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type TeleBirr struct {
	httpclient    platform.HttpClient
	errorsp       platform.Errors
	paymentConfig *dto.TelebirrConfig
	log           logger.Logger
}

func INIT(httpclient platform.HttpClient, errorsp platform.Errors, paymentConfig *dto.TelebirrConfig, log logger.Logger) platform.Telebirr {
	return &TeleBirr{
		httpclient:    httpclient,
		errorsp:       errorsp,
		paymentConfig: paymentConfig,
		log:           log,
	}
}
func (T *TeleBirr) CreateDDM(ctx context.Context, createReq dto.CreateDDMRequest) (*dto.CreateDDMResponse, error) {
	if err := createReq.Validate(); err != nil {
		return nil, T.errorsp.WrapError(ctx, T.log, dto.ErrorParams{
			Error:    err,
			Msg:      "All fields are required",
			ErrType:  dto.ErrTelebirrInvalidRequest,
			LogLevel: dto.ERROR,
		})
	}
	payload := bytes.NewBuffer([]byte(createReq.String(T.paymentConfig)))
	createDDMRes := &dto.DDMCreateResponse{}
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
		return nil, T.errorsp.WrapError(ctx, T.log, dto.ErrorParams{
			Error:    err,
			Msg:      "unable to send create DDM request",
			ErrType:  dto.ErrTelebirrConn,
			LogLevel: dto.ERROR,
		})
	}
	return createDDMRes.Body.Response, nil
}

func (T *TeleBirr) InitTransDDMRequest(ctx context.Context, initTrans dto.DDMInitTransDDMRequest) (*dto.InitTransactionResponse, error) {
	if err := initTrans.Validate(); err != nil {
		return nil, T.errorsp.WrapError(ctx, T.log, dto.ErrorParams{
			Error:    err,
			Msg:      "All fields are required",
			ErrType:  dto.ErrTelebirrInvalidRequest,
			LogLevel: dto.ERROR,
		})
	}
	payload := bytes.NewBuffer([]byte(initTrans.String(T.paymentConfig)))
	initTransRes := &dto.DDMInitTransactionResponse{}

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
		return nil, T.errorsp.WrapError(ctx, T.log, dto.ErrorParams{
			Error:    err,
			Msg:      "unable to send InitTrans request",
			ErrType:  dto.ErrTelebirrConn,
			LogLevel: dto.ERROR,
		})
	}
	return initTransRes.Body.Response, nil
}

func (T *TeleBirr) CancelDDMSubscription(ctx context.Context, cancelReq dto.CancelDDMRequest) (*dto.CancelResponse, error) {
	if err := cancelReq.Validate(); err != nil {
		return nil, T.errorsp.WrapError(ctx, T.log, dto.ErrorParams{
			Error:    err,
			Msg:      "All fields are required",
			ErrType:  dto.ErrTelebirrInvalidRequest,
			LogLevel: dto.ERROR,
		})
	}
	payload := bytes.NewBuffer([]byte(cancelReq.String(T.paymentConfig)))
	res := &dto.DDMCancelResponse{}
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
		return nil, T.errorsp.WrapError(ctx, T.log, dto.ErrorParams{
			Error:    err,
			Msg:      "unable to send cancel ddm request",
			ErrType:  dto.ErrTelebirrConn,
			LogLevel: dto.ERROR,
		})
	}

	return res.Body.Response, nil
}

func (T *TeleBirr) QueryDDMSubscription(ctx context.Context, query dto.QueryDDMRequest) (*dto.QueryResponse, error) {
	if err := query.Validate(); err != nil {
		return nil, T.errorsp.WrapError(ctx, T.log, dto.ErrorParams{
			Error:    err,
			Msg:      "All fields are required",
			ErrType:  dto.ErrTelebirrInvalidRequest,
			LogLevel: dto.ERROR,
		})
	}
	payload := bytes.NewBuffer([]byte(query.String(T.paymentConfig)))
	res := &dto.DDMQueryResponse{}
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
		return nil, T.errorsp.WrapError(ctx, T.log, dto.ErrorParams{
			Error:    err,
			Msg:      "unable to send cancel ddm request",
			ErrType:  dto.ErrTelebirrConn,
			LogLevel: dto.ERROR,
		})
	}
	return res.Body.Response, nil
}
