package telebirr

import (
	"bytes"
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"

	"go.uber.org/zap"
)

func (t *TeleBirr) CreateDDM(ctx context.Context, createReq telebirr.CreateDDMRequest) (
	*telebirr.CreateDDMResponse, error) {
	if err := createReq.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))
		return nil, err
	}
	payload := bytes.NewBuffer([]byte(createReq.String(t.paymentConfig)))
	createDDMRes := &telebirr.DDMCreateResponse{}
	if err := t.httpClient.DoRequest(
		ctx, http.MethodPost,
		t.paymentConfig.DDMUrl.DDMURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		createDDMRes,
		nil,
	); err != nil {
		err := errors.ErrTelebirrConn.Wrap(err, "unable to send create DDM request")
		t.log.Error(ctx, "unable to send create DDM request", zap.Error(err))
		return nil, err
	}
	return createDDMRes.Body.Response, nil
}

func (t *TeleBirr) InitTransDDMRequest(ctx context.Context, initTrans telebirr.DDMInitTransDDMRequest) (
	*telebirr.InitTransactionResponse, error) {
	if err := initTrans.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))
		return nil, err
	}
	payload := bytes.NewBuffer([]byte(initTrans.String(t.paymentConfig)))
	initTransRes := &telebirr.DDMInitTransactionResponse{}

	if err := t.httpClient.DoRequest(
		ctx,
		http.MethodPost,
		t.paymentConfig.DDMUrl.DDMURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		initTrans,
		nil,
	); err != nil {
		err := errors.ErrTelebirrConn.Wrap(err, "unable to send InitTrans request")
		t.log.Error(ctx, "unable to send InitTrans request", zap.Error(err))
		return nil, err
	}
	return initTransRes.Body.Response, nil
}

func (t *TeleBirr) CancelDDMSubscription(ctx context.Context, cancelReq telebirr.CancelDDMRequest) (
	*telebirr.CancelResponse, error) {
	if err := cancelReq.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))
		return nil, err
	}
	payload := bytes.NewBuffer([]byte(cancelReq.String(t.paymentConfig)))
	res := &telebirr.DDMCancelResponse{}
	if err := t.httpClient.DoRequest(
		ctx,
		http.MethodPost,
		t.paymentConfig.DDMUrl.DDMURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		res,
		nil,
	); err != nil {
		err := errors.ErrTelebirrConn.Wrap(err, "unable to send cancel ddm request")
		t.log.Error(ctx, "unable to send cancel ddm request", zap.Error(err))
		return nil, err
	}

	return res.Body.Response, nil
}

func (t *TeleBirr) QueryDDMSubscription(ctx context.Context, query telebirr.QueryDDMRequest) (
	*telebirr.QueryResponse, error) {
	if err := query.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))
		return nil, err
	}
	payload := bytes.NewBuffer([]byte(query.String(t.paymentConfig)))
	res := &telebirr.DDMQueryResponse{}
	if err := t.httpClient.DoRequest(
		ctx,
		http.MethodPost,
		t.paymentConfig.DDMUrl.DDMURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		res,
		nil,
	); err != nil {
		err := errors.ErrTelebirrConn.Wrap(err, "unable to send cancel ddm request")
		t.log.Error(ctx, "unable to send cancel ddm request", zap.Error(err))
		return nil, err
	}
	return res.Body.Response, nil
}
