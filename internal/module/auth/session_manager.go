package auth

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/hash"
	"paymentgateway/platform/utils"
	"time"

	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

// startCleanupRoutine starts the periodic cleanup process
func (a *auth) startCleanupRoutine() {
	a.cleanupTicker = time.NewTicker(time.Hour)

	go func() {
		defer close(a.cleanupDone)

		for {
			select {
			case <-a.cleanupTicker.C:
				a.cleanupExpiredData()
			case <-a.done:
				return
			}
		}
	}()
}

// cleanupExpiredData removes expired sessions and attempts
func (a *auth) cleanupExpiredData() {
	a.mu.Lock()
	defer a.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()

	// Clean up expired sessions
	if err := a.cleanupExpiredSessions(ctx); err != nil {
		a.logger.Error(ctx, "failed to cleanup expired sessions", zap.Error(err))
	}

	// Clean up expired locks
	if err := a.cleanupExpiredLocks(ctx); err != nil {
		a.logger.Error(ctx, "failed to cleanup expired locks", zap.Error(err))
	}
}

// CreateSession creates a new session for a user
func (a *auth) CreateSession(ctx context.Context, ssoID string, clientInfo dto.ClientInfo) (*dto.SessionData, error) {
	// Generate secure session token
	sessionToken, err := a.generateSecureSessionToken()
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to generate session token")
		a.logger.Error(ctx, "Failed to generate session token", zap.String("sso_id", ssoID), zap.Error(err))

		return nil, err
	}

	// Check if user is locked
	if locked, lockData, err := a.IsUserLocked(ctx, ssoID, constant.LockTypeLogin); err != nil {
		return nil, err
	} else if locked {
		return nil, errors.ErrAuthError.New(
			fmt.Sprintf("Account locked due to PIN attempts until %v", lockData.LockedUntil.Format(time.DateTime)),
		)
	}

	// Clear any existing session if unique session is enforced
	if a.authConfig.EnforceUniqueSession {
		if err := a.ClearUserSessions(ctx, ssoID); err != nil {
			a.logger.Warn(ctx, "Failed to clear existing sessions", zap.String("sso_id", ssoID), zap.Error(err))
		}
	}

	// Create session data
	now := time.Now()
	sessionData := &dto.SessionData{
		SessionToken:     sessionToken,
		SessionExpiresAt: now.Add(a.authConfig.SessionTimeout),
		LastActivityAt:   now,
		ClientInfo:       clientInfo,
		CreatedAt:        now,
	}

	// Store session in Redis
	sessionKey := fmt.Sprintf(constant.UserSessionKeyPattern, ssoID, sessionToken)
	if err := a.sessionCache.Set(ctx, sessionKey, sessionData); err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to store session")
		a.logger.Error(ctx, "Failed to store session in Redis", zap.String("sso_id", ssoID), zap.Error(err))

		return nil, err
	}

	// Store session token reference for user
	userSessionKey := fmt.Sprintf(constant.UserCurrentSessionKey, ssoID)
	if err := a.redisClient.Set(ctx, userSessionKey, sessionToken, a.authConfig.SessionTimeout).Err(); err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to store session reference")
		a.logger.Error(ctx, "Failed to store session reference", zap.String("sso_id", ssoID), zap.Error(err))

		return nil, err
	}

	return sessionData, nil
}

// ValidateSession validates a session token
func (a *auth) ValidateSession(ctx context.Context, ssoID string, clientInfo dto.ClientInfo) (*dto.SessionData, error) {
	sessionToken, err := a.getCurrentSession(ctx, ssoID)
	if err != nil {
		return nil, err
	}

	if sessionToken == "" {
		return nil, fmt.Errorf("session not found")
	}

	sessionKey := fmt.Sprintf(constant.UserSessionKeyPattern, ssoID, sessionToken)

	sessionData, err := a.sessionCache.Get(ctx, sessionKey)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to retrieve session")
		a.logger.Error(ctx, "failed to retrieve session", zap.String("sso_id", ssoID), zap.Error(err))

		return nil, err
	}

	if sessionData == nil {
		return nil, errors.ErrAuthError.New("session not found")
	}

	// Check session expiration
	if time.Now().After(sessionData.SessionExpiresAt) {
		if err := a.clearSession(ctx, ssoID, sessionToken); err != nil {
			return nil, err
		}

		return nil, errors.ErrAuthError.New("session expired")
	}

	// Check client consistency if enabled
	if a.authConfig.EnforceClientConsistency {
		if err := a.validateClientConsistency(ctx, *sessionData, clientInfo); err != nil {
			return nil, err
		}
	}

	// Check idle timeout
	if !sessionData.LastActivityAt.IsZero() && time.Since(sessionData.LastActivityAt) > a.authConfig.IdleTimeout {
		if a.authConfig.RequirePinAfterIdle {
			return nil, errors.ErrAuthError.New("PIN required due to idle timeout")
		}

		if err := a.clearSession(ctx, ssoID, sessionToken); err != nil {
			return nil, err
		}

		return nil, errors.ErrAuthError.New("session expired due to inactivity")
	}

	// Update last activity if session extension is enabled
	if a.authConfig.EnableSessionExtension {
		sessionData.SessionExpiresAt = time.Now().Add(a.authConfig.SessionTimeout)
	}

	sessionData.LastActivityAt = time.Now()
	if err := a.sessionCache.Set(ctx, sessionKey, sessionData); err != nil {
		a.logger.Warn(ctx, "failed to update session activity", zap.Error(err))
	}

	// update current session reference
	userSessionKey := fmt.Sprintf(constant.UserCurrentSessionKey, ssoID)
	if err := a.redisClient.Set(ctx, userSessionKey, sessionToken, a.authConfig.SessionTimeout).Err(); err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to update session reference")
		a.logger.Error(ctx, "Failed to update session reference", zap.String("sso_id", ssoID), zap.Error(err))

		return nil, err
	}

	return sessionData, nil
}

func (a *auth) HandleSession(ctx context.Context, ssoID string, clientInfo dto.ClientInfo) (*dto.SessionData, error) {
	sessionData, err := a.ValidateSession(ctx, ssoID, clientInfo)
	if err == nil {
		return sessionData, nil
	}

	return a.CreateSession(ctx, ssoID, clientInfo)
}

// SessionStore interface methods for WebAuthn session management
func (a *auth) Set(ctx context.Context, key string, value interface{}) error {
	// Type assert to webauthn.SessionData
	if sessionData, ok := value.(*webauthn.SessionData); ok {
		return a.sessionStore.Set(ctx, key, sessionData)
	}
	return fmt.Errorf("invalid session data type")
}

func (a *auth) Get(ctx context.Context, key string) (*webauthn.SessionData, error) {
	value, err := a.sessionStore.Get(ctx, key)
	if err != nil {
		return nil, err
	}

	return value, nil
}

func (a *auth) Delete(ctx context.Context, key string) error {
	return a.sessionStore.Delete(ctx, key)
}

// ValidatePIN validates a PIN with enhanced security and tracking
func (a *auth) ValidatePIN(ctx context.Context, ssoID, pin string) error {
	if pin == "" {
		err := errors.ErrAuthError.New("PIN is required")
		a.logger.Error(ctx, "PIN validation failed", zap.String("sso_id", ssoID), zap.Error(err))

		return err
	}

	pinData, err := a.userPersistence.GetUserPinData(ctx, ssoID)
	if err != nil {
		return err
	}

	// Check if PIN is set
	if !pinData.HasPin {
		err := errors.ErrAuthError.New("Authentication failed")

		a.logger.Warn(ctx, "PIN validation attempt without PIN set", zap.String("sso_id", ssoID))

		return err
	}

	if locked, lockData, err := a.IsUserLocked(ctx, ssoID, constant.LockTypeLogin); err != nil {
		return err
	} else if locked {
		return errors.ErrAuthError.New(
			fmt.Sprintf("Account locked due to PIN attempts until %v", lockData.LockedUntil.Format(time.DateTime)),
		)
	}

	// ValidatePIN excerpt for the failed attempt case:
	if !hash.CheckPasswordHash(pin, pinData.HashedPin) {
		attemptKey := fmt.Sprintf(constant.UserAttemptsKeyPattern, ssoID, constant.LockTypeLogin)

		attemptData, err := a.attemptsCache.Get(ctx, attemptKey)
		if err != nil {
			err := errors.ErrInternalServerError.Wrap(err, "failed to retrieve attempts data")
			a.logger.Error(ctx, "failed to retrieve attempts data", zap.String("sso_id", ssoID), zap.Error(err))

			return err
		}

		// Calculate remaining attempts before incrementing
		remainingAttempts := a.authConfig.MaxLoginAttempts
		if attemptData != nil {
			remainingAttempts = a.authConfig.MaxLoginAttempts - attemptData.Attempts
		}

		if err := a.incrementAttempts(ctx, ssoID, constant.LockTypeLogin); err != nil {
			return err
		}

		remainingAttempts--

		if remainingAttempts <= 0 {
			return errors.ErrAuthError.New("Account locked due to too many failed attempts")
		}

		return errors.ErrAuthError.New(fmt.Sprintf("Invalid PIN. %d attempts remaining", remainingAttempts))
	}

	// Reset attempts on successful validation
	return a.ResetAttempts(ctx, ssoID, constant.LockTypeLogin)
}

// incrementAttempts increments login attempts and locks user if necessary
func (a *auth) incrementAttempts(ctx context.Context, ssoID string, attemptType constant.LockType) error {
	attemptKey := fmt.Sprintf(constant.UserAttemptsKeyPattern, ssoID, attemptType)

	// Get current attempts
	attemptData, err := a.attemptsCache.Get(ctx, attemptKey)
	if err != nil {
		a.logger.Error(ctx, "failed to retrieve attempts data", zap.String("sso_id", ssoID), zap.Error(err))
		return errors.ErrInternalServerError.Wrap(err, "failed to retrieve attempts data")
	}

	if attemptData == nil {
		attemptData = &dto.AttemptData{}
	}

	// Increment attempts
	attemptData.Attempts++
	attemptData.LastAttempt = time.Now()

	// Store updated attempts
	if err := a.attemptsCache.Set(ctx, attemptKey, attemptData); err != nil {
		err := errors.ErrInternalServerError.Wrap(err,
			"failed to store attempt reference")
		a.logger.Error(ctx,
			"Failed to store attempt reference",
			zap.String("sso_id", ssoID),
			zap.Error(err),
		)

		return err
	}

	// Lock user if max attempts reached
	if attemptData.Attempts >= a.authConfig.MaxLoginAttempts {
		return a.lockUser(ctx, ssoID, attemptType, "too many failed attempts")
	}

	return nil
}

// lockUser locks a user for a specific type of authentication
func (a *auth) lockUser(ctx context.Context, ssoID string, lockType constant.LockType, reason string) error {
	lockKey := fmt.Sprintf(constant.UserLockKeyPattern, ssoID, lockType)

	lockData := &dto.LockData{
		UserID:      ssoID,
		LockedAt:    time.Now(),
		LockedUntil: time.Now().Add(a.authConfig.LoginLockDuration),
		Reason:      reason,
		Type:        lockKey,
	}

	if err := a.lockCache.Set(ctx, lockKey, lockData); err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to store session reference")
		a.logger.Error(ctx, "Failed to store session reference", zap.String("sso_id", ssoID), zap.Error(err))

		return err
	}

	return nil
}

// IsUserLocked checks if a user is locked for a specific type
func (a *auth) IsUserLocked(
	ctx context.Context,
	ssoID string,
	lockType constant.LockType,
) (bool, *dto.LockData, error) {
	lockKey := fmt.Sprintf(constant.UserLockKeyPattern, ssoID, lockType)

	lockData, err := a.lockCache.Get(ctx, lockKey)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "unable to check lock status")
		a.logger.Error(ctx, "Failed to check user lock status", zap.String("sso_id", ssoID), zap.Error(err))

		return false, nil, err
	}

	if lockData == nil {
		return false, nil, nil
	}

	// Check if lock has expired
	if time.Now().After(lockData.LockedUntil) {
		return false, nil, a.UnlockUser(ctx, ssoID, lockType)
	}

	return true,
		lockData,
		nil
}

// ResetAttempts resets login attempts for a user
func (a *auth) ResetAttempts(ctx context.Context, ssoID string, attemptType constant.LockType) error {
	attemptKey := fmt.Sprintf(constant.UserAttemptsKeyPattern, ssoID, attemptType)

	if err := a.attemptsCache.Delete(ctx, attemptKey); err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to reset attempts")
		a.logger.Error(ctx, "Failed to reset attempts", zap.String("sso_id", ssoID), zap.Error(err))

		return err
	}

	return nil
}

// UnlockUser unlocks a user
func (a *auth) UnlockUser(ctx context.Context, ssoID string, lockType constant.LockType) error {
	lockKey := fmt.Sprintf(constant.UserLockKeyPattern, ssoID, lockType)
	if err := a.lockCache.Delete(ctx, lockKey); err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error unlocking user account")
		a.logger.Error(ctx, "failed to unlock user account", zap.String("sso_id", ssoID), zap.Error(err))

		return err
	}

	return nil
}

func (a *auth) ClearUserSessions(ctx context.Context, ssoID string) error {
	sessionPattern := fmt.Sprintf(constant.UserSessionSearchPattern, ssoID)

	if err := a.sessionCache.InvalidateByPattern(ctx, sessionPattern); err != nil {
		return fmt.Errorf("failed to delete session: %v", ssoID)
	}

	// Delete current session reference
	userSessionKey := fmt.Sprintf(constant.UserCurrentSessionKey, ssoID)
	if err := a.redisClient.Del(ctx, userSessionKey).Err(); err != nil {
		return fmt.Errorf("failed to delete current session reference: %w", err)
	}

	return nil
}

// clearSession clears a specific session
func (a *auth) clearSession(ctx context.Context, ssoID, sessionToken string) error {
	sessionKey := fmt.Sprintf(constant.UserSessionKeyPattern, ssoID, sessionToken)

	if err := a.sessionCache.Delete(ctx, sessionKey); err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to clear session")
		a.logger.Error(ctx,
			"Failed to clear session",
			zap.String("sso_id", ssoID),
			zap.String("session_token", sessionToken), zap.Error(err),
		)

		return err
	}

	return a.redisClient.Del(ctx, fmt.Sprintf(constant.UserCurrentSessionKey, ssoID)).Err()
}

// GetUserSecurityStatus gets comprehensive security status for a user
func (a *auth) GetUserSecurityStatus(ctx context.Context,
	ssoID string,
	clientInfo dto.ClientInfo) (*dto.UserSecurityStatus, error) {
	// Get PIN attempts
	pinAttemptKey := fmt.Sprintf(constant.UserAttemptsKeyPattern, ssoID, constant.LockTypePin)

	pinAttempts, err := a.attemptsCache.Get(ctx, pinAttemptKey)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to retrieve PIN attempts")
		a.logger.Error(ctx, "failed to retrieve PIN attempts", zap.String("sso_id", ssoID), zap.Error(err))

		return nil, err
	}

	// Get login attempts
	loginAttemptKey := fmt.Sprintf(constant.UserAttemptsKeyPattern, ssoID, constant.LockTypeLogin)

	loginAttempts, err := a.attemptsCache.Get(ctx, loginAttemptKey)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to retrieve login attempts")
		a.logger.Error(ctx, "failed to retrieve login attempts", zap.String("sso_id", ssoID), zap.Error(err))

		return nil, err
	}

	// Check locks
	pinLocked, pinLockData, err := a.IsUserLocked(ctx, ssoID, constant.LockTypePin)
	if err != nil {
		return nil, err
	}

	loginLocked, loginLockData, err := a.IsUserLocked(ctx, ssoID, constant.LockTypeLogin)
	if err != nil {
		return nil, err
	}

	// Get current session

	sessionToken, err := a.getCurrentSession(ctx, ssoID)
	if err != nil {
		return nil, err
	}

	var sessionData *dto.SessionData

	if sessionToken != "" {
		sessionKey := fmt.Sprintf(constant.UserSessionKeyPattern, ssoID, sessionToken)

		sessionData, err = a.sessionCache.Get(ctx, sessionKey)
		if err != nil {
			err := errors.ErrInternalServerError.Wrap(err, "failed to retrieve session data")
			a.logger.Error(ctx, "failed to retrieve session data", zap.String("sso_id", ssoID), zap.Error(err))

			return nil, err
		}
	}

	// Build security status
	var pinLockedUntil, loginLockedUntil *time.Time

	var pinAttempt, loginAttempt int32

	if pinAttempts != nil {
		pinAttempt = pinAttempts.Attempts
	}

	if loginAttempts != nil {
		loginAttempt = loginAttempts.Attempts
	}

	if pinLockData != nil {
		pinLockedUntil = &pinLockData.LockedUntil
	}

	if loginLockData != nil {
		loginLockedUntil = &loginLockData.LockedUntil
	}

	status := &dto.UserSecurityStatus{
		PinSecurity: dto.Pin{
			Attempts:    pinAttempt,
			Locked:      pinLocked,
			LockedUntil: pinLockedUntil,
		},
		LoginSecurity: dto.LoginSecurity{
			FailedAttempts: loginAttempt,
			Locked:         loginLocked,
			LockedUntil:    loginLockedUntil,
		},
	}

	if sessionData != nil {
		if err := a.validateClientConsistency(ctx, *sessionData, clientInfo); err == nil {
			status.SessionData = sessionData
		}
	}

	pinData, err := a.userPersistence.GetUserPinData(ctx, ssoID)
	if err != nil {
		return nil, err
	}

	status.PinData = *pinData

	return status, nil
}

func (a *auth) generateSecureSessionToken() (string, error) {
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return "", err
	}

	return base64.URLEncoding.WithPadding(base64.NoPadding).EncodeToString(tokenBytes), nil
}

func (a *auth) validateClientConsistency(
	ctx context.Context,
	sessionData dto.SessionData,
	clientInfo dto.ClientInfo) error {
	if sessionData.ClientInfo.DeviceFingerprint != clientInfo.DeviceFingerprint {
		a.logger.Warn(ctx, "Client UserAgent mismatch",
			zap.String("expected_finger_print", sessionData.ClientInfo.DeviceFingerprint),
			zap.String("actual_finger_print", clientInfo.DeviceFingerprint))

		return errors.ErrAuthError.New("client user finger print mismatch")
	}

	return nil
}

func (a *auth) getCurrentSession(ctx context.Context, ssoID string) (string, error) {
	userSessionKey := fmt.Sprintf(constant.UserCurrentSessionKey, ssoID)

	sessionToken, err := a.redisClient.Get(ctx, userSessionKey).Result()
	if err != nil {
		if err == redis.Nil {
			return "", nil
		}

		return "", errors.ErrAuthError.Wrap(err, "Authorization error")
	}

	return sessionToken, nil
}

func (a *auth) cleanupExpiredSessions(ctx context.Context) error {
	var cursor uint64

	var err error

	var keys, exKeys []string

	for {
		// Scan keys in batches
		keys, cursor, err = a.redisClient.Scan(ctx,
			cursor,
			constant.AllSessionsPattern,
			constant.SessionCleanupBatch,
		).Result()
		if err != nil {
			return err
		}

		for _, key := range keys {
			sessionData, err := a.sessionCache.Get(ctx, key)
			if err != nil {
				a.logger.Warn(ctx, "failed to get session", zap.String("key", key), zap.Error(err))
				continue
			}

			if sessionData != nil && time.Now().After(sessionData.SessionExpiresAt) {
				exKeys = append(exKeys, key)
			}
		}

		if err := a.sessionCache.Delete(ctx, exKeys...); err != nil {
			a.logger.Warn(ctx, "failed to delete expired session", zap.Any("key", exKeys), zap.Error(err))
		}

		exKeys = exKeys[:0]

		if cursor == 0 {
			break
		}
	}

	return nil
}

func (a *auth) cleanupExpiredLocks(ctx context.Context) error {
	var cursor uint64

	var err error

	var keys, exKeys []string

	for {
		// Scan keys in batches
		keys, cursor, err = a.redisClient.Scan(ctx, cursor, constant.AllLocksPattern, constant.SessionCleanupBatch).Result()
		if err != nil {
			return err
		}

		for _, key := range keys {
			lockData, err := a.lockCache.Get(ctx, key)
			if err != nil {
				a.logger.Warn(ctx, "failed to get lock", zap.String("key", key), zap.Error(err))
				continue
			}

			if lockData != nil && time.Now().After(lockData.LockedUntil) {
				exKeys = append(exKeys, key)
			}
		}

		if err := a.lockCache.Delete(ctx, exKeys...); err != nil {
			a.logger.Warn(ctx, "failed to delete expired lock", zap.Any("key", exKeys), zap.Error(err))
		}

		exKeys = exKeys[:0]

		if cursor == 0 {
			break
		}
	}

	return nil
}

func (a *auth) Close() {
	if a.cleanupTicker != nil {
		a.cleanupTicker.Stop()
	}

	close(a.done)

	if a.cleanupDone != nil {
		<-a.cleanupDone
	}
}

func (a *auth) GenerateEnrollBiometricChallenge(ctx context.Context,
	ssoID string) (*dto.EnrollBiometricChallenge, error) {
	// Generate secure random enroll challenge
	challenge := utils.GenerateChallenge(32)

	// Create enroll challenge data
	now := time.Now()
	challengeData := &dto.EnrollBiometricChallenge{
		Challenge:          challenge,
		ChallengeExpiresAt: now.Add(a.authConfig.ChallengeTimeout),
		CreatedAt:          now,
	}

	// Store biometric enroll challenge for user
	userChallengeKey := fmt.Sprintf(constant.UserEnrollBiometricChallenge, ssoID, constant.ChallengeTypeEnroll)
	if err := a.enrollBiometricChallenge.Set(ctx, userChallengeKey, challengeData); err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to store enroll biometric challenge reference")
		a.logger.Error(ctx, "Failed to store enroll biometric challenge reference",
			zap.String("sso_id", ssoID),
			zap.Error(err))

		return nil, err
	}

	return challengeData, nil
}

func (a *auth) GenerateLoginBiometricChallenge(ctx context.Context,
	ssoID string, clientInfo dto.ClientInfo) (*dto.LoginBiometricChallenge, error) {
	// Check if user is locked
	if locked, lockData, err := a.IsUserLocked(ctx, ssoID, constant.LockTypeLogin); err != nil {
		return nil, err
	} else if locked {
		return nil, errors.ErrAuthError.New(
			fmt.Sprintf("Account locked due to PIN attempts until %v",
				lockData.LockedUntil.GoString()),
		)
	}

	// Generate secure random challenge
	challenge := utils.GenerateChallenge(32)

	// Create challenge data
	now := time.Now()
	challengeData := &dto.LoginBiometricChallenge{
		Challenge:          challenge,
		ChallengeExpiresAt: now.Add(a.authConfig.ChallengeTimeout),
		ClientInfo:         clientInfo,
		CreatedAt:          now,
	}

	// Store biometric challenge for user
	userChallengeKey := fmt.Sprintf(constant.UserLoginBiometricChallenge, ssoID, constant.ChallengeTypeLogin)
	if err := a.loginBiometricChallenge.Set(ctx, userChallengeKey, challengeData); err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "failed to store login biometric challenge reference")
		a.logger.Error(ctx, "Failed to store login biometric challenge reference",
			zap.String("sso_id", ssoID),
			zap.String("device-id", clientInfo.DeviceFingerprint),
			zap.Error(err))

		return nil, err
	}

	return challengeData, nil
}

func (a *auth) GetLoginBiometricChallenge(ctx context.Context, ssoID string) (*dto.LoginBiometricChallenge, error) {
	userChallengeKey := fmt.Sprintf(constant.UserLoginBiometricChallenge, ssoID, constant.ChallengeTypeLogin)

	biometricChallenge, err := a.loginBiometricChallenge.Get(ctx, userChallengeKey)
	if err != nil {
		err = errors.ErrAuthError.Wrap(err, "Authorization error")
		a.logger.Error(ctx, "Failed to get stored login biometric challenge",
			zap.String("sso_id", ssoID),
			zap.String("challenge_key", userChallengeKey),
			zap.Error(err))

		return nil, err
	}

	if biometricChallenge == nil {
		err = errors.ErrAuthError.New("challenge not found")
		a.logger.Error(ctx, "biometric challenge not found",
			zap.String("sso_id", ssoID),
			zap.String("challenge_key", userChallengeKey),
			zap.Error(err))

		return nil, err
	}

	return biometricChallenge, nil
}

// VerifyBiometricLogin validates a biometric login attempt using stored public key and signed challenge
func (a *auth) VerifyBiometricLogin(
	ctx context.Context,
	ssoID string,
	clientInfo dto.ClientInfo,
	param dto.VerifyBiometricRequest,
) error {
	// Validate request payload
	param.DeviceID = clientInfo.DeviceFingerprint
	if err := param.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid biometric verification input")
		a.logger.Error(ctx, "invalid biometric request", zap.Error(err))

		return err
	}

	// Check if user account is locked due to login attempts
	if locked, lockData, err := a.IsUserLocked(ctx, ssoID, constant.LockTypeLogin); err != nil {
		return err
	} else if locked {
		return errors.ErrAuthError.New(
			fmt.Sprintf("Account is temporarily locked until %v", lockData.LockedUntil.GoString()),
		)
	}

	// Retrieve issued challenge
	challenge, err := a.GetLoginBiometricChallenge(ctx, ssoID)
	if err != nil {
		return err
	}

	// Check if challenge is expired
	if time.Now().After(challenge.ChallengeExpiresAt) {
		challengeKey := fmt.Sprintf(constant.UserBiometricChallenge, ssoID)
		if err := a.redisClient.Del(ctx, challengeKey).Err(); err != nil {
			return errors.ErrInternalServerError.Wrap(err, "failed to clean up expired challenge")
		}

		return errors.ErrAuthError.New("biometric challenge expired")
	}

	// Validate the challenge string
	if challenge.Challenge != param.Challenge {
		err := errors.ErrAuthError.New("challenge mismatch")

		a.logger.Warn(ctx, "challenge mismatch",
			zap.String("sso_id", ssoID),
			zap.String("expected_challenge", challenge.Challenge),
			zap.String("provided_challenge", param.Challenge))

		return err
	}

	// Validate client fingerprint match
	if challenge.ClientInfo.DeviceFingerprint != clientInfo.DeviceFingerprint {
		a.logger.Warn(ctx, "client fingerprint mismatch (from challenge)",
			zap.String("sso_id", ssoID),
			zap.String("expected_fingerprint", challenge.ClientInfo.DeviceFingerprint),
			zap.String("actual_fingerprint", clientInfo.DeviceFingerprint))

		return errors.ErrAuthError.New("device fingerprint does not match")
	}

	// Get stored public key for user
	biometricData, err := a.userPersistence.GetUserBiometricData(ctx, ssoID)
	if err != nil {
		return err
	}

	// Ensure biometric login request is from the originally enrolled device
	if biometricData.DeviceID != clientInfo.DeviceFingerprint {
		a.logger.Warn(ctx, "client fingerprint mismatch (from stored biometric data)",
			zap.String("sso_id", ssoID),
			zap.String("expected_fingerprint", biometricData.DeviceID),
			zap.String("actual_fingerprint", clientInfo.DeviceFingerprint))

		return errors.ErrAuthError.New("device fingerprint does not match")
	}

	// Verify the biometric signature
	if err := a.VerifyBiometricSignature(ctx, biometricData.PublicKey, challenge.Challenge, param.Signature); err != nil {
		a.logger.Warn(ctx, "invalid biometric signature",
			zap.String("sso_id", ssoID),
			zap.Error(err))

		attemptKey := fmt.Sprintf(constant.UserAttemptsKeyPattern, ssoID, constant.LockTypeLogin)

		attemptData, err := a.attemptsCache.Get(ctx, attemptKey)
		if err != nil {
			err := errors.ErrInternalServerError.Wrap(err, "failed to retrieve attempts data")
			a.logger.Error(ctx, "failed to retrieve attempts data", zap.String("sso_id", ssoID), zap.Error(err))

			return err
		}

		// Calculate remaining attempts before incrementing
		remainingAttempts := a.authConfig.MaxLoginAttempts
		if attemptData != nil {
			remainingAttempts = a.authConfig.MaxLoginAttempts - attemptData.Attempts
		}

		if err := a.incrementAttempts(ctx, ssoID, constant.LockTypeLogin); err != nil {
			return err
		}

		remainingAttempts--

		if remainingAttempts <= 0 {
			return errors.ErrAuthError.New("Account locked due to too many failed attempts")
		}

		return errors.ErrAuthError.New(fmt.Sprintf("Invalid biometric signature. %d attempts remaining", remainingAttempts))
	}

	// Reset attempts on successful validation
	return a.ResetAttempts(ctx, ssoID, constant.LockTypeLogin)
}

// VerifyBiometricSignature verifies the biometric login using RSA public key
func (a *auth) VerifyBiometricSignature(ctx context.Context, base64PublicKey, challenge, base64Signature string) error {
	// Decode base64 public key to []byte
	pubKeyBytes, err := base64.StdEncoding.DecodeString(base64PublicKey)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "failed to decode public key")
		a.logger.Error(ctx, "failed to decode public key", zap.Error(err))

		return err
	}

	// Parse DER-encoded public key to rsa.PublicKey
	pubInterface, err := x509.ParsePKIXPublicKey(pubKeyBytes)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "failed to parse public key")
		a.logger.Error(ctx, "failed to parse public key", zap.Error(err))

		return err
	}

	pubKey, ok := pubInterface.(*rsa.PublicKey)
	if !ok {
		err = errors.ErrBadRequest.New("provided key is not a valid RSA public key")
		a.logger.Error(ctx, "invalid key type", zap.Error(err))

		return err
	}

	// Decode base64 signature
	signatureBytes, err := base64.StdEncoding.DecodeString(base64Signature)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "failed to decode signature")
		a.logger.Error(ctx, "failed to decode base64 signature", zap.Error(err))

		return err
	}

	// Hash the challenge string
	hashed := sha256.Sum256([]byte(challenge))

	// Verify the signature
	err = rsa.VerifyPKCS1v15(pubKey, crypto.SHA256, hashed[:], signatureBytes)
	if err != nil {
		err = errors.ErrAuthError.Wrap(err, "signature verification failed")
		a.logger.Warn(ctx, "signature verification failed", zap.Error(err))

		return err
	}

	return nil
}
