package telebirr

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"

	"go.uber.org/zap"
)

func (t *TeleBirr) PayOut(ctx context.Context, req telebirr.PayOut,
	tl *telebirr.TLConfig) (*telebirr.Response, error) {
	if err := req.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "payout fields are required")
		t.log.Error(ctx, "payout fields are required", zap.Error(err))
		return nil, err
	}
	tlconfig := t.paymentConfig
	if tl != nil {
		tlconfig = *tl
	}

	payload := []byte(req.String(tlconfig))
	res := telebirr.ResponseBody{}

	_, err := t.httpClient.DoRequest(
		ctx,
		http.MethodPost,
		tlconfig.DDMUrl.DDMURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		&res,
	)
	if err != nil {
		err := errors.ErrTelebirrError.Wrap(err,
			"unable to send cancel ddm request")
		t.log.Error(ctx, "unable to send cancel ddm request", zap.Error(err))
		return nil, err
	}
	if res.Body.Response.Body.ResponseCode != "0" {
		err := errors.ErrTelebirrError.New(res.Body.Response.Body.ResponseDesc)
		t.log.Error(ctx, res.Body.Response.Body.ResponseDesc, zap.Error(err))
		return nil, err
	}
	return res.Body.Response, nil
}
