package auth

import (
	"context"
	"paymentgateway/internal/constant/model/dto"

	"github.com/go-webauthn/webauthn/webauthn"
)

// SessionCacheInterface defines the interface for session caching operations
type SessionCacheInterface interface {
	Set(ctx context.Context, key string, value interface{}) error
	Get(ctx context.Context, key string) (*webauthn.SessionData, error)
	Delete(ctx context.Context, key ...string) error
}

// UserPersistenceInterface defines the interface for user persistence operations
type UserPersistenceInterface interface {
	GetUserByID(ctx context.Context, ssoID string) (*dto.UserDetail, error)
	GetUserBiometricData(ctx context.Context, ssoID string) (*dto.BiometricDevice, error)
	UpsertBiometricDevice(ctx context.Context, ssoID string, clientInfo dto.ClientInfo, param dto.EnrollBiometricRequest) (*dto.BiometricDevice, error)
}
