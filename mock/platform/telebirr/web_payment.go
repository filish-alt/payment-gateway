package telebirr

import (
	"context"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"
)

func (t *TeleBirr) C2BWebPayment(ctx context.Context,
	_ telebirr.C2BCreateOrderRequest, _ *state.TLConfig) (string, error) {

	return t.paymentConfig.C2BWebCheckOut.WebBaseUrl + "version=0.1&type=Checkout", nil
}
