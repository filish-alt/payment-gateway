package mockClient

import (
	"context"
	"fmt"
	"net/http"

	AccountClient "dev.azure.com/2f-capital/go-packages/accounting_client.git"
	db_pgnflt "dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
)

func (mac *MockAccountingClient) CreateAccount(ctx context.Context, accParam AccountClient.CreateAccountRequest) (
	*AccountClient.AccountResponse, error) {
	var err AccountClient.ErrorResponse
	if accParam.AccountHolder == "" || accParam.Name == "" || accParam.ParentID == "" {
		err.Error.ErrorCode = http.StatusBadRequest
		err.Error.ErrorMessage = "invalid account information provided"
		return nil, fmt.Errorf("invalid account information provided")
	}

	var account = AccountClient.Account{
		AccountHolder: accParam.AccountHolder,
		Name:          accParam.Name,
		ID:            fmt.Sprintf("%s-%s", accParam.ParentID[:4], uuid.New().String()),
		Balance:       accParam.Balance,
		ParentID:      accParam.ParentID,
		Status:        AccountClient.AccountStatusActive,
	}
	var parentExist = false
	for _, v := range mac.MockAccounts {
		if accParam.ParentID == v.ID && v.Status == AccountClient.AccountStatusActive {
			account.NormalBalance = v.NormalBalance
			parentExist = true
			v.Type = AccountClient.AccountTypeHead
			account.Status = AccountClient.AccountStatusActive
		}
	}
	if !parentExist {
		err.Error.ErrorCode = http.StatusBadRequest
		return nil, fmt.Errorf("parent account doesn't exits")
	}

	mac.MockAccounts = append(mac.MockAccounts, account)
	resp := &AccountClient.AccountResponse{
		Data: account,
	}
	return resp, nil
}
func (acc *MockAccountingClient) GetAccounts(ctx context.Context, param db_pgnflt.PgnFltQueryParams) (*AccountClient.GetAccounts, error) {
	return &AccountClient.GetAccounts{
		Data: acc.MockAccounts,
	}, nil
}
func (acc *MockAccountingClient) GetAccount(ctx context.Context, id string) (*AccountClient.AccountResponse, error) {
	if id == "" {
		return nil, fmt.Errorf("invalid account id provided")
	}
	var account AccountClient.Account
	var exist = false
	for _, v := range acc.MockAccounts {
		if v.ID == id {
			account = v
			exist = true
		}
	}
	if !exist {
		return nil, fmt.Errorf("invalid account id provided")
	} else if account.Status != AccountClient.AccountStatusActive {
		return nil, fmt.Errorf("account is deactivated plese contact company")
	}
	return &AccountClient.AccountResponse{
		Data: account,
	}, nil
}
func (acc *MockAccountingClient) GetAccountByHolder(ctx context.Context, accountHolder string) (
	*AccountClient.GetAccountsResponse, error) {
	if accountHolder == "" {
		return nil, fmt.Errorf("invalid account id provided")
	}
	var account []AccountClient.Account
	var exist = false
	for _, v := range acc.MockAccounts {
		if v.AccountHolder == accountHolder && v.Status == AccountClient.AccountStatusActive {
			account = append(account, v)
			exist = true
		}
	}
	if !exist {
		return nil, fmt.Errorf("account not found")
	}
	return &AccountClient.GetAccountsResponse{
		Data: account,
	}, nil
}
func (acc *MockAccountingClient) ChangeStatus(ctx context.Context, id string, status AccountClient.AccountStatus) (
	*AccountClient.AccountResponse, error) {
	if id == "" {
		return nil, fmt.Errorf("invalid account information provided")
	}
	var account AccountClient.Account
	for k, v := range acc.MockAccounts {
		if v.ID == id {
			acc.MockAccounts[k].Status = status
			return &AccountClient.AccountResponse{
				Data: account,
			}, nil
		}
	}
	return nil, fmt.Errorf("invalid account id provided")
}
