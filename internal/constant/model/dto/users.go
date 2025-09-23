package dto

import (
	"errors"
	"fmt"
	"paymentgateway/internal/constant"
	"time"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"github.com/dlclark/regexp2"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/google/uuid"
)

type UserDetail struct {
	ID    uuid.UUID `json:"id"`
	SsoID string    `json:"sso_id"`
	UserInfo
	Status               constant.Status      `json:"status,omitempty"`
	CreatedAt            time.Time            `json:"created_at,omitempty"`
	Roles                []opa.UserTenantRole `json:"roles,omitempty"`
	WalletID             string               `json:"-"`
	PGReceivableWalletID string               `json:"-"`
	UpdatedAt            time.Time            `json:"updated_at,omitempty"`
}
type Users struct {
	ID                   uuid.UUID            `json:"id"`
	SsoID                string               `json:"sso_id"`
	Status               constant.Status      `json:"status,omitempty"`
	CreatedAt            time.Time            `json:"created_at,omitempty"`
	Roles                []opa.UserTenantRole `json:"roles,omitempty"`
	WalletID             string               `json:"-"`
	PGReceivableWalletID string               `json:"-"`
	UpdatedAt            time.Time            `json:"updated_at,omitempty"`
}

func (u *UserDetail) ConvertToUsers() *Users {
	if u == nil {
		return nil
	}

	return &Users{
		ID:                   u.ID,
		SsoID:                u.SsoID,
		Status:               u.Status,
		CreatedAt:            u.CreatedAt,
		Roles:                u.Roles,
		WalletID:             u.WalletID,
		PGReceivableWalletID: u.PGReceivableWalletID,
		UpdatedAt:            u.UpdatedAt,
	}
}

type UserPermissions struct {
	Merchant    Merchant         `json:"merchant"`
	Permissions []opa.Permission `json:"permissions"`
}

type UserInvitation struct {
	PhoneNumber    string                  `json:"phone_number"`
	InvitationType constant.InvitationType `json:"invitation_type"`
}
type UpdateUser struct {
	SsoID                string          `json:"sso_id"`
	Status               constant.Status `json:"status,omitempty"`
	WalletID             string          `json:"-"`
	PGReceivableWalletID string          `json:"-"`
}

// SetPinRequest represents the payload for setting a new PIN.
type SetPinRequest struct {
	// The new PIN to be set (4 digits).
	Pin string `json:"pin,omitempty"`
	// Confirmation of the new PIN (must match Pin).
	ConfirmPin string `json:"confirm_pin,omitempty"`
}

// Validate performs validation on the SetPinRequest fields.
// Returns an error if validation fails.
func (s SetPinRequest) Validate() error {
	return validation.ValidateStruct(&s,
		validation.Field(&s.Pin,
			validation.Required.Error("new PIN is required"),
			validation.Length(4, 4).Error("PIN must be exactly 4 digits"),
			ValidateStrongPin(),
		),
		validation.Field(&s.ConfirmPin,
			validation.When(s.Pin != "",
				validation.Required.Error("confirm PIN is required"),
				validation.By(func(value interface{}) error {
					confirmNePIN, ok := value.(string)
					if !ok {
						return errors.New("confirm new pin must be string type")
					}

					if confirmNePIN != s.Pin {
						return errors.New("PINs do not match")
					}

					return nil
				},
				),
			),
		))
}

// UpdatePinRequest represents the payload for updating an existing PIN.
type UpdatePinRequest struct {
	// One-time password for verification.
	OTP string `json:"otp,omitempty"`
	// The new PIN to replace the existing one.
	Pin string `json:"pin,omitempty"`
}

// VerifyPinRequest represents the payload for PIN verification.
type VerifyPinRequest struct {
	// The PIN to be verified.
	Pin string `json:"pin" form:"pin"`
}

// ConfirmResetPinRequest represents the payload for confirming PIN reset.
type ConfirmResetPinRequest struct {
	// One-time password for reset confirmation.
	OTP string `json:"otp,omitempty"`
}

// ResetPinRequest represents the payload for resetting a PIN.
type ResetPinRequest struct {
	// The current PIN before reset.
	CurrentPin string `json:"current_pin"`
	// Contains the new PIN and confirmation (embedded SetPinRequest).
	SetPinRequest
}

func (r ResetPinRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.CurrentPin, validation.Required.Error("current PIN is required")),
		validation.Field(&r.SetPinRequest),
	)
}

// Pin represents the state and details of a user's PIN.
type Pin struct {
	// Number of failed PIN attempts.
	Attempts int32 `json:"attempts,omitempty"`
	// Indicates if the PIN is currently locked.
	Locked bool `json:"locked"`
	// Timestamp until which the PIN is locked (if applicable).
	LockedUntil *time.Time `json:"locked_until,omitempty"`
}
type PinData struct {
	// Indicates whether the user has a PIN set.
	HasPin bool `json:"has_pin,omitempty"`
	// Timestamp when the PIN was last set.
	PinSetAt time.Time `json:"pin_set_at,omitempty"`
	// Hashed version of the PIN (not exposed in responses).
	HashedPin string `json:"-,omitempty"`
}

// PinHistoryRow represents a single entry in the PIN history.
type PinHistoryRow struct {
	// The hashed PIN from history.
	PinHash string `json:"pin_hash"`
	// Timestamp when this PIN was created.
	CreatedAt time.Time `json:"created_at"`
}

// SessionData represents user session information
type SessionData struct {
	SessionToken     string     `json:"session_token"`
	SessionExpiresAt time.Time  `json:"session_expires_at"`
	LastActivityAt   time.Time  `json:"last_activity_at"`
	ClientInfo       ClientInfo `json:"client_info,omitempty"`
	CreatedAt        time.Time  `json:"created_at"`
}

// ClientInfo represents client information for security validation
type ClientInfo struct {
	DeviceFingerprint string `json:"device_fingerprint,omitempty"`
}

func (c ClientInfo) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.DeviceFingerprint, validation.Required.Error("device id is required")),
	)
}

// LoginSecurity represents login security status
type LoginSecurity struct {
	FailedAttempts int32      `json:"failed_attempts"`
	Locked         bool       `json:"locked"`
	LockedUntil    *time.Time `json:"locked_until"`
}

// UserSecurityStatus represents comprehensive security status
type UserSecurityStatus struct {
	PinSecurity   Pin           `json:"pin_security"`
	LoginSecurity LoginSecurity `json:"login_security"`
	SessionData   *SessionData  `json:"session_data,omitempty"`
	PinData       PinData       `json:"pin_data"`
}

// AttemptData tracks login attempts for a user
type AttemptData struct {
	Attempts    int32     `json:"attempts"`
	LastAttempt time.Time `json:"last_attempt"`
}

// LockData contains lock information for a user
type LockData struct {
	UserID      string    `json:"user_id"`
	LockedAt    time.Time `json:"locked_at"`
	LockedUntil time.Time `json:"locked_until"`
	Reason      string    `json:"reason"`
	Type        string    `json:"type"` // "login" or "pin"
}

// ValidateStrongPin returns a custom ozzo-validation rule for a strong PIN
func ValidateStrongPin() validation.Rule {
	return validation.By(func(value interface{}) error {
		pin, ok := value.(string)
		if !ok {
			return validation.ErrDateInvalid
		}

		re := regexp2.MustCompile(
			`^(?!(\d)\1{3})`+ // no repeated digits
				`(?!0123|1234|2345|3456|4567|5678|6789|7890|9876|8765|7654|6543|5432|4321|3210|0987|`+
				`9876|8765|7654|6543|5432|4321|3210|2109|1098|0987)`+ // no common sequences
				`(?!0000|1111|2222|3333|4444|5555|6666|7777|8888|9999)`+ // no repeated patterns
				`(?!19\d\d|20\d\d)`+ // no birth years
				`(?!0[1-9]\d[1-9]|1[0-2]\d[1-9])\d{4}$`, // no month-day like 0315
			regexp2.None,
		)

		matched, err := re.MatchString(pin)
		if err != nil {
			return fmt.Errorf("failed to validate PIN: %w", err)
		}

		if !matched {
			return ErrWeakPin
		}

		return nil
	})
}

var ErrWeakPin = fmt.Errorf("PIN is too weak. Avoid sequential numbers, repeated digits, birth years, or dates")

// BiometricDevice represents a registered biometric device associated with a user.
type BiometricDevice struct {
	ID                  uuid.UUID       `json:"id"`
	UserSSOID           string          `json:"user_sso_id"` //nolint:tagliatelle
	DeviceID            string          `json:"device_id"`
	DeviceName          string          `json:"device_name"`
	PublicKey           string          `json:"public_key"`
	Status              constant.Status `json:"status"`
	BiometricSetAt      time.Time       `json:"biometric_set_at"`
	CredentialID        string          `json:"credential_id,omitempty"`
	SignCount           int32           `json:"sign_count"`
	AAGUID              string          `json:"aaguid,omitempty"`
	AttestationType     string          `json:"attestation_type"`
	UserPresent         bool            `json:"user_present"`
	UserVerified        bool            `json:"user_verified"`
	BackupEligible      bool            `json:"backup_eligible"`
	BackupState         bool            `json:"backup_state"`
	CredentialCreatedAt time.Time       `json:"credential_created_at,omitempty"`
	CreatedAt           time.Time       `json:"created_at"`
	UpdatedAt           time.Time       `json:"updated_at"`
}

// EnrollBiometricRequest represents the request payload from the client
// when registering a new biometric device.
type EnrollBiometricRequest struct {
	DeviceName          string
	PublicKey           string
	DeviceID            string
	CredentialID        string
	SignCount           uint32
	AAGUID              string
	AttestationType     string
	UserPresent         bool
	UserVerified        bool
	BackupEligible      bool
	BackupState         bool
	CredentialCreatedAt time.Time
}

func (e EnrollBiometricRequest) Validate() error {
	return validation.ValidateStruct(&e,
		validation.Field(&e.DeviceName, validation.Required.Error("device name is required")),
		validation.Field(&e.PublicKey, validation.Required.Error("public key is required")),
		validation.Field(&e.DeviceID, validation.Required.Error("device id is required")),
		validation.Field(&e.CredentialID, validation.Required.Error("credential id is required")),
	)
}

// BiometricEnrollChallenge represents user biometric enroll challenge information
type EnrollBiometricChallenge struct {
	Challenge          string    `json:"challenge"`
	ChallengeExpiresAt time.Time `json:"challenge_expires_at"`
	CreatedAt          time.Time `json:"created_at"`
}

// BiometricLoginChallenge represents user biometric login challenge information
type LoginBiometricChallenge struct {
	Challenge          string     `json:"challenge"`
	ChallengeExpiresAt time.Time  `json:"challenge_expires_at"`
	ClientInfo         ClientInfo `json:"client_info,omitempty"`
	CreatedAt          time.Time  `json:"created_at"`
}

// VerifyBiometricRequest represents the payload sent by the client
// to verify their biometric identity during login.
type VerifyBiometricRequest struct {
	Challenge string `json:"challenge"`
	Signature string `json:"signature"`
	DeviceID  string `json:"-"`
}

func (v VerifyBiometricRequest) Validate() error {
	return validation.ValidateStruct(&v,
		validation.Field(&v.Challenge, validation.Required.Error("challenge is required")),
		validation.Field(&v.Signature, validation.Required.Error("signature is required")),
		validation.Field(&v.DeviceID, validation.Required.Error("device id is required")),
	)
}

// FinishBiometricRegistration represents the request to complete WebAuthn registration
type FinishBiometricRegistration struct {
	DeviceName                 string                                `json:"device_name"`
	CredentialCreationResponse protocol.ParsedCredentialCreationData `json:"credential_creation_response"`
}

func (f FinishBiometricRegistration) Validate() error {
	return validation.ValidateStruct(&f,
		validation.Field(&f.DeviceName, validation.Required.Error("device name is required")),
		validation.Field(&f.CredentialCreationResponse,
			validation.Required.Error("credential creation response is required")),
	)
}

// FinishBiometricAuthentication represents the request to complete WebAuthn authentication
type FinishBiometricAuthentication struct {
	CredentialAssertionResponse protocol.ParsedCredentialAssertionData `json:"credential_assertion_response"`
}

func (f FinishBiometricAuthentication) Validate() error {
	return validation.ValidateStruct(&f,
		validation.Field(&f.CredentialAssertionResponse,
			validation.Required.Error("credential assertion response is required")),
	)
}
