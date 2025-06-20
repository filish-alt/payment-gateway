package amharabank

import (
	"context"
	"net/http"

	"paymentgateway/internal/constant/errors"
	amharabank "paymentgateway/internal/constant/model/dto/BankIntegration/amhara_bank"

	"go.uber.org/zap"
)

func (a *amharaBank) Authenticate(ctx context.Context) error {
	lrq := amharabank.LoginRequest{
		Username: a.config.UserName,
		Password: a.config.Password,
	}

	lres := &amharabank.LoginResponse{}
	res, err := a.httpClient.DoRequest(
		ctx,
		http.MethodPost,
		a.config.BaseURL+a.config.AuthenticatePath,
		"application/json",
		nil,
		lrq,
		lres,
	)

	if err != nil {
		err = errors.ErrAmharaBankClientError.Wrap(err,
			"unable to send authentication request",
		)
		a.log.Error(ctx, "unable to build auth request", zap.Error(err))

		return err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			a.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if lres.ResponseCode != http.StatusOK {
		err := errors.ErrAmharaBankClientError.New(lres.Status)
		a.log.Error(ctx,
			lres.Message,
			zap.Any("response", lres),
			zap.Any("request", lrq),
			zap.Error(err))

		return err
	}

	a.token = lres.Token

	return nil
}
