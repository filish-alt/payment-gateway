package auth

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"go.uber.org/zap"
)

// InitializeWebAuthn initializes the WebAuthn instance
func (a *auth) InitializeWebAuthn() error {
	config := &webauthn.Config{
		RPDisplayName: a.biometricConfig.RPDisplayName,
		RPID:          a.biometricConfig.RPID,
		RPOrigins:     a.biometricConfig.RPOrigins,
		Timeouts: webauthn.TimeoutsConfig{
			Login: webauthn.TimeoutConfig{
				Enforce: true,
				Timeout: a.biometricConfig.ChallengeTimeout,
			},
			Registration: webauthn.TimeoutConfig{
				Enforce: true,
				Timeout: a.biometricConfig.ChallengeTimeout,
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
func (a *auth) BeginWebAuthnRegistration(ctx context.Context,
	ssoID string, clientInfo dto.ClientInfo) (interface{}, error) {
	if err := clientInfo.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		a.logger.Error(ctx, "invalid input", zap.Error(err))
		return nil, err
	}
	// Get user details
	user, err := a.userPersistence.GetUserByID(ctx, ssoID)
	if err != nil {
		return nil, err
	}

	// Create WebAuthn user
	webauthnUser := NewWebAuthnUser(user)

	// Get existing biometric device if any (for excluding from new registration)
	existingDevice, err := a.userPersistence.GetUserBiometricData(ctx, ssoID)
	if err == nil && existingDevice != nil && existingDevice.DeviceID == clientInfo.DeviceFingerprint {
		// Add existing credential to exclude list to prevent duplicate registrations
		if err := webauthnUser.AddCredentialFromBiometricDevice(existingDevice); err != nil {
			a.logger.Warn(ctx, "Failed to add existing credential to exclude list", zap.Error(err))
		} else {
			a.logger.Info(ctx, "Added existing credential to exclude list",
				zap.String("sso_id", ssoID),
				zap.String("existing_device_id", existingDevice.DeviceID),
				zap.String("current_device_id", clientInfo.DeviceFingerprint))
		}
	}

	// Generate registration options with exclude list
	var registrationOpts []webauthn.RegistrationOption
	if len(webauthnUser.Credentials) > 0 {
		// Use the CredentialExcludeList method to get properly formatted exclusions
		excludeList := webauthnUser.CredentialExcludeList()
		registrationOpts = append(registrationOpts, webauthn.WithExclusions(excludeList))
		a.logger.Info(ctx, "Adding credentials to exclude list for registration",
			zap.String("sso_id", ssoID),
			zap.String("device_id", clientInfo.DeviceFingerprint),
			zap.Int("excluded_count", len(excludeList)))
	}

	options, sessionData, err := a.webAuthn.BeginRegistration(webauthnUser, registrationOpts...)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to begin WebAuthn registration")
		a.logger.Error(ctx, "Failed to begin WebAuthn registration",
			zap.String("sso_id", ssoID),
			zap.String("device_id", clientInfo.DeviceFingerprint),
			zap.Error(err))
		return nil, err
	}

	// Store session data with secure session key
	sessionKey := fmt.Sprintf(constant.UserWebAuthnRegistrationSession, ssoID, clientInfo.DeviceFingerprint)
	if err := a.sessionStore.Set(ctx, sessionKey, sessionData); err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to store WebAuthn registration session")
		a.logger.Error(ctx, "Failed to store WebAuthn registration session",
			zap.String("sso_id", ssoID),
			zap.String("device_id", clientInfo.DeviceFingerprint),
			zap.Error(err))
		return nil, err
	}

	// Convert options to map[string]interface{} for consistent API response format
	// This ensures compatibility with tests and HTTP responses
	optionsBytes, err := json.Marshal(options)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to marshal WebAuthn options")
		a.logger.Error(ctx, "Failed to marshal WebAuthn options",
			zap.String("sso_id", ssoID),
			zap.String("device_id", clientInfo.DeviceFingerprint),
			zap.Error(err))
		return nil, err
	}

	var optionsMap map[string]interface{}
	if err := json.Unmarshal(optionsBytes, &optionsMap); err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to unmarshal WebAuthn options")
		a.logger.Error(ctx, "Failed to unmarshal WebAuthn options",
			zap.String("sso_id", ssoID),
			zap.String("device_id", clientInfo.DeviceFingerprint),
			zap.Error(err))
		return nil, err
	}

	return optionsMap, nil
}

// FinishRegistration completes the WebAuthn registration process
func (a *auth) FinishWebAuthnRegistration(
	ctx context.Context,
	ssoID string,
	clientInfo dto.ClientInfo,
	param dto.FinishBiometricRegistration,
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

	if sessionData == nil {
		err = errors.ErrAuthError.New("biometric register session data not found")
		a.logger.Error(ctx, "biometric register session data not found",
			zap.String("sso_id", ssoID),
			zap.String("session-key", sessionKey),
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

	// Verify the registration
	credential, err := a.webAuthn.CreateCredential(webauthnUser, *sessionData, &param.CredentialCreationResponse)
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

	// Store the complete WebAuthn credential data
	enrollRequest := dto.EnrollBiometricRequest{
		DeviceName:          param.DeviceName,
		PublicKey:           publicKeyBase64,
		CredentialID:        base64.StdEncoding.EncodeToString(credential.ID),
		SignCount:           credential.Authenticator.SignCount,
		AAGUID:              hex.EncodeToString(credential.Authenticator.AAGUID),
		AttestationType:     credential.AttestationType,
		UserPresent:         credential.Flags.UserPresent,
		UserVerified:        credential.Flags.UserVerified,
		BackupEligible:      credential.Flags.BackupEligible,
		BackupState:         credential.Flags.BackupState,
		CredentialCreatedAt: time.Now(),
	}
	if err := enrollRequest.Validate(); err != nil {
		a.logger.Error(ctx, "invalid input", zap.Error(err))
		return nil, errors.ErrBadRequest.Wrap(err, "invalid input")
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
		zap.String("device_name", param.DeviceName))

	return device, nil
}

// BeginAuthentication starts the WebAuthn authentication process
func (a *auth) BeginWebAuthnAuthentication(ctx context.Context,
	ssoID string, clientInfo dto.ClientInfo) (interface{}, error) {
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

	// Ensure we have a valid credential ID for WebAuthn validation
	if biometricDevice.CredentialID == "" {
		a.logger.Error(ctx, "Legacy biometric device without credential ID detected",
			zap.String("sso_id", ssoID),
			zap.String("device_id", clientInfo.DeviceFingerprint))
		return nil, errors.ErrBadRequest.New("biometric device without credential ID detected")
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

	// Store session data with secure session key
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
	param dto.FinishBiometricAuthentication,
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

	if sessionData == nil {
		err = errors.ErrAuthError.New("biometric login session data not found")
		a.logger.Error(ctx, "biometric login session data not found",
			zap.String("sso_id", ssoID),
			zap.String("session-key", sessionKey),
			zap.Error(err))

		return err
	}

	// Get user details
	user, err := a.userPersistence.GetUserByID(ctx, ssoID)
	if err != nil {
		return err
	}

	// Get user's biometric device (must match device fingerprint)
	biometricDevice, err := a.userPersistence.GetUserBiometricData(ctx, ssoID)
	if err != nil {
		return errors.ErrAuthError.Wrap(err, "no biometric device registered for user")
	}

	// Validate device fingerprint
	if biometricDevice.DeviceID != clientInfo.DeviceFingerprint {
		err := errors.ErrAuthError.New("device fingerprint mismatch")
		a.logger.Warn(ctx, "Device fingerprint mismatch during authentication",
			zap.String("sso_id", ssoID),
			zap.String("expected_device", biometricDevice.DeviceID),
			zap.String("actual_device", clientInfo.DeviceFingerprint),
			zap.Error(err))
		return err
	}

	// Create WebAuthn user with existing credential
	webauthnUser := NewWebAuthnUser(user)
	if err := webauthnUser.AddCredentialFromBiometricDevice(biometricDevice); err != nil {
		return errors.ErrInternalServerError.Wrap(err, "failed to load user credential")
	}

	// Verify the authentication
	credential, err := a.webAuthn.ValidateLogin(webauthnUser, *sessionData, &param.CredentialAssertionResponse)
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

	// Validate and update signature counter to prevent replay attacks
	if credential != nil {
		newSignCount := credential.Authenticator.SignCount
		currentSignCount := biometricDevice.SignCount

		// For authenticators with signature counters (> 0), validate against replay attacks
		if currentSignCount > 0 || newSignCount > 0 {
			if int32(newSignCount) <= currentSignCount {
				err := errors.ErrAuthError.New("signature counter validation failed - possible replay attack")
				a.logger.Error(ctx, "Signature counter validation failed - replay attack detected",
					zap.String("sso_id", ssoID),
					zap.String("device_id", clientInfo.DeviceFingerprint),
					zap.Int32("current_count", currentSignCount),
					zap.Int32("received_count", int32(newSignCount)),
					zap.Error(err))
				return err
			}
		}

		// Update the signature counter in the database
		if err := a.userPersistence.UpdateBiometricDeviceSignCount(ctx, ssoID,
			clientInfo.DeviceFingerprint, int32(newSignCount)); err != nil {
			a.logger.Error(ctx, "Failed to update signature counter",
				zap.String("sso_id", ssoID),
				zap.String("device_id", clientInfo.DeviceFingerprint),
				zap.Uint32("new_count", newSignCount),
				zap.Error(err))
		}

		a.logger.Info(ctx, "WebAuthn signature counter validated and updated",
			zap.String("sso_id", ssoID),
			zap.String("device_id", clientInfo.DeviceFingerprint),
			zap.Int32("previous_count", currentSignCount),
			zap.Uint32("new_count", newSignCount))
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
