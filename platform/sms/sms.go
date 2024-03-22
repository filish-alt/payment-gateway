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
	providerConfig := s.config
	if cred != nil {
		providerConfig = *cred
	}
	if err := msg.Validate(); err != nil {
		err := errors.ErrAirtimeInvalidRequest.Wrap(err,
			"All fields are required")
		s.log.Error(ctx, "All fields are required", zap.Error(err))
		return err
	}
	_, err := s.httpClient.DoRequest(ctx, http.MethodPost, providerConfig.SMSHost,
		"Application/json", func(r *http.Request) {
			r.SetBasicAuth(providerConfig.Username, providerConfig.Password)
			r.Header.Set("Content-Type", "Application/json")
		}, msg, nil)
	if err != nil {
		s.log.Error(ctx, "Failed to send SMS", zap.Error(err))
		return err
	}
	return nil
}
