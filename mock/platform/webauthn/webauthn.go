package webauthn

import (
	"crypto/rand"
	"encoding/base64"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

type mockWebAuthn struct {
	config state.BiometricConfig
}

// InitMockWebAuthn creates a mock WebAuthn implementation that bypasses cryptographic verification
func InitMockWebAuthn(config state.BiometricConfig) platform.WebAuthn {
	return &mockWebAuthn{config: config}
}

// BeginRegistration starts the mock WebAuthn registration process
func (m *mockWebAuthn) BeginRegistration(user platform.WebAuthnUser, opts ...platform.WebAuthnRegistrationOption) (*protocol.CredentialCreation, *webauthn.SessionData, error) {
	// Generate a random challenge
	challenge := make([]byte, 32)
	if _, err := rand.Read(challenge); err != nil {
		return nil, nil, err
	}

	// Create mock credential creation options
	options := &protocol.CredentialCreation{
		Response: protocol.PublicKeyCredentialCreationOptions{
			Challenge:              challenge,
			RelyingParty:           protocol.RelyingPartyEntity{CredentialEntity: protocol.CredentialEntity{Name: m.config.RPDisplayName}, ID: m.config.RPID},
			User:                   protocol.UserEntity{CredentialEntity: protocol.CredentialEntity{Name: user.WebAuthnName()}, ID: user.WebAuthnID(), DisplayName: user.WebAuthnDisplayName()},
			Parameters:             []protocol.CredentialParameter{{Type: "public-key", Algorithm: -7}}, // ES256
			AuthenticatorSelection: protocol.AuthenticatorSelection{UserVerification: "preferred"},
			Timeout:                int(m.config.ChallengeTimeout.Milliseconds()),
		},
	}

	// Add exclude list if user has credentials
	if len(user.WebAuthnCredentials()) > 0 {
		excludeList := user.CredentialExcludeList()
		options.Response.CredentialExcludeList = excludeList
	}

	// Create session data
	sessionData := &webauthn.SessionData{
		Challenge:            base64.RawURLEncoding.EncodeToString(challenge),
		UserID:               user.WebAuthnID(),
		UserVerification:     "preferred",
		Extensions:           map[string]interface{}{},
		RelyingPartyID:       m.config.RPID,
		AllowedCredentialIDs: [][]byte{},
	}

	return options, sessionData, nil
}

// CreateCredential completes the mock WebAuthn registration process
func (m *mockWebAuthn) CreateCredential(user platform.WebAuthnUser, sessionData *webauthn.SessionData, response *protocol.ParsedCredentialCreationData) (*webauthn.Credential, error) {
	// In a real implementation, this would verify the attestation response
	// For mock purposes, we just create a fake credential

	// Generate a random credential ID
	credentialID := make([]byte, 32)
	if _, err := rand.Read(credentialID); err != nil {
		return nil, err
	}

	// Generate a fake public key (in real WebAuthn this would be extracted from the response)
	publicKey := make([]byte, 65)
	if _, err := rand.Read(publicKey); err != nil {
		return nil, err
	}

	credential := &webauthn.Credential{
		ID:        credentialID,
		PublicKey: publicKey,
		Authenticator: webauthn.Authenticator{
			AAGUID:    make([]byte, 16), // Mock AAGUID
			SignCount: 1,
		},
		AttestationType: "none",
		Flags: webauthn.CredentialFlags{
			UserPresent:    true,
			UserVerified:   true,
			BackupEligible: false,
			BackupState:    false,
		},
	}

	return credential, nil
}

// BeginLogin starts the mock WebAuthn authentication process
func (m *mockWebAuthn) BeginLogin(user platform.WebAuthnUser, opts ...platform.WebAuthnLoginOption) (*protocol.CredentialAssertion, *webauthn.SessionData, error) {
	// Generate a random challenge
	challenge := make([]byte, 32)
	if _, err := rand.Read(challenge); err != nil {
		return nil, nil, err
	}

	// Get user's credentials
	userCreds := user.WebAuthnCredentials()
	allowedCredentials := make([]protocol.CredentialDescriptor, len(userCreds))
	allowedCredentialIDs := make([][]byte, len(userCreds))

	for i, cred := range userCreds {
		allowedCredentials[i] = protocol.CredentialDescriptor{
			Type:         "public-key",
			CredentialID: cred.ID,
			Transport:    []protocol.AuthenticatorTransport{protocol.Internal},
		}
		allowedCredentialIDs[i] = cred.ID
	}

	// Create mock credential assertion options
	options := &protocol.CredentialAssertion{
		Response: protocol.PublicKeyCredentialRequestOptions{
			Challenge:          challenge,
			AllowedCredentials: allowedCredentials,
			UserVerification:   "preferred",
			Timeout:            int(m.config.ChallengeTimeout.Milliseconds()),
			RelyingPartyID:     m.config.RPID,
		},
	}

	// Create session data
	sessionData := &webauthn.SessionData{
		Challenge:            base64.RawURLEncoding.EncodeToString(challenge),
		UserID:               user.WebAuthnID(),
		UserVerification:     "preferred",
		Extensions:           map[string]interface{}{},
		RelyingPartyID:       m.config.RPID,
		AllowedCredentialIDs: allowedCredentialIDs,
	}

	return options, sessionData, nil
}

// ValidateLogin completes the mock WebAuthn authentication process
func (m *mockWebAuthn) ValidateLogin(user platform.WebAuthnUser, sessionData *webauthn.SessionData, response *protocol.ParsedCredentialAssertionData) (*webauthn.Credential, error) {
	// In a real implementation, this would verify the assertion response signature
	// For mock purposes, we just return a fake credential with updated sign count

	// Find the credential used for this authentication
	userCreds := user.WebAuthnCredentials()
	for _, cred := range userCreds {
		// In a real scenario, we'd match by credential ID from the response
		// For mock, we just return the first credential with incremented counter
		cred.Authenticator.SignCount++
		return &cred, nil
	}

	// If no matching credential found, create a mock one
	credentialID := make([]byte, 32)
	if _, err := rand.Read(credentialID); err != nil {
		return nil, err
	}

	credential := &webauthn.Credential{
		ID:        credentialID,
		PublicKey: make([]byte, 65),
		Authenticator: webauthn.Authenticator{
			AAGUID:    make([]byte, 16),
			SignCount: 2, // Simulate counter increment
		},
		AttestationType: "none",
		Flags: webauthn.CredentialFlags{
			UserPresent:    true,
			UserVerified:   true,
			BackupEligible: false,
			BackupState:    false,
		},
	}

	return credential, nil
}
