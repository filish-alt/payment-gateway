package telebirr

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"

	"go.uber.org/zap"
)

func (t *TeleBirr) ToTradeWeb(ctx context.Context,
	payload telebirr.ToTradeWebData, _ *state.TLConfig) (*telebirr.ToTradeWebResponse, error) {
	if err := payload.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "required fields missing")
		t.log.Error(ctx, "required fields missing", zap.Error(err))
		return nil, err
	}
	response := &telebirr.ToTradeWebResponse{
		Code:    0,
		Message: "success",
		Data: struct {
			ToPayURL string "json:\"toPayUrl\""
		}{
			ToPayURL: fmt.Sprintf("http://web.google.com/%v", payload.OutTradeNo),
		},
	}
	return response, nil
}

func (t *TeleBirr) ToTradeMobile(ctx context.Context,
	payload telebirr.ToTradeMobileData, _ *state.TLConfig) (*telebirr.ToTradeMobileResponse, error) {
	if err := payload.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "required fields missing")
		t.log.Error(ctx, "required fields missing", zap.Error(err))
		return nil, err
	}
	response := &telebirr.ToTradeMobileResponse{
		Code:    0,
		Message: "success",
		Data: struct {
			ToPayMsg string "json:\"toPayMsg\""
		}{
			ToPayMsg: fmt.Sprintf("http://web.google.com/%v", payload.OutTradeNo),
		}}

	return response, nil
}
