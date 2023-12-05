package mpesa

import (
	"context"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	dto "paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/utils"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (m *mpesa) InitiateOC(ctx context.Context, param dto.MpesaOcInitiate,
	paymentID string) (*dto.MpesaOcInitiateResponse, error) {
	if m.isExpired() {
		if err := m.refresh(ctx); err != nil {
			return nil, err
		}
	}
	if err := param.Validate(); err != nil {
		err := errors.ErrMpesaInvalidRequest.Wrap(err, "required fields missing")
		m.log.Error(ctx, "required fields missing", zap.Error(err))
		return nil, err
	}

	hash, err := utils.GenerateHash(uuid.NewString()+time.Now().String(), 12)
	if err != nil {
		return nil, err
	}

	param.AccountReference = hash
	param.BusinessShortCode = m.config.BusinessShortCode
	param.PartyB = m.config.BusinessShortCode
	param.Password = m.config.Passkey
	param.Timestamp = utils.GenerateTimestamp(time.Now())
	param.TransactionType = m.config.TransactionType
	param.TransactionDesc = m.config.TransactionDesc
	param.CallBackURL = fmt.Sprintf(m.config.OnlineCheckoutCallbackURL,
		paymentID)

	response := dto.MpesaOcInitiateResponse{}

	_, err = m.httpClient.DoRequest(
		ctx, http.MethodPost,
		m.config.OnlineCheckoutInitiateURL,
		"application/json",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("Authorization", "Bearer "+m.AuthToken.Token)
		},
		param,
		&response,
	)
	if err != nil {
		err := errors.ErrMpesaConn.Wrap(err, "unable to initiate the payment process")
		m.log.Error(ctx, "unable to initiate the payment process", zap.Error(err))
		return nil, err
	}
	if response.ResponseCode != "0" {
		err := errors.ErrMpesaConn.New(response.ResponseDescription)
		m.log.Error(ctx,
			"error initiating the payment process",
			zap.Error(err), zap.String("response",
				response.ResponseDescription))
		return nil, err
	}

	return &response, nil
}
