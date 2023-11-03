package amharabank

import (
	"context"
	"net/http"

	"paymentgateway/internal/constant/errors"
	amharabank "paymentgateway/internal/constant/model/dto/BankIntegration/amhara_bank"

	"go.uber.org/zap"
)

func (a *amharaBank) Authenticate(ctx context.Context) error {
	a.log.Info(ctx, "calling amhara bank authenticate")

	lrq := amharabank.LoginRequest{
		Username: a.config.UserName,
		Password: a.config.Password,
	}

	lres := amharabank.LoginResponse{}

	url := a.config.BaseURL + a.config.AuthenticatePath

	_, err := a.httpClient.DoRequest(
		ctx, http.MethodPost,
		url,
		"application/json",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "application/json")
		},
		lrq,
		lres,
	)
	if err != nil {
		err = errors.ErrAmharaBankClientError.Wrap(err,
			"unable to initiate payment process",
		)
		a.log.Error(ctx, "unable to build auth request", zap.Error(err))

		return err
	}

	if lres.ResponseCode != http.StatusOK {
		err := errors.ErrAmharaBankClientError.New("unable to initiate payment process")
		a.log.Warn(ctx,
			"Amhara Bank rejected the credentials",
			zap.Any("response", lres),
			zap.Any("request", lrq),
			zap.Error(err))
		return err
	}

	a.token = lres.Token

	return nil
}
