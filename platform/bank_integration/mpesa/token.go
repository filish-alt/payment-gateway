package mpesa

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/platform/utils"
	"strconv"
	"time"

	"go.uber.org/zap"
)

func (m *mpesa) isExpired() bool {
	return m.Expiry.Before(time.Now())
}

func (m *mpesa) refresh(ctx context.Context) error {
	// Logic to refresh token
	response := TokenResponse{}
	res, err := m.httpClient.DoRequest(
		ctx,
		http.MethodGet,
		"https://apisandbox.safaricom.et/v1/token/generate?grant_type=client_credentials",
		"text/json",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "text/json")
			r.Header.Set("Authorization", "Basic "+utils.GenerateBase64EncodedString(m.config.Username+":"+m.config.Password))
		},
		nil,
		&response,
	)
	if err != nil {
		err := errors.ErrMpesaConn.Wrap(err, "unable to refresh the token")
		m.log.Error(ctx, "unable to refresh the token", zap.Error(err))
		return err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			m.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	expiresIn, err := strconv.Atoi(response.ExpiresIn)
	if err != nil {
		return err
	}

	m.AuthToken.Token = response.AccessToken
	m.AuthToken.Expiry = time.Now().Add(time.Second * time.Duration(expiresIn))
	return nil
}
