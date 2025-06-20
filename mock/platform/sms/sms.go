package sms

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/state"

	"go.uber.org/zap"
)

func (s *sms) Send(ctx context.Context, msg dto.Message, _ *state.SMSCred) error {
	if err := msg.Validate(); err != nil {
		err := errors.ErrAirtimeInvalidRequest.Wrap(err,
			"All fields are required")
		s.log.Error(ctx, "All fields are required", zap.Error(err))

		return err
	}

	return nil
}
