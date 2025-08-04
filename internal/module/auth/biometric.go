package auth

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"

	"go.uber.org/zap"
)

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
	ssoID string, clientInfo dto.ClientInfo) (*dto.BiometricChallenge, error) {
	// Generate secure random challenge
	challenge, err := a.GenerateBiometricChallenge(ctx, ssoID, clientInfo)
	if err != nil {
		return nil, err
	}

	// Return the challenge
	return challenge, nil
}
