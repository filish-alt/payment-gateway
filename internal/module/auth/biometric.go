package auth

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"

	"go.uber.org/zap"
)

func (a *auth) GenerateEnrollChallenge(ctx context.Context,
	ssoID string) (*dto.EnrollBiometricChallenge, error) {
	// Generate secure random challenge
	challenge, err := a.GenerateEnrollBiometricChallenge(ctx, ssoID)
	if err != nil {
		return nil, err
	}

	return challenge, nil
}

func (a *auth) EnrollBiometricDevice(ctx context.Context, ssoID string,
	clientInfo dto.ClientInfo, param dto.EnrollBiometricRequest) (*dto.BiometricDevice, error) {
	param.DeviceID = clientInfo.DeviceFingerprint
	if err := param.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		a.logger.Error(ctx, "invalid input", zap.Error(err))

		return nil, err
	}

	return a.userPersistence.UpsertBiometricDevice(ctx, ssoID, clientInfo, param)
}

func (a *auth) GenerateLoginChallenge(ctx context.Context,
	ssoID string, clientInfo dto.ClientInfo) (*dto.LoginBiometricChallenge, error) {
	if clientInfo.DeviceFingerprint == "" {
		err := errors.ErrInvalidUserInput.New("device id is required")
		a.logger.Error(ctx, "invalid input", zap.Error(err))

		return nil, err
	}
	// Generate secure random challenge
	challenge, err := a.GenerateLoginBiometricChallenge(ctx, ssoID, clientInfo)
	if err != nil {
		return nil, err
	}

	return challenge, nil
}
