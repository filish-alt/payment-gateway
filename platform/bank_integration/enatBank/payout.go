package enatbank

import (
	"context"
	"crypto/md5" //nolint:gosec
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/state"
	"strings"

	"go.uber.org/zap"
)

func (e *enatBank) Payout(ctx context.Context, param enatbank.PayOut,
	providerConfig *state.EnatBankConfig) (*enatbank.CashoutRequestResponse, error) {
	if providerConfig == nil {
		providerConfig = &e.paymentConfig
	}

	payload := enatbank.CashOutRequest{
		RequestID:     param.ID,
		TransactionID: param.TransactionID,
		SourceAccount: providerConfig.SourceAccount,
		Amount:        param.Amount,
		CreditLists: []enatbank.CreditList{
			{
				Account:   param.Amount.String(),
				Amount:    param.Amount,
				Narration: fmt.Sprintf("B2C payment with ID %s", param.ID.String()),
			},
		},
	}

	hash, err := json.Marshal(payload)
	if err != nil {
		err := errors.ErrEnatBankError.Wrap(err, "error when unmarshalling cashout request")
		e.log.Error(ctx, "error when unmarshalling cashout request", zap.Error(err))

		return nil, err
	}

	h := strings.ToUpper(fmt.Sprintf("%x", md5.Sum([]byte(string(hash)+providerConfig.SignKey)))) //nolint:gosec

	resp := enatbank.CashoutRequestResponse{}

	res, err := e.httpclient.DoRequest(
		ctx,
		http.MethodPost,
		fmt.Sprintf("%s/%s", providerConfig.BaseURL, providerConfig.PaymentRequestURL),
		"",
		func(r *http.Request) {
			r.Header.Set("Authorization", providerConfig.CashoutAuthorization)
			r.Header.Set("Content-Type", "application/json")
			r.Header["MCODE"] = []string{providerConfig.MerchantCode}
			r.Header["HMAC"] = []string{h}
		},
		payload,
		&resp,
	)
	if err != nil {
		err := errors.ErrEnatBankError.Wrap(err, "unable to create cashout request for enat bank")
		e.log.Error(ctx, "unable to create cashout request for enat bank", zap.Error(err))

		return nil, err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			e.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if resp.RespCode != "0" {
		err := errors.ErrEnatBankError.New(resp.RespDesc)
		e.log.Error(ctx, resp.RespDesc, zap.Error(err))

		return nil, err
	}

	return &resp, nil
}
