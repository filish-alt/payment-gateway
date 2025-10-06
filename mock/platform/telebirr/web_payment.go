package telebirr

import (
	"context"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"
)

func (t *TeleBirr) C2BWebPayment(_ context.Context,
	_ telebirr.C2BCreateOrderRequest, _ *state.TLConfig) (string, error) {
	return t.paymentConfig.C2BWebCheckOut.WebBaseURL + "version=0.1&type=Checkout", nil
}

func (t *TeleBirr) InitiateUSSDPush(
	ctx context.Context,
	req telebirr.CreateUSSDPushPaymentRequest,
	config *state.TLConfig,
) (*telebirr.USSDPushPaymentResponse, error) {
	return &telebirr.USSDPushPaymentResponse{
		Success:        true,
		ConversationID: req.OriginatorConversationID,
		ResponseCode:   "0",
		ResponseDesc:   "USSD Push initiated successfully",
	}, nil
}
