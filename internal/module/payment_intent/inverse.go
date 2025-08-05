package paymentintent

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/platform/hash"

	"go.uber.org/zap"
)

func (a *paymentIntent) ValidatePIN(ctx context.Context, ssoID, pin string) error {
	if pin == "" {
		err := errors.ErrAuthError.New("PIN is required")
		a.logger.Error(ctx, "PIN is missing during validation", zap.String("sso_id", ssoID), zap.Error(err))

		return err
	}

	pinData, err := a.userPersistence.GetUserPinData(ctx, ssoID)
	if err != nil {
		return err
	}

	if !pinData.HasPin {
		err := errors.ErrAuthError.New("PIN has not been set for this account")

		a.logger.Warn(ctx, "PIN validation attempt for user without PIN", zap.String("sso_id", ssoID))

		return err
	}

	if !hash.CheckPasswordHash(pin, pinData.HashedPin) {
		err := errors.ErrAuthError.New("Invalid PIN. Please try again.")

		a.logger.Warn(ctx, "Incorrect PIN entered", zap.String("sso_id", ssoID))

		return err
	}

	return nil
}
