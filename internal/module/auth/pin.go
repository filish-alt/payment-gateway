package auth

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/hash"
	"paymentgateway/platform/utils"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (a *auth) SetPin(ctx context.Context, ssoID string, param dto.SetPinRequest) error {
	// Validate PIN format
	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")

		a.logger.Error(ctx, "PIN validation failed", zap.String("sso_id", ssoID))

		return err
	}

	// Check if PIN exists
	pinData, err := a.userPersistence.GetUserPinData(ctx, ssoID)
	if err != nil {
		a.logger.Error(ctx, "Failed to retrieve PIN data", zap.String("sso_id", ssoID), zap.Error(err))
		return err
	}

	if pinData.HasPin {
		a.logger.Warn(ctx, "Attempt to set PIN when already exists", zap.String("sso_id", ssoID))
		return errors.ErrBadRequest.New("PIN already set")
	}

	// Check PIN history to prevent reuse
	pinHistory, err := a.userPersistence.GetPinHistory(ctx, ssoID)
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "failed to get PIN history")
		a.logger.Error(ctx, "Failed to retrieve PIN history", zap.String("sso_id", ssoID), zap.Error(err))

		return err
	}

	// Hash the PIN for storage
	pinHash, err := hash.HashingPassword(param.Pin)
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "failed to hash new PIN")
		a.logger.Error(ctx, "PIN hashing failed", zap.String("sso_id", ssoID), zap.Error(err))

		return err
	}

	// Check if new PIN matches any previous PIN
	for _, historyPin := range pinHistory {
		if hash.CheckPasswordHash(param.Pin, historyPin.PinHash) {
			err := errors.ErrBadRequest.New("PIN has been used before. Please choose a different PIN.")

			a.logger.Warn(ctx, "PIN reuse attempt detected", zap.String("sso_id", ssoID))

			return err
		}
	}

	return a.setUserPin(ctx, pinHash, ssoID)
}

func (a *auth) setUserPin(ctx context.Context, pinHash string, ssoID string) error {
	// Store the PIN
	err := a.userPersistence.SetUserPin(ctx, ssoID, pinHash)
	if err != nil {
		return err
	}

	// Add the PIN to history
	return a.userPersistence.AddPinToHistory(ctx, ssoID, pinHash, a.authConfig.TrackedPins)
}

// ResetPin updates an existing PIN after verifying the current PIN
func (a *auth) ResetPin(ctx context.Context, ssoID string, param dto.ResetPinRequest) error {
	if locked, lockData, err := a.IsUserLocked(ctx, ssoID, constant.LockTypePin); err != nil {
		return err
	} else if locked {
		return errors.ErrAuthError.New(
			fmt.Sprintf("Pin reset locked until %v", lockData.LockedUntil.GoString()),
		)
	}

	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")

		a.logger.Error(ctx, "PIN reset validation failed", zap.String("sso_id", ssoID))

		return err
	}

	pinData, err := a.userPersistence.GetUserPinData(ctx, ssoID)
	if err != nil {
		a.logger.Error(ctx, "Failed to retrieve PIN data for reset", zap.String("sso_id", ssoID), zap.Error(err))
		return err
	}

	// Check if PIN is set
	if !pinData.HasPin {
		err := errors.ErrBadRequest.New("Authentication failed")

		a.logger.Warn(ctx, "PIN reset attempt without existing PIN", zap.String("sso_id", ssoID))

		return err
	}

	if !hash.CheckPasswordHash(param.CurrentPin, pinData.HashedPin) {
		if err := a.incrementAttempts(ctx, ssoID, constant.LockTypePin); err != nil {
			a.logger.Error(ctx, "Failed to increment PIN attempts", zap.String("sso_id", ssoID), zap.Error(err))
		}

		a.logger.Warn(ctx, "Invalid current PIN during reset", zap.String("sso_id", ssoID))

		err := errors.ErrBadRequest.New("incorrect current password")

		return err
	}

	// Check PIN history to prevent reuse
	pinHistory, err := a.userPersistence.GetPinHistory(ctx, ssoID)
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "failed to get PIN history")
		a.logger.Error(ctx, "Failed to retrieve PIN history for reset", zap.String("sso_id", ssoID), zap.Error(err))

		return err
	}

	// Check if new PIN matches any previous PIN
	for _, historyPin := range pinHistory {
		if hash.CheckPasswordHash(param.Pin, historyPin.PinHash) {
			err := errors.ErrBadRequest.New("PIN has been used before. Please choose a different PIN.")

			a.logger.Warn(ctx, "PIN reuse attempt during reset", zap.String("sso_id", ssoID))

			return err
		}
	}

	otp := utils.GenerateCustomRandomString(utils.Digits, 4)

	otpHash, err := hash.HashingPassword(otp)
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "failed to hash otp")
		a.logger.Error(ctx, "failed to hash otp", zap.Error(err))

		return err
	}

	pinHash, err := hash.HashingPassword(param.Pin)
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "failed to hash new PIN")
		a.logger.Error(ctx, "failed to hash new PIN", zap.Error(err))

		return err
	}

	key := fmt.Sprintf(constant.ResetPinOtpCacheKey, ssoID)

	if err := a.pinCache.Set(ctx, key, &dto.UpdatePinRequest{
		OTP: otpHash,
		Pin: pinHash,
	}); err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "unable to set cache")
		a.logger.Error(ctx, "error setting otp to cache", zap.Error(err))

		return err
	}

	id, err := uuid.Parse(ssoID)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "invalid id")
		a.logger.Error(ctx, "error while parese user id", zap.Error(err),
			zap.Any("user-id", id))

		return err
	}

	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		a.logger.Error(ctx, "user not authorized", zap.Error(err))

		return err
	}

	sms := dto.Message{
		To: user.Phone,
		Body: fmt.Sprintf(`Your OTP for resetting your password is: %v 
			This OTP is valid for %v minutes. Do not share it with anyone.`,
			otp,
			a.authConfig.PinOtpDuration.Minutes()),
		SmsType: "Unicode",
	}

	if err := a.sms.Send(ctx, sms); err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to send partner merchant admin invitation SMS")
		a.logger.Error(ctx, "failed to send partner merchant admin invitation SMS",
			zap.String("phone", user.Phone),
			zap.Error(err))

		return err
	}

	return nil
}

func (a *auth) ApproveResetPin(ctx context.Context, ssoID string, req dto.ConfirmResetPinRequest) error {
	key := fmt.Sprintf(constant.ResetPinOtpCacheKey, ssoID)

	data, err := a.pinCache.Get(ctx, key)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "unable to get cache")
		a.logger.Error(ctx, "error getting otp to cache", zap.Error(err))

		return err
	}

	if data == nil {
		err := errors.ErrBadRequest.New("PIN reset not initiated or expired")

		a.logger.Error(ctx, "PIN reset not initiated or expired", zap.String("sso_id", ssoID))

		return err
	}

	if !hash.CheckPasswordHash(req.OTP, data.OTP) {
		if err := a.incrementAttempts(ctx, ssoID, constant.LockTypePin); err != nil {
			a.logger.Error(ctx, "Failed to increment PIN attempts", zap.String("sso_id", ssoID), zap.Error(err))
		}

		err := errors.ErrInvalidUserInput.New("Incorrect OTP")
		a.logger.Error(ctx, "Incorrect OTP ", zap.Error(err),
			zap.Any("Otp", data.OTP))

		return err
	}

	if err := a.setUserPin(ctx, data.Pin, ssoID); err != nil {
		return err
	}

	return a.ClearUserSessions(ctx, ssoID)
}

func (a *auth) ForgetPin(ctx context.Context, ssoID string, param dto.SetPinRequest) error {
	if locked, lockData, err := a.IsUserLocked(ctx, ssoID, constant.LockTypePin); err != nil {
		return err
	} else if locked {
		return errors.ErrAuthError.New(
			fmt.Sprintf("Pin reset locked until %v", lockData.LockedUntil.GoString()),
		)
	}

	// Validate PIN format
	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		a.logger.Error(ctx, "invalid input", zap.Error(err))

		return err
	}

	// Check if PIN exists
	pinData, err := a.userPersistence.GetUserPinData(ctx, ssoID)
	if err != nil {
		return err
	}

	// Check if PIN is set
	if !pinData.HasPin {
		err := errors.ErrBadRequest.New("Authentication failed")
		a.logger.Error(ctx, "pin not set", zap.Error(err))

		return err
	}

	// Check PIN history to prevent reuse
	pinHistory, err := a.userPersistence.GetPinHistory(ctx, ssoID)
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "failed to get PIN history")
		a.logger.Error(ctx, "failed to get PIN history", zap.Error(err))

		return err
	}

	// Check if new PIN matches any previous PIN
	for _, historyPin := range pinHistory {
		if hash.CheckPasswordHash(param.Pin, historyPin.PinHash) {
			err := errors.ErrBadRequest.New("PIN has been used before. Please choose a different PIN.")
			a.logger.Error(ctx, "PIN reuse attempt", zap.Error(err))

			return err
		}
	}

	// Hash the PIN for storage
	pinHash, err := hash.HashingPassword(param.Pin)
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "failed to hash new PIN")
		a.logger.Error(ctx, "failed to hash new PIN", zap.Error(err))

		return err
	}

	otp := utils.GenerateCustomRandomString(utils.Digits, 4)

	otpHash, err := hash.HashingPassword(otp)
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "failed to hash otp")
		a.logger.Error(ctx, "failed to hash otp", zap.Error(err))

		return err
	}

	key := fmt.Sprintf(constant.ResetPinOtpCacheKey, ssoID)

	if err := a.pinCache.Set(ctx, key, &dto.UpdatePinRequest{
		OTP: otpHash,
		Pin: pinHash,
	}); err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "unable to set cache")
		a.logger.Error(ctx, "error setting otp to cache", zap.Error(err))

		return err
	}

	id, err := uuid.Parse(ssoID)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "invalid id")
		a.logger.Error(ctx, "error while parese user id", zap.Error(err),
			zap.Any("user-id", id))

		return err
	}

	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		a.logger.Error(ctx, "user not authorized", zap.Error(err))

		return err
	}

	sms := dto.Message{
		To: user.Phone,
		Body: fmt.Sprintf(`Your OTP for resetting your password is: %v 
			This OTP is valid for %v minutes. Do not share it with anyone.`,
			otp,
			a.authConfig.PinOtpDuration.Minutes()),
		SmsType: "Unicode",
	}

	if err := a.sms.Send(ctx, sms); err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to send partner merchant admin invitation SMS")
		a.logger.Error(ctx, "failed to send partner merchant admin invitation SMS",
			zap.String("phone", user.Phone),
			zap.Error(err))

		return err
	}

	return nil
}
