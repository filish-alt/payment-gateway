package telebirr

import (
	"bytes"
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	dto "paymentgateway/internal/constant/model/dto"

	"go.uber.org/zap"
)

func (T *TeleBirr) CreateDDM(ctx context.Context, createReq dto.CreateDDMRequest) (*dto.CreateDDMResponse, error) {
	if err := createReq.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		T.log.Named("Telebirr Platform").Error(ctx, "All fields are required", zap.Error(err))

		return nil, err
	}
	payload := bytes.NewBuffer([]byte(createReq.String(T.paymentConfig)))
	createDDMRes := &dto.DDMCreateResponse{}
	if err := T.httpClient.DoRequest(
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
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "unable to send create DDM request")
		T.log.Named("Telebirr Platform").Error(ctx, "unable to send create DDM request", zap.Error(err))

		return nil, err
	}
	return createDDMRes.Body.Response, nil
}

func (T *TeleBirr) InitTransDDMRequest(ctx context.Context, initTrans dto.DDMInitTransDDMRequest) (*dto.InitTransactionResponse, error) {
	if err := initTrans.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		T.log.Named("Telebirr Platform").Error(ctx, "All fields are required", zap.Error(err))

		return nil, err
	}
	payload := bytes.NewBuffer([]byte(initTrans.String(T.paymentConfig)))
	initTransRes := &dto.DDMInitTransactionResponse{}

	if err := T.httpClient.DoRequest(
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
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "unable to send InitTrans request")
		T.log.Named("Telebirr Platform").Error(ctx, "unable to send InitTrans request", zap.Error(err))

		return nil, err
	}
	return initTransRes.Body.Response, nil
}

func (T *TeleBirr) CancelDDMSubscription(ctx context.Context, cancelReq dto.CancelDDMRequest) (*dto.CancelResponse, error) {
	if err := cancelReq.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		T.log.Named("Telebirr Platform").Error(ctx, "All fields are required", zap.Error(err))

		return nil, err
	}
	payload := bytes.NewBuffer([]byte(cancelReq.String(T.paymentConfig)))
	res := &dto.DDMCancelResponse{}
	if err := T.httpClient.DoRequest(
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
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "unable to send cancel ddm request")
		T.log.Named("Telebirr Platform").Error(ctx, "unable to send cancel ddm request", zap.Error(err))

		return nil, err
	}

	return res.Body.Response, nil
}

func (T *TeleBirr) QueryDDMSubscription(ctx context.Context, query dto.QueryDDMRequest) (*dto.QueryResponse, error) {
	if err := query.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		T.log.Named("Telebirr Platform").Error(ctx, "All fields are required", zap.Error(err))

		return nil, err
	}
	payload := bytes.NewBuffer([]byte(query.String(T.paymentConfig)))
	res := &dto.DDMQueryResponse{}
	if err := T.httpClient.DoRequest(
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
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "unable to send cancel ddm request")
		T.log.Named("Telebirr Platform").Error(ctx, "unable to send cancel ddm request", zap.Error(err))

		return nil, err
	}
	return res.Body.Response, nil
}
