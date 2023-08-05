package amharabank

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"paymentgateway/internal/constant/model/dto"
	amharabank "paymentgateway/internal/constant/model/dto/bank_models/amhara_bank"

	"go.uber.org/zap"
)

func (a *amharaBank) MakeTransaction(ctx context.Context,
	pi dto.PaymentIntent,
	cpm dto.CustomerPayment,
	cc dto.CustomerConsent) (*amharabank.MakeTransactionResponseData, error) {

	if !a.CheckToken(ctx) {
		if err := a.Authenticate(ctx); err != nil {
			return nil, err
		}
	}

	mrq := amharabank.MakeTransactionRequest{
		OTP:                   cc.OTP,
		OrderID:               cpm.OrderID,
		CustomerAccountNumber: cpm.CustomerPaymentMethod.AccountNumber,
		OrderAmount:           pi.Amount.InexactFloat64(),
		CustomerPhoneNumber:   pi.Customer.PhoneNumber,
		Token:                 a.token,
	}

	mres := amharabank.MakeTransactionResponse{}

	url := a.config.BaseURL + a.config.MakeTransactionPath

	p, err := json.Marshal(&mrq)
	if err != nil {
		errX := a.errorsp.WrapError(context.Background(), a.log, dto.ErrorParams{
			Error:    err,
			Msg:      "error occurred on amhara bank make transaction payload marshalling",
			ErrType:  dto.ErrAmharaBankClientError,
			LogLevel: dto.FATAL,
		})
		a.log.Error(ctx, "Amhara Bank Platform Error:", zap.Error(errX))
		return nil, errX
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
		mres,
		nil,
	); err != nil {
		errX := a.errorsp.WrapError(context.Background(), a.log, dto.ErrorParams{
			Error:    err,
			Msg:      "error occurred on amhara bank transaction validation request",
			ErrType:  dto.ErrAmharaBankClientError,
			LogLevel: dto.FATAL,
		})
		a.log.Error(ctx, "Amhara Bank Platform Error:", zap.Error(errX))
		return nil, errX
	}

	if mres.ResponseCode != http.StatusOK {
		errX := a.errorsp.WrapError(context.Background(), a.log, dto.ErrorParams{
			Error:    errors.New("amhara bank rejected transaction request"),
			Msg:      "Amhara bank rejected transaction request",
			ErrType:  dto.ErrAmharaBankClientError,
			LogLevel: dto.FATAL,
		})
		a.log.Error(ctx, "Amhara Bank Platform Error:",
			zap.Error(errX),
			zap.Any("response", mres),
			zap.Any("request", mrq))

		return nil, errX
	}

	return mres.Data, nil
}

func (a *amharaBank) ValidateTransaction(ctx context.Context,
	pi dto.PaymentIntent,
	cpm dto.CustomerPayment) error {
	if !a.CheckToken(ctx) {
		if err := a.Authenticate(ctx); err != nil {
			return err
		}
	}

	vrq := amharabank.ValidateTransactionRequest{
		OrderID:               cpm.OrderID,
		CustomerAccountNumber: cpm.CustomerPaymentMethod.AccountNumber,
		OrderAmount:           pi.Amount.InexactFloat64(),
		CustomerPhoneNumber:   pi.Customer.PhoneNumber,
		Token:                 a.token,
	}

	vres := amharabank.ValidateTransactionResponse{}

	url := a.config.BaseURL + a.config.ValidateTransactionPath

	p, err := json.Marshal(&vrq)
	if err != nil {
		errX := a.errorsp.WrapError(context.Background(), a.log, dto.ErrorParams{
			Error:    err,
			Msg:      "error occurred on amhara bank transaction validation payload marshalling",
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
		vres,
		nil,
	); err != nil {
		errX := a.errorsp.WrapError(context.Background(), a.log, dto.ErrorParams{
			Error:    err,
			Msg:      "error occurred on amhara bank transaction validation request",
			ErrType:  dto.ErrAmharaBankClientError,
			LogLevel: dto.FATAL,
		})
		a.log.Error(ctx, "Amhara Bank Platform Error:", zap.Error(errX))
		return errX
	}

	if vres.ResponseCode != http.StatusOK {
		errX := a.errorsp.WrapError(context.Background(), a.log, dto.ErrorParams{
			Error:    err,
			Msg:      "error occurred on amhara bank transaction validation response decoding",
			ErrType:  dto.ErrAmharaBankClientError,
			LogLevel: dto.FATAL,
		})
		a.log.Error(ctx, "Amhara Bank Platform Error:", zap.Error(errX))

		return errX
	}

	return nil
}
