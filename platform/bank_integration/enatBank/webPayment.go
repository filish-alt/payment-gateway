package enatbank

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"

	"time"

	"go.uber.org/zap"
)

func (wPy enatBank) GenerateConversationID() string {
	rand.Seed(time.Now().Unix())
	timestamp := time.Now().Format(constant.ENAT_BANK_CONVERSATION_ID_FORMAT)
	now := time.Now()
	r := now.Hour() + now.Minute() + 1
	conversationID := fmt.Sprintf("%v%v%v", "RIDE", timestamp, rand.Intn(r))

	return conversationID
}

func (e *enatBank) WebPay(ctx context.Context, param enatbank.WebPay) (*enatbank.WebPayResponse, error) {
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
