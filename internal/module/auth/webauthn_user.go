package auth

import (
	"paymentgateway/internal/constant/model/dto"
	"encoding/base64"
	"fmt"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/go-webauthn/webauthn/protocol"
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
		return err
	}

	// Create credential ID from device ID
	credentialID := []byte(device.DeviceID)

	// Create WebAuthn credential
	credential := webauthn.Credential{
		ID:              credentialID,
		PublicKey:       publicKeyBytes,
		AttestationType: "none",
		Transport:       []protocol.AuthenticatorTransport{protocol.Internal},
		Flags: webauthn.CredentialFlags{
			UserPresent:    true,
			UserVerified:   true,
			BackupEligible: false,
			BackupState:    false,
		},
		Authenticator: webauthn.Authenticator{
			AAGUID:       []byte{},
			SignCount:    0,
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
