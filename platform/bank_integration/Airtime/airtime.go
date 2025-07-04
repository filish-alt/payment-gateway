package airtime

import (
	"context"
	"crypto/md5" //nolint:gosec
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	airtimedto "paymentgateway/internal/constant/model/dto/BankIntegration/airtime"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform/utils"
	"strings"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (a *airtime) AirtimeChargeRequest(ctx context.Context,
	req airtimedto.ChargeRequestparam,
	conf *state.AirtimeConfig) (*airtimedto.ChargeResponse, error) {
	if err := req.Validate(); err != nil {
		err := errors.ErrAirtimeInvalidRequest.Wrap(err,
			"All fields are required")
		a.log.Error(ctx, "All fields are required", zap.Error(err))

		return nil, err
	}

	if conf == nil {
		conf = &a.config
	}

	ackString := strings.ReplaceAll(req.AcknowledgmentID, "-", "")[:30]
	t := utils.GenerateTime()
	password := conf.SpID + conf.SpPassword + t

	md5p := fmt.Sprintf("%+x", md5.Sum([]byte(password))) //nolint:gosec
	p := fmt.Sprintf(airtimedto.ChargeRequest,
		conf.SpID,
		md5p,
		req.ServiceID,
		t,
		req.MSISDN,
		req.MSISDN,
		req.MSISDN,
		"Subscription payment",
		req.Currency,
		req.Amount.Mul(decimal.NewFromFloat(100)),
		ackString,
	)
	payload := []byte(p)

	a.log.Info(ctx,
		"payload sent to airtime",
		zap.String("payload-action", "CreateDDM"),
		zap.String("service-id", req.ServiceID),
		zap.Any("payload", p),
	)

	res := &airtimedto.ChargeResponse{}

	resp, err := a.httpClient.DoRequest(
		ctx, http.MethodPost,
		conf.SDPChargeURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		res,
	)
	if err != nil {
		err := errors.ErrAirtimeError.Wrap(err,
			"unable to send charge request")
		a.log.Error(ctx, "unable to send charge request", zap.Error(err))

		return nil, err
	}

	defer func() {
		err := resp.Body.Close()
		if err != nil {
			a.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if res.Body.Fault != nil {
		err := errors.ErrAirtimeError.New(res.Body.Fault.Faultstring)
		a.log.Error(ctx, "airtime error", zap.Error(err))

		return res, err
	}

	return res, nil
}
