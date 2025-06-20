package sms

import (
	"context"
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

	if err := msg.Validate(); err != nil {
		err := errors.ErrAirtimeInvalidRequest.Wrap(err,
			"All fields are required")
		s.log.Error(ctx, "All fields are required", zap.Error(err))

		return err
	}

	res, err := s.httpClient.DoRequest(
		ctx,
		http.MethodPost,
		cred.URL,
		"Application/json",
		func(r *http.Request) {
			r.Header.Add("Authorization", "Bearer "+cred.Token)
		},
		msg,
		nil,
	)
	if err != nil {
		s.log.Error(ctx, "Failed to send SMS", zap.Error(err))
		return err
	}

	defer func() {
		err := res.Body.Close()
		if err != nil {
			s.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	return nil
}
