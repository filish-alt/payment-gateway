package mpesa

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	dto "paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/utils"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (m *mpesa) InitiateOC(ctx context.Context) (*dto.MpesaOcInitiateResponse, error) {
	if m.isExpired() {
		if err := m.refresh(ctx); err != nil {
			return nil, err
		}
	}

	hash, err := utils.GenerateHash(uuid.NewString()+time.Now().String(), 12)
	if err != nil {
		return nil, err
	}

	param := dto.MpesaOcInitiate{
		BusinessShortCode: m.config.BusinessShortCode,
		Amount:            10,
		Timestamp:         utils.GenerateTimestamp(time.Now()),
		Password:          m.config.Passkey,
		TransactionType:   "CustomerPayBillOnline",
		PartyA:            "251777713780",
		PartyB:            m.config.BusinessShortCode,
		PhoneNumber:       "251777713780",
		CallBackURL:       m.config.OnlineCheckoutCallbackURL,
		AccountReference:  hash,
		TransactionDesc:   "OnlinePayment",
	}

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
		// Read the response body
		err := errors.ErrMpesaConn.Wrap(err, "error initiating the payment process")
		m.log.Error(ctx, "error initiating the payment process", zap.Error(err))
		return nil, err

	}

	return &response, nil
}
