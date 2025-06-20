package telebirr

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"
	"strings"

	"go.uber.org/zap"
)

func (t *TeleBirr) CreateDDM(ctx context.Context,
	createReq telebirr.CreateDDMRequest, providerConfig *state.TLConfig) (
	*telebirr.Response, error) {
	if err := createReq.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err,
			"All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))

		return nil, err
	}

	if providerConfig == nil {
		providerConfig = &t.paymentConfig
	}

	createReq.Frequency = DDMFrequency(createReq.Frequency)
	payload := []byte(createReq.String(*providerConfig))

	t.log.Info(ctx,
		"payload sent to telebirr",
		zap.String("payload-action", "CreatDDM"),
		zap.String("payload-id", createReq.ID.String()),
		zap.Any("payload", createReq.String(*providerConfig)),
	)

	createDDMRes := telebirr.ResponseBody{}

	res, err := t.httpClient.DoRequest(
		ctx, http.MethodPost,
		providerConfig.DDMUrl.DDMURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		&createDDMRes,
	)
	if err != nil {
		err := errors.ErrTelebirrError.Wrap(err,
			"unable to send create DDM request")
		t.log.Error(ctx, "unable to send create DDM request", zap.Error(err))

		return nil, err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			t.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if createDDMRes.Body.Response.Body.ResponseCode != "0" {
		err := errors.ErrTelebirrError.New(createDDMRes.Body.Response.Body.ResponseDesc)
		t.log.Error(ctx, createDDMRes.Body.Response.Body.ResponseDesc, zap.Error(err))

		return nil, err
	}

	return createDDMRes.Body.Response, nil
}

func (t *TeleBirr) InitTransDDMRequest(ctx context.Context,
	initTrans telebirr.DDMInitTransDDMRequest, providerConfig *state.TLConfig) (
	*telebirr.Response, error) {
	if err := initTrans.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))

		return nil, err
	}

	if providerConfig == nil {
		providerConfig = &t.paymentConfig
	}

	payload := []byte(initTrans.String(*providerConfig))
	initTransRes := telebirr.DDMInitTransactionResponse{}

	t.log.Info(ctx, "payload sent to telebirr",
		zap.Any("payload", string(payload)))

	res, err := t.httpClient.DoRequest(
		ctx,
		http.MethodPost,
		providerConfig.DDMUrl.DDMURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		&initTransRes,
	)
	if err != nil {
		err := errors.ErrTelebirrError.Wrap(err, "unable to send InitTrans request")
		t.log.Error(ctx, "unable to send InitTrans request", zap.Error(err))

		return nil, err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			t.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if initTransRes.Body.Response.Body.ResponseCode != "0" {
		err := errors.ErrTelebirrError.New(initTransRes.Body.Response.Body.ResponseDesc)
		t.log.Error(ctx, initTransRes.Body.Response.Body.ResponseDesc, zap.Error(err))

		return nil, err
	}

	return initTransRes.Body.Response, nil
}

func (t *TeleBirr) CancelDDMSubscription(ctx context.Context,
	cancelReq telebirr.CancelDDMRequest, providerConfig *state.TLConfig) (
	*telebirr.Response, error) {
	if err := cancelReq.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))

		return nil, err
	}

	if providerConfig == nil {
		providerConfig = &t.paymentConfig
	}

	payload := []byte(cancelReq.String(*providerConfig))
	res := telebirr.ResponseBody{}

	t.log.Info(ctx, "payload sent to telebirr", zap.Any("payload", string(payload)))

	resp, err := t.httpClient.DoRequest(
		ctx,
		http.MethodPost,
		providerConfig.DDMUrl.DDMURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		&res,
	)
	if err != nil {
		err := errors.ErrTelebirrError.Wrap(err, "unable to send cancel ddm request")
		t.log.Error(ctx, "unable to send cancel ddm request", zap.Error(err))

		return nil, err
	}

	defer func() {
		err := resp.Body.Close()
		if err != nil {
			t.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if res.Body.Response.Body.ResponseCode != "0" {
		err := errors.ErrTelebirrError.New(res.Body.Response.Body.ResponseDesc)
		t.log.Error(ctx, res.Body.Response.Body.ResponseDesc, zap.Error(err))

		return nil, err
	}

	return res.Body.Response, nil
}

func (t *TeleBirr) QueryDDMSubscription(ctx context.Context,
	query telebirr.QueryDDMRequest, providerConfig *state.TLConfig) (
	*telebirr.Response, error) {
	if err := query.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))

		return nil, err
	}

	if providerConfig == nil {
		providerConfig = &t.paymentConfig
	}

	payload := []byte(query.String(*providerConfig))
	res := telebirr.DDMQueryResponse{}

	t.log.Info(ctx, "payload sent to telebirr", zap.Any("payload", string(payload)))

	resp, err := t.httpClient.DoRequest(
		ctx,
		http.MethodPost,
		providerConfig.DDMUrl.DDMURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		&res,
	)
	if err != nil {
		err := errors.ErrTelebirrError.Wrap(err, "unable to query ddm request")
		t.log.Error(ctx, "unable to query ddm request", zap.Error(err))

		return nil, err
	}

	defer func() {
		err := resp.Body.Close()
		if err != nil {
			t.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if res.Body.Response.Body.ResponseCode != "0" {
		err := errors.ErrTelebirrError.New(res.Body.Response.Body.ResponseDesc)
		t.log.Error(ctx, res.Body.Response.Body.ResponseDesc, zap.Error(err))

		return nil, err
	}

	return res.Body.Response, nil
}

func DDMFrequency(frequency string) string {
	switch strings.ToLower(frequency) {
	case "day":
		return "02"
	case "week":
		return "03"
	case "month":
		return "04"
	case "year":
		return "07"
	}

	return frequency
}
