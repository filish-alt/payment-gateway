package amharabank

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"time"

	"paymentgateway/internal/constant/errors"
	amharabank "paymentgateway/internal/constant/model/dto/bank_models/amhara_bank"

	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
)

func (a *amharaBank) Authenticate(ctx context.Context) error {
	a.log.Named("Amhara Bank Platform").Info(ctx, "calling amhara bank authenticate")
	lrq := amharabank.LoginRequest{
		Username: a.config.UserName,
		Password: a.config.Password,
	}

	lres := amharabank.LoginResponse{}

	url := a.config.BaseURL + a.config.AuthenticatePath

	p, err := json.Marshal(&lrq)
	if err != nil {
		err = errors.ErrAmharaBankClientError.Wrap(err,
			"error occurred on amhara bank authentication payload marshalling")
		a.log.Named("Amhara Bank Platform").Error(ctx, "Amhara Bank Platform Error:", zap.Error(err))
		return err
	}

	payload := bytes.NewBuffer([]byte(p))
	if err := a.httpClient.DoRequest(
		ctx, http.MethodPost,
		url,
		"application/json",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "application/json")
		},
		payload,
		lres,
		nil,
	); err != nil {
		err = errors.ErrAmharaBankClientError.Wrap(err,
			"error occurred on amhara bank authentication request",
		)
		a.log.Named("Amhara Bank Platform").Error(ctx, "Amhara Bank Platform Error:", zap.Error(err))

		return err
	}

	if lres.ResponseCode != http.StatusOK {
		err = errors.ErrAmharaBankClientError.New("Amhara Bank rejected authentication the credentials")
		a.log.Named("Amhara Bank Platform").Warn(ctx,
			"Amhara Bank rejected the credentials",
			zap.Any("response", lres),
			zap.Any("request", lrq),
			zap.Error(err))
		return err
	}

	a.token = lres.Token

	return nil
}

// return true if the token is valid for sending a request
func (a *amharaBank) CheckToken(ctx context.Context) bool {
	if a.token == "" {
		return false
	}

	// Create a new parser.
	parser := jwt.NewParser(jwt.WithoutClaimsValidation())

	claims := &jwt.RegisteredClaims{}

	_, _, err := parser.ParseUnverified(a.token, claims)
	if err != nil {
		err = errors.ErrAmharaBankClientError.Wrap(err,
			"error occurred on parsing amhara bank jwt token")
		a.log.Named("Amhara Bank Platform").Error(ctx, "Amhara Bank Platform Error:", zap.Error(err))
		return false
	}

	tr, err := claims.GetExpirationTime()
	if err != nil {
		err = errors.ErrAmharaBankClientError.Wrap(err,
			"error occurred on amhara bank getting token expiration time")
		a.log.Named("Amhara Bank Platform").Error(ctx, "Amhara Bank Platform Error:", zap.Error(err))
		return false
	}

	expT := int64(time.Since(tr.Time).Minutes())
	if expT >= 5 {
		return false
	}

	return true
}
