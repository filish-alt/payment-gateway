package webauthn

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"

	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
)

type realWebAuthn struct {
	webAuthn *webauthn.WebAuthn
}

// InitWebAuthn creates a real WebAuthn implementation using the go-webauthn library
func InitWebAuthn(config state.BiometricConfig) (platform.WebAuthn, error) {
	wconfig := &webauthn.Config{
		RPDisplayName: config.RPDisplayName,
		RPID:          config.RPID,
		RPOrigins:     config.RPOrigins,
		Timeouts: webauthn.TimeoutsConfig{
			Login: webauthn.TimeoutConfig{
				Enforce: true,
				Timeout: config.ChallengeTimeout,
			},
			Registration: webauthn.TimeoutConfig{
				Enforce: true,
				Timeout: config.ChallengeTimeout,
			},
		},
	}

	wa, err := webauthn.New(wconfig)
	if err != nil {
		return nil, err
	}

	return &realWebAuthn{webAuthn: wa}, nil
}

// BeginRegistration starts the WebAuthn registration process
func (w *realWebAuthn) BeginRegistration(user platform.WebAuthnUser,
	opts ...platform.WebAuthnRegistrationOption) (*protocol.CredentialCreation, *webauthn.SessionData, error) {
	// Convert platform user to go-webauthn user
	webauthnUser := &webAuthnUserWrapper{user: user}

	// Convert platform options to go-webauthn options
	var registrationOpts []webauthn.RegistrationOption
	for _, opt := range opts {
		if waOpt, ok := opt.(webauthn.RegistrationOption); ok {
			registrationOpts = append(registrationOpts, waOpt)
		}
	}

	return w.webAuthn.BeginRegistration(webauthnUser, registrationOpts...)
}

// CreateCredential completes the WebAuthn registration process
func (w *realWebAuthn) CreateCredential(user platform.WebAuthnUser,
	sessionData *webauthn.SessionData, response *protocol.ParsedCredentialCreationData) (*webauthn.Credential, error) {
	// Convert platform user to go-webauthn user
	webauthnUser := &webAuthnUserWrapper{user: user}

	return w.webAuthn.CreateCredential(webauthnUser, *sessionData, response)
}

// BeginLogin starts the WebAuthn authentication process
func (w *realWebAuthn) BeginLogin(user platform.WebAuthnUser,
	opts ...platform.WebAuthnLoginOption) (*protocol.CredentialAssertion, *webauthn.SessionData, error) {
	// Convert platform user to go-webauthn user
	webauthnUser := &webAuthnUserWrapper{user: user}

	// Convert platform options to go-webauthn options
	var loginOpts []webauthn.LoginOption
	for _, opt := range opts {
		if waOpt, ok := opt.(webauthn.LoginOption); ok {
			loginOpts = append(loginOpts, waOpt)
		}
	}

	return w.webAuthn.BeginLogin(webauthnUser, loginOpts...)
}

// ValidateLogin completes the WebAuthn authentication process
func (w *realWebAuthn) ValidateLogin(user platform.WebAuthnUser,
	sessionData *webauthn.SessionData, response *protocol.ParsedCredentialAssertionData) (*webauthn.Credential, error) {
	// Convert platform user to go-webauthn user
	webauthnUser := &webAuthnUserWrapper{user: user}

	return w.webAuthn.ValidateLogin(webauthnUser, *sessionData, response)
}

// webAuthnUserWrapper wraps our platform.WebAuthnUser to implement webauthn.User interface
type webAuthnUserWrapper struct {
	user platform.WebAuthnUser
}

func (w *webAuthnUserWrapper) WebAuthnID() []byte {
	return w.user.WebAuthnID()
}

func (w *webAuthnUserWrapper) WebAuthnName() string {
	return w.user.WebAuthnName()
}

func (w *webAuthnUserWrapper) WebAuthnDisplayName() string {
	return w.user.WebAuthnDisplayName()
}

func (w *webAuthnUserWrapper) WebAuthnIcon() string {
	return w.user.WebAuthnIcon()
}

func (w *webAuthnUserWrapper) WebAuthnCredentials() []webauthn.Credential {
	return w.user.WebAuthnCredentials()
}

func (w *webAuthnUserWrapper) CredentialExcludeList() []protocol.CredentialDescriptor {
	return w.user.CredentialExcludeList()
}
