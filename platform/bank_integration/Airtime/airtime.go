package airtime

import (
	"context"
	"crypto/md5"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	airtimedto "paymentgateway/internal/constant/model/dto/BankIntegration/airtime"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform/utils"
	"strings"

	"go.uber.org/zap"
)

func (a *airtime) AirtimeChargeRequest(ctx context.Context,
	conf state.AirtimeConfig) (*airtimedto.AirtimeChargeResponse, error) {
	ackString := strings.ReplaceAll(conf.AcknowledgmentID, "-", "")[:30]
	t := utils.GenerateTime()
	password := conf.SpID + conf.SpPassword + t
	md5p := fmt.Sprintf("%+x", md5.Sum([]byte(password)))
	p := fmt.Sprintf(airtimedto.ChargeRequest,
		conf.SpID,
		md5p,
		conf.ServiceID,
		t,
		conf.MSISDN,
		conf.MSISDN,
		conf.MSISDN,
		"Subscription payment",
		conf.Currency,
		conf.Amount,
		conf.ChargeCode,
		ackString)
	payload := []byte(p)

	a.log.Info(ctx,
		"payload sent to telebirr",
		zap.String("payload-action", "CreatDDM"),
		zap.String("service-id", conf.ServiceID),
		zap.Any("payload", p),
	)

	res := &airtimedto.AirtimeChargeResponse{}
	_, err := a.httpClient.DoRequest(
		ctx, http.MethodPost,
		conf.SDPChargeURL,
		"text/xml",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/xml")
		},
		payload,
		&res,
	)
	if err != nil {
		err := errors.ErrTelebirrError.Wrap(err,
			"unable to send create DDM request")
		a.log.Error(ctx, "unable to send create DDM request", zap.Error(err))
		return nil, err
	}

	if res != nil && res.Body != nil && res.Body.Fault != nil {
		err := errors.ErrAirtimeError.New(res.Body.Fault.Faultstring)
		a.log.Error(ctx, "telebirr error", zap.Error(err))
		return res, err
	}
	return res, nil
}
