package auth

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"
	cache "paymentgateway/platform/redis"
	"sync"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/go-redis/redis/v8"
)

type auth struct {
	logger          logit.Logger
	authConfig      state.AuthConfig
	redisClient     *redis.Client
	sessionCache    *cache.CacheService[dto.SessionData]
	attemptsCache   *cache.CacheService[dto.LoginAttemptData]
	lockCache       *cache.CacheService[dto.LockData]
	pinCache        *cache.CacheService[dto.UpdatePinRequest]
	cleanupTicker   *time.Ticker
	cleanupDone     chan struct{}
	done            chan struct{}
	userPersistence storage.Users
	sso             platform.SSO
	sms             platform.SMS
	mu              sync.RWMutex
}

func Init(
	logger logit.Logger,
	authConfig state.AuthConfig,
	redisClient *redis.Client,
	userPersistence storage.Users,
	sso platform.SSO,
	sms platform.SMS,
) module.Auth {
	manager := &auth{
		logger:      logger,
		authConfig:  authConfig,
		redisClient: redisClient,
		sessionCache: cache.NewCacheService[dto.SessionData](
			redisClient,
			authConfig.SessionTimeout,
		),
		attemptsCache: cache.NewCacheService[dto.LoginAttemptData](
			redisClient,
			authConfig.LoginLockDuration*2, // Keep attempts data longer than lock duration
		),
		lockCache: cache.NewCacheService[dto.LockData](
			redisClient,
			authConfig.LoginLockDuration,
		),
		pinCache: cache.NewCacheService[dto.UpdatePinRequest](
			redisClient,
			authConfig.PinOtpDuration,
		),
		cleanupDone:     make(chan struct{}),
		done:            make(chan struct{}),
		userPersistence: userPersistence,
		sso:             sso,
		sms:             sms,
		mu:              sync.RWMutex{},
	}

	// Start cleanup routine
	manager.startCleanupRoutine()

	return manager
}
func (a *auth) Token(ctx context.Context, tokenRequest *dto.SSOTokenRequest) (*dto.SSOTokenResponse, bool, error) {
	// get access token from sso
	token, err := a.sso.Token(ctx, tokenRequest)
	if err != nil {
		return nil, false, err
	}

	// get userinfo from sso
	userInfo, err := a.sso.UserInfo(ctx, token.AccessToken)
	if err != nil {
		return nil, false, err
	}
	//check if usesr exists
	ok, err := a.userPersistence.CheckIfUserExists(ctx, userInfo.Sub)
	if err != nil {
		return nil, false, err
	}

	if !ok { // if user does not exis
		_, err := a.userPersistence.CreateUsers(ctx, userInfo.Sub)
		if err != nil {
			return nil, false, err
		}
		// TODO: Assign Role to user
		return token, true, nil
	}

	return token, false, nil
}
