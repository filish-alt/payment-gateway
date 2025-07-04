package enatbank

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform/utils"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (e *enatBank) WebPay(ctx context.Context, param enatbank.WebPay,
	providerConfig *state.EnatBankConfig) (*enatbank.WebPayResponse, error) {
	if providerConfig == nil {
		providerConfig = &e.paymentConfig
	}

	param.MerchantCode = providerConfig.MerchantCode
	param.ConversationID = utils.GenerateConversationID()

	facilitationFee, err := decimal.NewFromString(providerConfig.FacilitationFee)
	if err != nil || !facilitationFee.IsPositive() {
		err = errors.ErrEnatBankError.Wrap(err, "invalid facilitation fee")
		e.log.Error(ctx, "invalid facilitation fee", zap.Error(err))

		return nil, err
	}

	if err := param.Validate(); err != nil {
		err = errors.ErrEnatBankError.Wrap(err, "invalid input")
		e.log.Error(ctx, "Invalid Input", zap.Any("param", param), zap.Error(err))

		return nil, err
	}

	// add merchant Code tp payload
	param.MerchantCode = providerConfig.MerchantCode

	payload, err := json.Marshal(param)
	if err != nil {
		err = errors.ErrEnatBankError.Wrap(err, "invalid json marshal input")
		e.log.Error(ctx, "invalid json marshal input", zap.Any("param", param), zap.Error(err))

		return nil, err
	}

	webPayres := &enatbank.WebPayResponse{}
	res, err := e.httpclient.DoRequest(
		ctx,
		http.MethodPost,
		fmt.Sprintf("%s/%s", providerConfig.BaseURL, providerConfig.WebPath),
		"",
		func(r *http.Request) {
			r.Header.Add("Authorization", providerConfig.TransactionAuthorization)
			r.Header.Set("Content-Type", "application/json")
			r.Header["MCODE"] = []string{providerConfig.MerchantCode}
		},
		payload,
		webPayres,
	)

	if err != nil {
		err = errors.ErrEnatBankError.Wrap(err, "invalid input")
		e.log.Error(ctx, "Response Error", zap.Error(err))

		return nil, err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			e.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	if webPayres.ErrorCode != 0 {
		err := errors.ErrEnatBankError.New(webPayres.ErrorDescription)
		e.log.Error(ctx, webPayres.ErrorDescription, zap.Error(err))

		return nil, err
	}

	return webPayres, nil
}
