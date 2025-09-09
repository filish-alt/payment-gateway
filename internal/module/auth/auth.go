package auth

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"
	cache "paymentgateway/platform/redis"
	"sync"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/redis/go-redis/v9"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type auth struct {
	logger                   logit.Logger
	authConfig               state.AuthConfig
	biometricConfig          state.BiometricConfig
	redisClient              *redis.Client
	sessionCache             *cache.CacheService[dto.SessionData]
	attemptsCache            *cache.CacheService[dto.AttemptData]
	lockCache                *cache.CacheService[dto.LockData]
	pinCache                 *cache.CacheService[dto.UpdatePinRequest]
	// enrollBiometricChallenge *cache.CacheService[dto.EnrollBiometricChallenge]
	// loginBiometricChallenge  *cache.CacheService[dto.LoginBiometricChallenge]
	sessionStore             *cache.CacheService[webauthn.SessionData]
	webAuthn                 *webauthn.WebAuthn
	cleanupTicker            *time.Ticker
	cleanupDone              chan struct{}
	done                     chan struct{}
	userPersistence          storage.Users
	wg                       *sync.WaitGroup
	acc                      accounting_client.AccountingClient
	account                  storage.Accounts
	accConfig                state.AccountingParams
	sso                      platform.SSO
	sms                      platform.SMS
	mu                       sync.RWMutex
}
type AccountRequest struct {
	ParentID      string
	AccountHolder string
	Name          string
	ChildAccounts map[string]AccountRequest
}

func Init(
	logger logit.Logger,
	authConfig state.AuthConfig,
	biometricConfig state.BiometricConfig,
	redisClient *redis.Client,
	userPersistence storage.Users,
	sso platform.SSO,
	acc accounting_client.AccountingClient,
	account storage.Accounts,
	accConfig state.AccountingParams,
	sms platform.SMS,
) module.Auth {
	manager := &auth{
		logger:          logger,
		authConfig:      authConfig,
		biometricConfig: biometricConfig,
		redisClient:     redisClient,
		sessionCache: cache.NewCacheService[dto.SessionData](
			redisClient,
			authConfig.SessionTimeout,
		),
		attemptsCache: cache.NewCacheService[dto.AttemptData](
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
		// enrollBiometricChallenge: cache.NewCacheService[dto.EnrollBiometricChallenge](
		// 	redisClient,
		// 	biometricConfig.ChallengeTimeout,
		// ),
		// loginBiometricChallenge: cache.NewCacheService[dto.LoginBiometricChallenge](
		// 	redisClient,
		// 	biometricConfig.ChallengeTimeout,
		// ),
		sessionStore: cache.NewCacheService[webauthn.SessionData](
			redisClient,
			biometricConfig.ChallengeTimeout,
		),
		cleanupDone:     make(chan struct{}),
		done:            make(chan struct{}),
		userPersistence: userPersistence,
		wg:              &sync.WaitGroup{},
		acc:             acc,
		account:         account,
		accConfig:       accConfig,
		sso:             sso,
		sms:             sms,
		mu:              sync.RWMutex{},
	}

	// Initialize WebAuthn
	if err := manager.InitializeWebAuthn(); err != nil {
		logger.Error(context.Background(),
			"Failed to initialize WebAuthn", zap.Error(err))
	}

	// Start cleanup routine
	manager.startCleanupRoutine()

	return manager
}
func (a *auth) Token(ctx context.Context,
	tokenRequest *dto.SSOTokenRequest) (*dto.SSOTokenResponse, bool, error) {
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
	userExists, err := a.userPersistence.CheckIfUserExists(ctx, userInfo.Sub)
	if err != nil {
		return nil, false, err
	}

	token.IsNewUser = !userExists
	user := dto.Users{}

	if !userExists {
		u, err := a.userPersistence.CreateUsers(ctx, userInfo.Sub)
		if err != nil {
			return nil, false, err
		}

		user = *u
	} else {
		u, err := a.userPersistence.GetUserByID(ctx, userInfo.Sub)
		if err != nil {
			return nil, false, err
		}

		user = *u.ConvertToUsers()
	}

	if user.WalletID == "" {
		promise.PushJob(ctx, a.logger, promise.SetParams(promise.RetryParams{
			InitialInterval: 1 * time.Minute,
		}), promise.Job[*accounting_client.AccountResponse]{
			Name: fmt.Sprintf("create-user-debit-wallet-%v", userInfo.Sub),
			Operation: func(ctx context.Context) (*accounting_client.AccountResponse, error) {
				acc, err := a.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
					ParentID:      a.accConfig.UserWalletParentAccount,
					AccountHolder: userInfo.Sub,
					Name:          userInfo.FirstName,
					Balance:       decimal.Zero,
				})
				if err != nil {
					return nil, err
				}
				return acc, nil
			},
			OnSuccess: func(ctx context.Context, account *accounting_client.AccountResponse) error {
				if _, err := a.userPersistence.UpdateUsers(ctx, dto.UpdateUser{
					SsoID:    userInfo.Sub,
					WalletID: account.Data.ID,
				}); err != nil {
					return err
				}
				return nil
			},
		})
	}

	if user.PGReceivableWalletID == "" {
		// create user debit wallet with his sso user id as account holder
		promise.PushJob(ctx, a.logger, promise.SetParams(promise.RetryParams{
			InitialInterval: 1 * time.Minute,
		}), promise.Job[*accounting_client.AccountResponse]{
			Name: fmt.Sprintf("create-user-wallet-%v", userInfo.Sub),
			Operation: func(ctx context.Context) (*accounting_client.AccountResponse, error) {
				acc, err := a.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
					ParentID:      a.accConfig.UserPgReceivableAccount,
					AccountHolder: userInfo.Sub,
					Name:          userInfo.FirstName,
					Balance:       decimal.Zero,
				})
				if err != nil {
					return nil, err
				}
				return acc, nil
			},
			OnSuccess: func(ctx context.Context, account *accounting_client.AccountResponse) error {
				if _, err := a.userPersistence.UpdateUsers(ctx, dto.UpdateUser{
					SsoID:                userInfo.Sub,
					PGReceivableWalletID: account.Data.ID,
				}); err != nil {
					return err
				}
				return nil
			},
		})

		return token, !userExists, nil
	}

	return token, !userExists, nil
}
