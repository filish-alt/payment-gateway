package amharabank

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"

	amharabank "paymentgateway/internal/constant/model/dto/BankIntegration/amhara_bank"

	"go.uber.org/zap"
)

func (a *amharaBank) MakeTransaction(ctx context.Context,
	pi dto.PaymentIntent,
	cpm dto.CustomerPayment,
	cc dto.CustomerConsent) (*amharabank.MakeTransactionResponseData, error) {

	if err := a.Authenticate(ctx); err != nil {
		return nil, err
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
		err = errors.ErrAmharaBankClientError.Wrap(err,
			"unable to initiate payment process")
		a.log.Error(ctx, "error during make transaction payload marshalling", zap.Error(err))
		return nil, err
	}
	payload := bytes.NewBuffer([]byte(p))

	_, err = a.httpClient.DoRequest(
		ctx, http.MethodPost,
		url,
		"application/json",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "application/json")
		},
		payload,
		mres,
	)

	if err != nil {
		err = errors.ErrAmharaBankClientError.Wrap(err,
			"unable to initiate payment process")
		a.log.Error(ctx, "unable to send make transaction request to amhara bank", zap.Error(err))
		return nil, err
	}

	if mres.ResponseCode != http.StatusOK {
		err := errors.ErrAmharaBankClientError.New("unable to process payment")
		a.log.Error(ctx,
			"amhara bank reject make transaction request",
			zap.Error(err),
			zap.Any("response", mres),
			zap.Any("request", mrq))

		return nil, err
	}

	return mres.Data, nil
}

func (a *amharaBank) ValidateTransaction(ctx context.Context,
	pi dto.PaymentIntent,
	cpm dto.CustomerPayment) error {

	if err := a.Authenticate(ctx); err != nil {
		return err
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
		err = errors.ErrAmharaBankClientError.Wrap(err, "unable to process payment")
		a.log.Error(ctx, "error during validate transaction payload marshalling", zap.Error(err))
		return err
	}

	payload := bytes.NewBuffer([]byte(p))
	_, err = a.httpClient.DoRequest(
		ctx,
		http.MethodPost,
		url,
		"application/json",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "application/json")
		},
		payload,
		vres,
	)
	if err != nil {
		err = errors.ErrAmharaBankClientError.Wrap(err, "unable to process payment")
		a.log.Error(ctx, "unable to send validate transaction request to amhara bank", zap.Error(err))
		return err
	}

	if vres.ResponseCode != http.StatusOK {
		err = errors.ErrAmharaBankClientError.Wrap(err, "unable to process payment")
		a.log.Error(ctx,
			"amhara bank reject validate transaction request",
			zap.Any("response", vres),
			zap.Any("request", vrq))

		return err
	}

	return nil
}
