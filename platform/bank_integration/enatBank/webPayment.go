package enatbank

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/platform/utils"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (e *enatBank) WebPay(ctx context.Context, param enatbank.WebPay) (*enatbank.WebPayResponse, error) {

	param.MerchantCode = e.paymentConfig.MerchantCode
	param.ConversationID = utils.GenerateConversationID()

	facilitationFee, err := decimal.NewFromString(e.paymentConfig.FacilitationFee)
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
	param.MerchantCode = e.paymentConfig.MerchantCode
	payload, err := json.Marshal(param)
	if err != nil {
		err = errors.ErrEnatBankError.Wrap(err, "invalid json marshal input")
		e.log.Error(ctx, "invalid json marshal input", zap.Any("param", param), zap.Error(err))
		return nil, err
	}

	webPayres := &enatbank.WebPayResponse{}
	if _, err := e.httpclient.DoRequest(
		ctx,
		http.MethodPost,
		fmt.Sprintf("%s/%s", e.paymentConfig.BaseURL, e.paymentConfig.WebPath),
		"",
		func(r *http.Request) {
			r.Header.Add("Authorization", e.paymentConfig.TransactionAuthorization)
			r.Header.Set("Content-Type", "application/json")
			r.Header["MCODE"] = []string{e.paymentConfig.MerchantCode}
		},
		payload,
		webPayres,
	); err != nil {
		err = errors.ErrEnatBankError.Wrap(err, "invalid input")
		e.log.Error(ctx, "Response Error", zap.Error(err))
		return nil, err
	}

	if webPayres.ErrorCode != 0 {
		err := errors.ErrEnatBankError.New(webPayres.ErrorDescription)
		e.log.Error(ctx, webPayres.ErrorDescription, zap.Error(err))
		return nil, err
	}

	return webPayres, nil
}
