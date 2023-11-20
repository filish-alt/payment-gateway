package telebirr

import (
	"context"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"

	"go.uber.org/zap"
)

func (t *TeleBirr) ToTradeWeb(ctx context.Context,
	payload telebirr.ToTradeWebData) (*telebirr.ToTradeWebResponse, error) {

	payload.AppKey = t.paymentConfig.TradeWeb.AppKey
	payload.AppID = t.paymentConfig.TradeWeb.AppID
	payload.ShortCode = t.paymentConfig.TradeWeb.ShortCode
	sign, err := t.sign(payload)
	if err != nil {
		return nil, err
	}
	ussd, err := t.Encrypt(payload)
	if err != nil {
		return nil, errors.ErrTelebirrInvalidRequest.Wrap(err, "to trade web:")
	}
	req := telebirr.Request{
		AppID: t.paymentConfig.TradeWeb.AppID,
		Sign:  sign,
		USSD:  ussd,
	}
	response := &telebirr.ToTradeWebResponse{}
	_, err = t.httpClient.DoRequest(
		context.Background(),
		http.MethodPost,
		fmt.Sprintf("%s%s", t.paymentConfig.TradeWeb.BaseURL,
			t.paymentConfig.TradeWeb.ToTradeWebPay),
		"application/json",
		nil,
		req,
		response,
	)
	if err != nil {
		err := errors.ErrTelebirrError.Wrap(err, "unable to send trade web request")
		t.log.Error(ctx, "unable to send trade web request", zap.Error(err))
		return nil, err
	}

	return response, nil
}

func (t *TeleBirr) ToTradeMobile(ctx context.Context,
	payload telebirr.ToTradeMobileData) (*telebirr.ToTradeMobileResponse, error) {

	payload.AppKey = t.paymentConfig.TradeWeb.AppKey
	payload.AppID = t.paymentConfig.TradeWeb.AppID
	payload.ShortCode = t.paymentConfig.TradeWeb.ShortCode
	sign, err := t.sign(payload)
	if err != nil {
		return nil, err
	}
	ussd, err := t.Encrypt(payload)
	if err != nil {
		return nil, err
	}
	req := telebirr.Request{
		AppID: t.paymentConfig.TradeWeb.AppID,
		Sign:  sign,
		USSD:  ussd,
	}
	response := &telebirr.ToTradeMobileResponse{}
	_, err = t.httpClient.DoRequest(
		context.Background(),
		http.MethodPost,
		fmt.Sprintf("%s%s", t.paymentConfig.TradeWeb.BaseURL,
			t.paymentConfig.TradeWeb.ToTradeWebPay),
		"application/json",
		nil,
		req,
		response,
	)
	if err != nil {
		err := errors.ErrTelebirrError.Wrap(err, "unable to send trade web request")
		t.log.Error(ctx, "unable to send trade web request", zap.Error(err))
		return nil, err
	}

	return response, nil
}
