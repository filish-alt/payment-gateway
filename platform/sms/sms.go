package sms

import (
	"context"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/state"

	"go.uber.org/zap"
)

func (s *sms) Send(ctx context.Context, msg dto.Message, cred *state.SMSCred) error {
	if cred == nil {
		cred = &s.config
	}

	fmt.Println("Sending SMS config", *cred)

	if err := msg.Validate(); err != nil {
		err := errors.ErrAirtimeInvalidRequest.Wrap(err,
			"All fields are required")
		s.log.Error(ctx, "All fields are required", zap.Error(err))
		return err
	}

	_, err := s.httpClient.DoRequest(
		ctx,
		http.MethodPost,
		cred.SMSHost,
		"Application/json",
		func(r *http.Request) {
			r.SetBasicAuth(cred.Username, cred.Password)
		},
		msg,
		nil,
	)
	if err != nil {
		s.log.Error(ctx, "Failed to send SMS", zap.Error(err))
		return err
	}

	return nil
}
