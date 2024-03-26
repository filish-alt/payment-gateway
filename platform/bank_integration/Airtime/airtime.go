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
	providerConfig := a.config
	if conf != nil {
		providerConfig = *conf
	}
	ackString := strings.ReplaceAll(req.AcknowledgmentID, "-", "")[:30]
	t := utils.GenerateTime()
	password := providerConfig.SpID + providerConfig.SpPassword + t
	//nolint:gosec
	md5p := fmt.Sprintf("%+x", md5.Sum([]byte(password)))
	p := fmt.Sprintf(airtimedto.ChargeRequest,
		providerConfig.SpID,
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
		"payload sent to telebirr",
		zap.String("payload-action", "CreatDDM"),
		zap.String("service-id", req.ServiceID),
		zap.Any("payload", p),
	)

	res := &airtimedto.ChargeResponse{}
	_, err := a.httpClient.DoRequest(
		ctx, http.MethodPost,
		providerConfig.SDPChargeURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		&res,
	)
	if err != nil {
		err := errors.ErrAirtimeError.Wrap(err,
			"unable to send charge request")
		a.log.Error(ctx, "unable to send charge request", zap.Error(err))
		return nil, err
	}

	if res != nil && res.Body != nil && res.Body.Fault != nil {
		err := errors.ErrAirtimeError.New(res.Body.Fault.Faultstring)
		a.log.Error(ctx, "airtime error", zap.Error(err))
		return res, err
	}
	return res, nil
}
