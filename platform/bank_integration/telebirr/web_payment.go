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
	payload telebirr.ToTradeWebData,
	tl *telebirr.TLConfig) (*telebirr.ToTradeWebResponse, error) {
	if err := payload.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "required fields missing")
		t.log.Error(ctx, "required fields missing", zap.Error(err))
		return nil, err
	}
	tlconfig := t.paymentConfig
	if tl != nil {
		tlconfig = *tl
	}
	payload.AppKey = tlconfig.TradeWeb.AppKey
	payload.AppID = tlconfig.TradeWeb.AppID
	payload.ShortCode = tlconfig.TradeWeb.ShortCode
	payload.NotifyURL = fmt.Sprintf(tlconfig.TradeWeb.ToTradeResultURL,
		payload.OutTradeNo)
	payload.ReceiveName = tlconfig.TradeWeb.MerchantName
	payload.TimeoutExpress = tlconfig.TradeWeb.WebTimeOut
	sign, err := t.sign(payload)
	if err != nil {
		return nil, err
	}
	ussd, err := t.Encrypt(payload, tl)
	if err != nil {
		return nil, errors.ErrTelebirrInvalidRequest.Wrap(err, "to trade web:")
	}
	req := telebirr.Request{
		AppID: tlconfig.TradeWeb.AppID,
		Sign:  sign,
		USSD:  ussd,
	}
	response := &telebirr.ToTradeWebResponse{}
	_, err = t.httpClient.DoRequest(
		context.Background(),
		http.MethodPost,
		fmt.Sprintf("%s%s", tlconfig.TradeWeb.BaseURL,
			tlconfig.TradeWeb.ToTradeWebPay),
		"application/json",
		nil,
		req,
		response,
	)
	if err != nil {
		err := errors.ErrTelebirrError.Wrap(err,
			"unable to send trade web request")
		t.log.Error(ctx, "unable to send trade web request", zap.Error(err))
		return nil, err
	}
	if response.Code != 0 {
		err := errors.ErrTelebirrError.New("telebirr failed to process trade web request: " +
			response.Message)
		t.log.Error(ctx, "telebirr failed to process trade web request: "+
			response.Message, zap.Error(err))
		return nil, err
	}

	return response, nil
}
