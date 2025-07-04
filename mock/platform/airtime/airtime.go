package airtime

import (
	"context"
	"paymentgateway/internal/constant/errors"
	airtimedto "paymentgateway/internal/constant/model/dto/BankIntegration/airtime"
	"paymentgateway/internal/constant/state"

	"go.uber.org/zap"
)

func (a *airtime) AirtimeChargeRequest(ctx context.Context,
	req airtimedto.ChargeRequestparam,
	_ *state.AirtimeConfig) (*airtimedto.ChargeResponse, error) {
	if err := req.Validate(); err != nil {
		err := errors.ErrAirtimeInvalidRequest.Wrap(err,
			"All fields are required")
		a.log.Error(ctx, "All fields are required", zap.Error(err))

		return nil, err
	}

	res := &airtimedto.ChargeResponse{}

	return res, nil
}
