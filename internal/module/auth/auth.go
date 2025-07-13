package auth

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"
	"sync"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/shopspring/decimal"
)

type auth struct {
	log logit.Logger
	// companyUsersPersistence
	sso             platform.SSO
	userPersistence storage.Users
	wg              *sync.WaitGroup
	mu              *sync.Mutex
	acc             accounting_client.AccountingClient
	account         storage.Accounts
	accConfig       state.AccountingParams
}
type AccountRequest struct {
	ParentID      string
	AccountHolder string
	Name          string
	ChildAccounts map[string]AccountRequest
}

func Init(log logit.Logger,
	sso platform.SSO,
	acc accounting_client.AccountingClient,
	account storage.Accounts,
	accConfig state.AccountingParams,
	userPersistence storage.Users) module.Auth {
	return &auth{
		log:             log,
		sso:             sso,
		userPersistence: userPersistence,
		wg:              &sync.WaitGroup{},
		mu:              &sync.Mutex{},
		acc:             acc,
		account:         account,
		accConfig:       accConfig,
	}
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

		user = *u
	}

	if user.WalletID == "" {
		promise.PushJob(ctx, a.log, promise.SetParams(promise.RetryParams{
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
		promise.PushJob(ctx, a.log, promise.SetParams(promise.RetryParams{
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
func (a *auth) AccountRegister(
	ctx context.Context,
	accounts map[string]AccountRequest,
	createdAccounts map[string]string,
	parentID string,
) {
	for i := range accounts {
		a.wg.Add(1)

		go func(i string) {
			defer a.wg.Done()

			acc := accounts[i].ParentID
			if acc == "" {
				acc = parentID
			}

			account, err := a.acc.CreateAccount(ctx,
				accounting_client.CreateAccountRequest{
					ParentID:      acc,
					AccountHolder: accounts[i].AccountHolder,
					Name:          accounts[i].Name,
					Balance:       decimal.Zero,
				})
			if err != nil {
				return
			}

			a.mu.Lock()
			defer a.mu.Unlock()

			createdAccounts[i] = account.Data.ID
			a.AccountRegister(ctx, accounts[i].ChildAccounts, createdAccounts, account.Data.ID)
		}(i)
	}
}
