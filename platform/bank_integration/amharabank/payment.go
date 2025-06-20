package amharabank

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/utils"

	amharabank "paymentgateway/internal/constant/model/dto/BankIntegration/amhara_bank"

	"go.uber.org/zap"
)

func (a *amharaBank) MakeTransaction(ctx context.Context,
	pi dto.PaymentIntent,
	cc dto.CustomerConsent) (*amharabank.MakeTransactionResponseData, error) {
	if err := a.Authenticate(ctx); err != nil {
		return nil, err
	}

	hash, err := utils.GenerateHash(pi.ID.String()+pi.CreatedAt.String(), 12)
	if err != nil {
		return nil, err
	}

	mrq := amharabank.MakeTransactionRequest{
		OTP:                   cc.OTP,
		OrderID:               hash,
		CustomerAccountNumber: cc.AccountNumber,
		OrderAmount:           pi.Amount.InexactFloat64(),
		CustomerPhoneNumber:   pi.Customer.PhoneNumber,
		Token:                 a.token,
	}

	p, err := json.Marshal(&mrq)
	if err != nil {
		err = errors.ErrAmharaBankClientError.Wrap(err,
			"unable to initiate payment process")
		a.log.Error(ctx, "error during make transaction payload marshalling", zap.Error(err))

		return nil, err
	}

	mres := &amharabank.MakeTransactionResponse{}
	res, err := a.httpClient.DoRequest(
		ctx, http.MethodPost,
		a.config.BaseURL+a.config.MakeTransactionPath,
		"application/json",
		nil,
		bytes.NewBuffer([]byte(p)),
		mres,
	)

	if err != nil {
		err = errors.ErrAmharaBankClientError.Wrap(err,
			"unable to initiate payment process")
		a.log.Error(ctx, "unable to send make transaction request to amhara bank", zap.Error(err))

		return nil, err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			a.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if mres.ResponseCode != http.StatusOK {
		err := errors.ErrAmharaBankClientError.New(mres.Message)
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
	concent dto.ValidateCustomerConsent) error {
	if err := a.Authenticate(ctx); err != nil {
		return err
	}

	hash, err := utils.GenerateHash(pi.ID.String()+pi.CreatedAt.String(), 12)
	if err != nil {
		return err
	}

	vrq := amharabank.ValidateTransactionRequest{
		OrderID:               hash,
		CustomerAccountNumber: concent.AccountNumber,
		OrderAmount:           pi.Amount.InexactFloat64(),
		CustomerPhoneNumber:   pi.Customer.PhoneNumber,
		Token:                 a.token,
	}

	p, err := json.Marshal(&vrq)
	if err != nil {
		err = errors.ErrAmharaBankClientError.Wrap(err, "unable to process payment")
		a.log.Error(ctx, "error during validate transaction payload marshalling", zap.Error(err))

		return err
	}

	vres := &amharabank.ValidateTransactionResponse{}
	payload := bytes.NewBuffer([]byte(p))

	res, err := a.httpClient.DoRequest(
		ctx,
		http.MethodPost,
		a.config.BaseURL+a.config.ValidateTransactionPath,
		"application/json",
		nil,
		payload,
		vres,
	)

	if err != nil {
		err = errors.ErrAmharaBankClientError.Wrap(err, "unable to process payment")
		a.log.Error(ctx, "unable to send validate transaction request to amhara bank", zap.Error(err))

		return err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			a.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if vres.ResponseCode != http.StatusOK {
		err = errors.ErrAmharaBankClientError.New(vres.Message)
		a.log.Error(ctx,
			"amhara bank reject validate transaction request",
			zap.Any("response", vres),
			zap.Any("request", vrq))

		return err
	}

	return nil
}
