package amharabank

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"paymentgateway/internal/constant/model/dto"
	amharabank "paymentgateway/internal/constant/model/dto/bank_models/amhara_bank"

	"github.com/golang-jwt/jwt/v5"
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

	p, err := json.Marshal(&lrq)
	if err != nil {
		errX := a.errorsp.WrapError(context.Background(), a.log, dto.ErrorParams{
			Error:    err,
			Msg:      "error occurred on amhara bank authentication payload marshalling",
			ErrType:  dto.ErrAmharaBankClientError,
			LogLevel: dto.FATAL,
		})
		a.log.Error(ctx, "Amhara Bank Platform Error:", zap.Error(errX))
		return errX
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
		errX := a.errorsp.WrapError(ctx, a.log, dto.ErrorParams{
			Error:    err,
			Msg:      "error occurred on amhara bank authentication request",
			ErrType:  dto.ErrAmharaBankClientError,
			LogLevel: dto.ERROR,
		})
		a.log.Error(ctx, "Amhara Bank Platform Error:", zap.Error(errX))

		return errX
	}

	if lres.ResponseCode != http.StatusOK {
		errX := a.errorsp.WrapError(context.Background(), a.log, dto.ErrorParams{
			Error:    errors.New("amhara Bank rejected the credentials"),
			Msg:      "Amhara Bank rejected authentication the credentials",
			ErrType:  dto.ErrAmharaBankClientError,
			LogLevel: dto.FATAL,
		})
		a.log.Warn(ctx,
			"Amhara Bank rejected the credentials",
			zap.Any("response", lres),
			zap.Any("request", lrq),
			zap.Error(errX))
		return errX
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
		errX := a.errorsp.WrapError(context.Background(), a.log, dto.ErrorParams{
			Error:    err,
			Msg:      "error occurred on parsing amhara bank jwt token",
			ErrType:  dto.ErrAmharaBankClientError,
			LogLevel: dto.FATAL,
		})
		a.log.Error(ctx, "Amhara Bank Platform Error:", zap.Error(errX))
		return false
	}

	tr, err := claims.GetExpirationTime()
	if err != nil {
		errX := a.errorsp.WrapError(context.Background(), a.log, dto.ErrorParams{
			Error:    err,
			Msg:      "error occurred on amhara bank getting token expiration time",
			ErrType:  dto.ErrAmharaBankClientError,
			LogLevel: dto.FATAL,
		})
		a.log.Error(ctx, "Amhara Bank Platform Error:", zap.Error(errX))
		return false
	}

	expT := int64(time.Since(tr.Time).Minutes())
	if expT >= 5 {
		return false
	}

	return true
}
