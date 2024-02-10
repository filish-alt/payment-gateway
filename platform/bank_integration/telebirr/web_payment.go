package telebirr

import (
	"context"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"

	"go.uber.org/zap"
)

func (t *TeleBirr) ToTradeWeb(ctx context.Context,
	payload telebirr.ToTradeWebData,
	providerConfig *state.TLConfig) (*telebirr.ToTradeWebResponse, error) {
	if err := payload.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "required fields missing")
		t.log.Error(ctx, "required fields missing", zap.Error(err))
		return nil, err
	}

	t.log.Info(ctx,
		"payload sent to telebirr",
		zap.String("payload-action", "ToTradeWeb"),
		zap.String("payload-id", payload.OutTradeNo),
		zap.String("payload", payload.String()),
	)

	if providerConfig == nil {
		providerConfig = &t.paymentConfig
	}

	payload.AppKey = providerConfig.TradeWeb.AppKey
	payload.AppID = providerConfig.TradeWeb.AppID
	payload.ShortCode = providerConfig.TradeWeb.ShortCode
	payload.NotifyURL = fmt.Sprintf(providerConfig.TradeWeb.ToTradeResultURL,
		payload.OutTradeNo)
	payload.ReceiveName = providerConfig.TradeWeb.MerchantName
	payload.TimeoutExpress = providerConfig.TradeWeb.WebTimeOut
	sign, err := t.sign(payload)
	if err != nil {
		return nil, err
	}
	ussd, err := t.Encrypt(payload, providerConfig)
	if err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "unable to encrypt payload")
		t.log.Error(ctx, "unable to encrypt payload", zap.Error(err))
		return nil, err
	}

	response := &telebirr.ToTradeWebResponse{}
	_, err = t.httpClient.DoRequest(
		context.Background(),
		http.MethodPost,
		fmt.Sprintf("%s%s", providerConfig.TradeWeb.BaseURL,
			providerConfig.TradeWeb.ToTradeWebPay),
		"application/json",
		nil,
		telebirr.Request{
			AppID: providerConfig.TradeWeb.AppID,
			Sign:  sign,
			USSD:  ussd,
		},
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
