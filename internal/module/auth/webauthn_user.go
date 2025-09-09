package auth

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"paymentgateway/internal/constant/model/dto"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

// WebAuthnUser wraps the existing user model to implement webauthn.User interface
type WebAuthnUser struct {
	User        *dto.UserDetail
	Credentials []webauthn.Credential
}

// NewWebAuthnUser creates a new WebAuthn user from existing user model
func NewWebAuthnUser(user *dto.UserDetail) *WebAuthnUser {
	return &WebAuthnUser{
		User:        user,
		Credentials: make([]webauthn.Credential, 0),
	}
}

// AddCredentialFromBiometricDevice converts a biometric device to WebAuthn credential
func (u *WebAuthnUser) AddCredentialFromBiometricDevice(device *dto.BiometricDevice) error {
	// Decode the base64 public key
	publicKeyBytes, err := base64.StdEncoding.DecodeString(device.PublicKey)
	if err != nil {
		return fmt.Errorf("failed to decode public key: %w", err)
	}

	credIDBytes, err := base64.StdEncoding.DecodeString(device.CredentialID)
	if err != nil {
		return fmt.Errorf("failed to decode credential id: %w", err)
	}

	aaguidBytes, err := hex.DecodeString(device.AAGUID)
	if err != nil {
		return fmt.Errorf("failed to decode aaguid: %w", err)
	}

	// Create WebAuthn credential with proper data from registration
	credential := webauthn.Credential{
		ID:              credIDBytes,
		PublicKey:       publicKeyBytes,
		AttestationType: device.AttestationType,
		Transport:       []protocol.AuthenticatorTransport{protocol.Internal},
		Flags: webauthn.CredentialFlags{
			UserPresent:    device.UserPresent,
			UserVerified:   device.UserVerified,
			BackupEligible: device.BackupEligible,
			BackupState:    device.BackupState,
		},
		Authenticator: webauthn.Authenticator{
			AAGUID:       aaguidBytes,
			SignCount:    uint32(device.SignCount),
			CloneWarning: false,
		},
	}

	u.Credentials = append(u.Credentials, credential)
	return nil
}

// WebAuthn User Interface Implementation

// WebAuthnID returns the user's ID
func (u *WebAuthnUser) WebAuthnID() []byte {
	return []byte(u.User.SsoID)
}

// WebAuthnName returns the user's username/email
func (u *WebAuthnUser) WebAuthnName() string {
	if u.User.UserInfo.Email != "" {
		return u.User.UserInfo.Email
	}
	return u.User.SsoID
}

// WebAuthnDisplayName returns the user's display name
func (u *WebAuthnUser) WebAuthnDisplayName() string {
	if u.User.UserInfo.FirstName != "" || u.User.UserInfo.LastName != "" {
		return u.User.UserInfo.FirstName + " " + u.User.UserInfo.LastName
	}
	if u.User.UserInfo.Email != "" {
		return u.User.UserInfo.Email
	}
	return u.User.SsoID
}

// WebAuthnIcon returns the user's icon URL (optional)
func (u *WebAuthnUser) WebAuthnIcon() string {
	return u.User.UserInfo.ProfilePicture
}

// WebAuthnCredentials returns the user's WebAuthn credentials
func (u *WebAuthnUser) WebAuthnCredentials() []webauthn.Credential {
	return u.Credentials
}

// CredentialExcludeList returns a list of credentials to exclude during registration
func (u *WebAuthnUser) CredentialExcludeList() []protocol.CredentialDescriptor {
	credentialExcludeList := []protocol.CredentialDescriptor{}
	for _, cred := range u.Credentials {
		descriptor := protocol.CredentialDescriptor{
			Type:         protocol.PublicKeyCredentialType,
			CredentialID: cred.ID,
		}
		credentialExcludeList = append(credentialExcludeList, descriptor)
	}
	return credentialExcludeList
}

// UpdateCredential updates a credential's counter and flags
func (u *WebAuthnUser) UpdateCredential(credentialID []byte, counter uint32) error {
	for i := range u.Credentials {
		if string(u.Credentials[i].ID) == string(credentialID) {
			u.Credentials[i].Authenticator.SignCount = counter
			return nil
		}
	}
	return fmt.Errorf("credential not found")
}
