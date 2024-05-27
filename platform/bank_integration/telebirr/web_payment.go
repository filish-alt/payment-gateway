package telebirr

import (
	"context"
	"encoding/json"
	"fmt"
	"io"

	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"

	"go.uber.org/zap"
)

func (t *TeleBirr) C2BWebPayment(ctx context.Context,
	payload telebirr.C2BCreateOrderRequest,
	providerConfig *state.TLConfig) (string, error) {

	t.log.Info(ctx,
		"payload sent to telebirr",
		zap.String("payload-action", "ToTradeWeb"),
		zap.String("payload-id", payload.BizContent.MerchOrderID),
	)

	if providerConfig == nil {
		providerConfig = &t.paymentConfig
	}

	return t.CreateOrder(ctx, providerConfig, payload)
}

func (t *TeleBirr) ApplyFabricToken(ctx context.Context, providerConfig *state.TLConfig) (*telebirr.AuthResult, error) {

	res := telebirr.AuthResult{}
	resp, err := t.httpClient.DoRequest(
		ctx,
		http.MethodPost,
		t.paymentConfig.C2BWebCheckOut.BaseUrl+"/payment/v1/token",
		"",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("X-APP-Key", t.paymentConfig.C2BWebCheckOut.FabricAppID)

		},
		map[string]string{"appSecret": t.paymentConfig.C2BWebCheckOut.AppSecret},
		&res,
	)

	if err != nil {
		err := errors.ErrTelebirrError.Wrap(err, "unable to send cancel ddm request")
		t.log.Error(ctx, "unable to send cancel ddm request", zap.Error(err))
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		err := errors.ErrTelebirrError.New("unable to get token")
		t.log.Error(ctx, "unable to get the token", zap.Error(err))
		return nil, err
	}

	return &res, nil
}

func (t *TeleBirr) CreateOrder(ctx context.Context, providerConfig *state.TLConfig, payload telebirr.C2BCreateOrderRequest) (string, error) {
	auth, err := t.ApplyFabricToken(ctx, providerConfig)
	if err != nil {
		return "", err
	}

	reqObject, err := t.CreateRequestObject(ctx, providerConfig, payload)
	if err != nil {
		return "", err
	}

	res := telebirr.CreateOrderResponse{}
	resp, err := t.httpClient.DoRequest(
		ctx,
		http.MethodPost,
		t.paymentConfig.C2BWebCheckOut.BaseUrl+"/payment/v1/merchant/preOrder",
		"application/json",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("X-APP-Key", t.paymentConfig.C2BWebCheckOut.FabricAppID)
			r.Header.Set("Authorization", auth.Token)
		},
		*reqObject,
		&res,
	)

	if err != nil {
		err := errors.ErrTelebirrError.Wrap(err, "unable to send cancel ddm request")
		t.log.Error(ctx, "unable to send cancel ddm request", zap.Error(err))
		return "", err
	}

	if resp.StatusCode != http.StatusOK {
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			err := errors.ErrTelebirrError.New("unable to read the error response")
			t.log.Error(ctx, "unable to read the error response", zap.Error(err))
			return "", err
		}

		errResponse := telebirr.C2BErrorResponse{}
		if err := json.Unmarshal(body, &errResponse); err != nil {
			err := errors.ErrTelebirrError.New("unable to marshall the error response")
			t.log.Error(ctx, "unable to marshall the error response", zap.Error(err))
			return "", err
		}

		err = errors.ErrTelebirrError.New(errResponse.ErrorMsg + " " + errResponse.ExceptionInfo + " " + errResponse.ErrorSolution)
		t.log.Error(ctx, errResponse.ExceptionInfo, zap.Error(err))
		return "", err
	}

	if res.Code != "0" {
		err := errors.ErrTelebirrError.New(res.Msg)
		t.log.Error(ctx, res.Msg, zap.Error(err))
		return "", err
	}

	rawRequest, err := t.CreateRawRequest(ctx, providerConfig, res.BizContent.PrePayID)
	if err != nil {
		return "", err
	}

	return t.paymentConfig.C2BWebCheckOut.WebBaseUrl + rawRequest + "&version=1.0&trade_type=Checkout", nil
}

func (t *TeleBirr) CreateRequestObject(ctx context.Context, providerConfig *state.TLConfig, payload telebirr.C2BCreateOrderRequest) (*telebirr.C2BCreateOrderRequest, error) {
	biz := telebirr.BizContent{
		NotifyURL:      t.paymentConfig.C2BWebCheckOut.NotifyURL,
		TradeType:      t.paymentConfig.C2BWebCheckOut.TradeType,
		AppID:          t.paymentConfig.C2BWebCheckOut.MerchantAppID,
		MerchCode:      t.paymentConfig.C2BWebCheckOut.MerchantCode,
		MerchOrderID:   payload.BizContent.MerchOrderID,
		Title:          payload.BizContent.Title,
		TotalAmount:    payload.BizContent.TotalAmount,
		TransCurrency:  "ETB",
		TimeoutExpress: t.paymentConfig.C2BWebCheckOut.TimeoutExpress,
		RedirectURL:    payload.BizContent.RedirectURL,
		CallbackInfo:   payload.BizContent.CallbackInfo,
	}

	req := telebirr.C2BCreateOrderRequest{
		Timestamp:  payload.Timestamp,
		NonceStr:   payload.NonceStr,
		Method:     "payment.preorder",
		Version:    "1.0",
		BizContent: biz,
	}

	sign, err := t.signRequestObject(ctx, providerConfig.C2BWebCheckOut.PrivateKey, req)
	if err != nil {
		return nil, err
	}

	req.Sign = sign
	req.SignType = "SHA256WithRSA"
	return &req, nil
}

func (t *TeleBirr) CreateRawRequest(ctx context.Context, providerConfig *state.TLConfig, prepayId string) (string, error) {
	timestamp := createTimeStamp()
	nonceStr := createNonceStr(32)
	reMap := telebirr.C2BRawRequest{
		AppId:     t.paymentConfig.C2BWebCheckOut.MerchantAppID,
		MerchCode: t.paymentConfig.C2BWebCheckOut.MerchantCode,
		NonceStr:  nonceStr,
		PrepayId:  prepayId,
		Timestamp: timestamp,
	}

	sign, err := t.signRequestObject(ctx, providerConfig.C2BWebCheckOut.PrivateKey, reMap)
	if err != nil {
		return "", err
	}

	rawRequest := fmt.Sprintf("appid=%s&merch_code=%s&nonce_str=%s&prepay_id=%s&timestamp=%s&sign=%s&sign_type=SHA256WithRSA",
		t.paymentConfig.C2BWebCheckOut.MerchantAppID, t.paymentConfig.C2BWebCheckOut.MerchantCode, nonceStr, prepayId, timestamp, sign)

	return rawRequest, nil
}
