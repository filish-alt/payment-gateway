package auth

import (
	"context"
	"encoding/base64"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"go.uber.org/zap"
)

// WebAuthnManager handles WebAuthn operations with device binding
type WebAuthnManager struct {
	webAuthn     *webauthn.WebAuthn
	logger       *zap.Logger
	sessionStore SessionCacheInterface
	userRepo     UserPersistenceInterface
}

// InitializeWebAuthn initializes the WebAuthn instance
func (a *auth) InitializeWebAuthn() error {
	config := &webauthn.Config{
		RPDisplayName: "Payment Gateway",                                         // Your app name
		RPID:          "localhost",                                               // Should be your domain in production
		RPOrigins:     []string{"https://localhost", "android:apk-key-hash:..."}, // Add your mobile app schemes
		Timeouts: webauthn.TimeoutsConfig{
			Login: webauthn.TimeoutConfig{
				Enforce: true,
				Timeout: a.authConfig.SessionTimeout,
			},
			Registration: webauthn.TimeoutConfig{
				Enforce: true,
				Timeout: a.authConfig.SessionTimeout,
			},
		},
	}

	var err error
	a.webAuthn, err = webauthn.New(config)
	if err != nil {
		return errors.ErrInternalServerError.Wrap(err, "failed to initialize WebAuthn")
	}

	return nil
}

// BeginRegistration starts the WebAuthn registration process
func (a *auth) BeginWebAuthnRegistration(ctx context.Context, ssoID string, clientInfo dto.ClientInfo) (interface{}, error) {
	// Get user details
	user, err := a.userPersistence.GetUserByID(ctx, ssoID)
	if err != nil {
		return nil, err
	}

	// Create WebAuthn user
	webauthnUser := NewWebAuthnUser(user)

	// Get existing biometric device if any (for excluding from new registration)
	existingDevice, err := a.userPersistence.GetUserBiometricData(ctx, ssoID)
	if err == nil && existingDevice != nil {
		// Add existing credential to exclude list
		if err := webauthnUser.AddCredentialFromBiometricDevice(existingDevice); err != nil {
			a.logger.Warn(ctx, "Failed to add existing credential to exclude list", zap.Error(err))
		}
	}

	// Generate registration options
	options, sessionData, err := a.webAuthn.BeginRegistration(webauthnUser)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to begin WebAuthn registration")
		a.logger.Error(ctx, "Failed to begin WebAuthn registration",
			zap.String("sso_id", ssoID),
			zap.String("device_id", clientInfo.DeviceFingerprint),
			zap.Error(err))
		return nil, err
	}

	// Store session data with device binding
	sessionKey := fmt.Sprintf(constant.UserWebAuthnRegistrationSession, ssoID, clientInfo.DeviceFingerprint)
	if err := a.sessionStore.Set(ctx, sessionKey, sessionData); err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to store WebAuthn registration session")
		a.logger.Error(ctx, "Failed to store WebAuthn registration session",
			zap.String("sso_id", ssoID),
			zap.String("device_id", clientInfo.DeviceFingerprint),
			zap.Error(err))
		return nil, err
	}

	return options, nil
}

// FinishRegistration completes the WebAuthn registration process
func (a *auth) FinishWebAuthnRegistration(
	ctx context.Context,
	ssoID string,
	clientInfo dto.ClientInfo,
	deviceName string,
	response interface{},
) (*dto.BiometricDevice, error) {
	// Retrieve session data
	sessionKey := fmt.Sprintf(constant.UserWebAuthnRegistrationSession, ssoID, clientInfo.DeviceFingerprint)
	sessionData, err := a.sessionStore.Get(ctx, sessionKey)
	if err != nil {
		err := errors.ErrAuthError.Wrap(err, "WebAuthn registration session not found or expired")
		a.logger.Error(ctx, "WebAuthn registration session not found",
			zap.String("sso_id", ssoID),
			zap.String("device_id", clientInfo.DeviceFingerprint),
			zap.Error(err))
		return nil, err
	}

	// Get user details
	user, err := a.userPersistence.GetUserByID(ctx, ssoID)
	if err != nil {
		return nil, err
	}

	// Create WebAuthn user
	webauthnUser := NewWebAuthnUser(user)

	// Convert interface{} to proper type
	parsedResponse, err := convertToCredentialCreationResponse(response)
	if err != nil {
		return nil, err
	}

	// Verify the registration
	credential, err := a.webAuthn.CreateCredential(webauthnUser, *sessionData, parsedResponse)
	if err != nil {
		err := errors.ErrAuthError.Wrap(err, "WebAuthn registration verification failed")
		a.logger.Error(ctx, "WebAuthn registration verification failed",
			zap.String("sso_id", ssoID),
			zap.String("device_id", clientInfo.DeviceFingerprint),
			zap.Error(err))
		return nil, err
	}

	// Convert public key to base64 for storage (to maintain compatibility with existing schema)
	publicKeyBase64 := base64.StdEncoding.EncodeToString(credential.PublicKey)

	// Store the credential in existing biometric device table
	enrollRequest := dto.EnrollBiometricRequest{
		DeviceName: deviceName,
		PublicKey:  publicKeyBase64,
	}

	device, err := a.userPersistence.UpsertBiometricDevice(ctx, ssoID, clientInfo, enrollRequest)
	if err != nil {
		return nil, err
	}

	// Clean up session data
	if err := a.sessionStore.Delete(ctx, sessionKey); err != nil {
		a.logger.Warn(ctx, "Failed to cleanup registration session", zap.Error(err))
	}

	a.logger.Info(ctx, "WebAuthn registration completed successfully",
		zap.String("sso_id", ssoID),
		zap.String("device_id", clientInfo.DeviceFingerprint),
		zap.String("device_name", deviceName))

	return device, nil
}

// BeginAuthentication starts the WebAuthn authentication process
func (a *auth) BeginWebAuthnAuthentication(ctx context.Context, ssoID string, clientInfo dto.ClientInfo) (interface{}, error) {
	// Check if user account is locked
	if locked, lockData, err := a.IsUserLocked(ctx, ssoID, constant.LockTypeLogin); err != nil {
		return nil, err
	} else if locked {
		return nil, errors.ErrAuthError.New(
			fmt.Sprintf("Account locked due to login attempts until %v", lockData.LockedUntil.Format(time.DateTime)),
		)
	}

	// Get user details
	user, err := a.userPersistence.GetUserByID(ctx, ssoID)
	if err != nil {
		return nil, err
	}

	// Get user's biometric device (must match device fingerprint)
	biometricDevice, err := a.userPersistence.GetUserBiometricData(ctx, ssoID)
	if err != nil {
		return nil, errors.ErrAuthError.Wrap(err, "no biometric device registered for user")
	}

	// Validate device fingerprint
	if biometricDevice.DeviceID != clientInfo.DeviceFingerprint {
		err := errors.ErrAuthError.New("device fingerprint mismatch")
		a.logger.Warn(ctx, "Device fingerprint mismatch during authentication",
			zap.String("sso_id", ssoID),
			zap.String("expected_device", biometricDevice.DeviceID),
			zap.String("actual_device", clientInfo.DeviceFingerprint),
			zap.Error(err))
		return nil, err
	}

	// Create WebAuthn user with existing credential
	webauthnUser := NewWebAuthnUser(user)
	if err := webauthnUser.AddCredentialFromBiometricDevice(biometricDevice); err != nil {
		return nil, errors.ErrInternalServerError.Wrap(err, "failed to load user credential")
	}

	// Generate authentication options
	options, sessionData, err := a.webAuthn.BeginLogin(webauthnUser)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to begin WebAuthn authentication")
		a.logger.Error(ctx, "Failed to begin WebAuthn authentication",
			zap.String("sso_id", ssoID),
			zap.String("device_id", clientInfo.DeviceFingerprint),
			zap.Error(err))
		return nil, err
	}

	// Store session data with device binding
	sessionKey := fmt.Sprintf(constant.UserWebAuthnAuthenticationSession, ssoID, clientInfo.DeviceFingerprint)
	if err := a.sessionStore.Set(ctx, sessionKey, sessionData); err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to store WebAuthn authentication session")
		a.logger.Error(ctx, "Failed to store WebAuthn authentication session",
			zap.String("sso_id", ssoID),
			zap.String("device_id", clientInfo.DeviceFingerprint),
			zap.Error(err))
		return nil, err
	}

	return options, nil
}

// FinishAuthentication completes the WebAuthn authentication process
func (a *auth) FinishWebAuthnAuthentication(
	ctx context.Context,
	ssoID string,
	clientInfo dto.ClientInfo,
	response interface{},
) error {
	// Retrieve session data
	sessionKey := fmt.Sprintf(constant.UserWebAuthnAuthenticationSession, ssoID, clientInfo.DeviceFingerprint)
	sessionData, err := a.sessionStore.Get(ctx, sessionKey)
	if err != nil {
		err := errors.ErrAuthError.Wrap(err, "WebAuthn authentication session not found or expired")
		a.logger.Error(ctx, "WebAuthn authentication session not found",
			zap.String("sso_id", ssoID),
			zap.String("device_id", clientInfo.DeviceFingerprint),
			zap.Error(err))
		return err
	}

	// Get user details
	user, err := a.userPersistence.GetUserByID(ctx, ssoID)
	if err != nil {
		return err
	}

	// Get user's biometric device
	biometricDevice, err := a.userPersistence.GetUserBiometricData(ctx, ssoID)
	if err != nil {
		return errors.ErrAuthError.Wrap(err, "no biometric device registered for user")
	}

	// Validate device fingerprint again
	if biometricDevice.DeviceID != clientInfo.DeviceFingerprint {
		return errors.ErrAuthError.New("device fingerprint mismatch")
	}

	// Create WebAuthn user with existing credential
	webauthnUser := NewWebAuthnUser(user)
	if err := webauthnUser.AddCredentialFromBiometricDevice(biometricDevice); err != nil {
		return errors.ErrInternalServerError.Wrap(err, "failed to load user credential")
	}

	// Convert interface{} to proper type
	parsedResponse, err := convertToCredentialAssertionResponse(response)
	if err != nil {
		return err
	}

	// Verify the authentication
	credential, err := a.webAuthn.ValidateLogin(webauthnUser, *sessionData, parsedResponse)
	if err != nil {
		err := errors.ErrAuthError.Wrap(err, "WebAuthn authentication verification failed")
		a.logger.Warn(ctx, "WebAuthn authentication verification failed",
			zap.String("sso_id", ssoID),
			zap.String("device_id", clientInfo.DeviceFingerprint),
			zap.Error(err))

		// Increment failed attempts
		if attemptErr := a.incrementAttempts(ctx, ssoID, constant.LockTypeLogin); attemptErr != nil {
			a.logger.Error(ctx, "Failed to increment attempts", zap.Error(attemptErr))
		}

		return err
	}

	// Update credential sign count if needed (credential counter tracking)
	if credential != nil && credential.Authenticator.SignCount > 0 {
		// In a full implementation, you might want to store this counter
		// For now, we'll just log it
		a.logger.Info(ctx, "WebAuthn credential sign count updated",
			zap.String("sso_id", ssoID),
			zap.String("device_id", clientInfo.DeviceFingerprint),
			zap.Uint32("sign_count", credential.Authenticator.SignCount))
	}

	// Clean up session data
	if err := a.sessionStore.Delete(ctx, sessionKey); err != nil {
		a.logger.Warn(ctx, "Failed to cleanup authentication session", zap.Error(err))
	}

	// Reset login attempts on successful authentication
	if err := a.ResetAttempts(ctx, ssoID, constant.LockTypeLogin); err != nil {
		a.logger.Warn(ctx, "Failed to reset login attempts", zap.Error(err))
	}

	a.logger.Info(ctx, "WebAuthn authentication completed successfully",
		zap.String("sso_id", ssoID),
		zap.String("device_id", clientInfo.DeviceFingerprint))

	return nil
}
