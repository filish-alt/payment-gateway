package auth

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant/errors"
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
	"github.com/google/uuid"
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

	_, exists, err := a.account.GetAccount(ctx, uuid.Nil, userInfo.Sub)
	if err != nil {
		return nil, false, err
	}

	if !userExists {
		_, err = a.userPersistence.CreateUsers(ctx, userInfo.Sub)
		if err != nil {
			return nil, false, err
		}
	}

	if !exists {
		promise.PushJob(ctx, a.log, promise.SetParams(promise.RetryParams{
			InitialInterval: 1 * time.Minute,
		}), promise.Job[*accounting_client.AccountResponse]{
			Name: fmt.Sprintf("create-use-wallet-%v", userInfo.Sub),
			Operation: func(ctx context.Context) (*accounting_client.AccountResponse, error) {
				return a.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
					ParentID:      a.accConfig.MerchantsAccountParentID,
					AccountHolder: userInfo.Sub,
					Name:          userInfo.FirstName,
					Balance:       decimal.Zero,
				})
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
		// create user wallet with his sso user id as account holder
		promise.PushJob(ctx, a.log, promise.SetParams(promise.RetryParams{
			InitialInterval: 1 * time.Minute,
		}), promise.Job[*dto.CreateAccountsParams]{
			Name: fmt.Sprintf("create-user-wallet-%v", userInfo.Sub),
			Operation: func(ctx context.Context) (*dto.CreateAccountsParams, error) {
				accounts := map[string]AccountRequest{
					"asset": {
						ParentID:      "1000",
						Name:          fmt.Sprintf("%v_asset", userInfo.FirstName),
						AccountHolder: userInfo.Sub,
						ChildAccounts: map[string]AccountRequest{
							"bank_account": {
								Name:          fmt.Sprintf("%v_bank_account", userInfo.FirstName),
								AccountHolder: userInfo.Sub,
								ChildAccounts: map[string]AccountRequest{
									"bank_account_in": {
										AccountHolder: userInfo.Sub,
										Name:          fmt.Sprintf("%v_bank_account_in", userInfo.FirstName),
									},
									"bank_account_out": {
										AccountHolder: userInfo.Sub,
										Name:          fmt.Sprintf("%v_bank_account_out", userInfo.FirstName),
									},
								},
							},
							"receivable": {
								AccountHolder: userInfo.Sub,
								Name:          fmt.Sprintf("%v_receivable", userInfo.FirstName),
							},
						},
					},
					"liability": {
						ParentID:      "2000",
						AccountHolder: userInfo.Sub,
						Name:          fmt.Sprintf("%v_liability", userInfo.FirstName),
						ChildAccounts: map[string]AccountRequest{
							"vat": {
								AccountHolder: userInfo.Sub,
								Name:          fmt.Sprintf("%v_vat", userInfo.FirstName),
							},
							"pgPayable": {
								AccountHolder: userInfo.Sub,
								Name:          fmt.Sprintf("%v_pg_payable", userInfo.FirstName),
							},
						},
					},
					"equity": {
						ParentID:      "3000",
						AccountHolder: userInfo.Sub,
						Name:          fmt.Sprintf("%v_equity", userInfo.FirstName),
						ChildAccounts: map[string]AccountRequest{
							"retained": {
								AccountHolder: userInfo.Sub,
								Name:          fmt.Sprintf("%v_retained", userInfo.FirstName),
							},
						},
					},
					"revenue": {
						ParentID:      "4000",
						AccountHolder: userInfo.Sub,
						Name:          fmt.Sprintf("%v_revenue", userInfo.FirstName),
						ChildAccounts: map[string]AccountRequest{
							"merchantRevenue": {
								AccountHolder: userInfo.Sub,
								Name:          fmt.Sprintf("%v_merchant_revenue", userInfo.FirstName),
							},
						},
					},
					"expense": {
						ParentID:      "5000",
						AccountHolder: userInfo.Sub,
						Name:          fmt.Sprintf("%v_expense", userInfo.FirstName),
						ChildAccounts: map[string]AccountRequest{
							"reimbursement": {
								AccountHolder: userInfo.Sub,
								Name:          fmt.Sprintf("%v_reimbursement", userInfo.FirstName),
							},
							"gift": {
								AccountHolder: userInfo.Sub,
								Name:          fmt.Sprintf("%v_gift", userInfo.FirstName),
							},
							"operation": {
								AccountHolder: userInfo.Sub,
								Name:          fmt.Sprintf("%v_operation", userInfo.FirstName),
							},
						},
					},
				}
				createdAccounts := make(map[string]string)

				a.AccountRegister(ctx, accounts, createdAccounts, "")
				a.wg.Wait()
				return &dto.CreateAccountsParams{
					MerchantID:              uuid.Nil,
					UserID:                  userInfo.Sub,
					AssetAccountID:          createdAccounts["asset"],
					LiabilityAccountID:      createdAccounts["liability"],
					EquityAccountID:         createdAccounts["equity"],
					RevenueAccountID:        createdAccounts["revenue"],
					ExpenseAccountID:        createdAccounts["expense"],
					BankAccounts:            createdAccounts["bank_account"],
					BankIn:                  createdAccounts["bank_account_in"],
					BankOut:                 createdAccounts["bank_account_out"],
					ReceivableAccount:       createdAccounts["receivable"],
					VatAccount:              createdAccounts["vat"],
					RetainedEarningsAccount: createdAccounts["retained"],
					MerchantRevenue:         createdAccounts["merchantRevenue"],
					ReimbursementAccount:    createdAccounts["reimbursement"],
					GiftAccount:             createdAccounts["gift"],
					OperationalCostAccount:  createdAccounts["operation"],
					PgPayable:               createdAccounts["pgPayable"],
				}, nil
			},
			OnSuccess: func(ctx context.Context, account *dto.CreateAccountsParams) error {
				fmt.Println("Create account start execution")
				if err := account.Validate(); err != nil {
					return errors.ErrUnableToCreate.Wrap(err,
						"Incomplete account creation params")
				}
				_, err := a.account.CreateAccount(ctx, *account)
				return err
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
