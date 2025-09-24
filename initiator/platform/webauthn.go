package platform

import (
	"context"
	"paymentgateway/internal/constant/state"
	mockWebAuthn "paymentgateway/mock/platform/webauthn"
	"paymentgateway/platform"
	realWebAuthn "paymentgateway/platform/webauthn"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"go.uber.org/zap"
)

// InitWebAuthn creates a real WebAuthn implementation using the go-webauthn library
func InitWebAuthn(ctx context.Context, log logit.Logger, config state.BiometricConfig) platform.WebAuthn {
	webAuthn, err := realWebAuthn.InitWebAuthn(config)
	if err != nil {
		log.Fatal(ctx, "Failed to initialize WebAuthn", zap.Error(err))
	}

	return webAuthn
}

// InitWebAuthnMock creates a mock WebAuthn implementation for testing
func InitWebAuthnMock(log logit.Logger, config state.BiometricConfig) platform.WebAuthn {
	return mockWebAuthn.InitMockWebAuthn(config)
}
