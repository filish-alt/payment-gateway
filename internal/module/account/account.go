package account

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type account struct {
	// logger
	logger          logit.Logger
	acc             accounting_client.AccountingClient
	merchantStorage storage.Merchant
	UserStorage     storage.Users
	wallet          storage.Wallet
}

func Init(logger logit.Logger,
	acc accounting_client.AccountingClient,
	merchantStorage storage.Merchant,
	UserStorage storage.Users,
	wallet storage.Wallet,
) module.Account {
	return &account{
		logger:          logger,
		acc:             acc,
		merchantStorage: merchantStorage,
		UserStorage:     UserStorage,
		wallet:          wallet,
	}
}

func (a *account) ListAllTransactions(ctx context.Context,
	param pagewave.PgnFltQueryParams) (*response.Response, error) {
	resp, err := a.acc.GetTransactions(ctx, param)
	if err != nil {
		err = errors.ErrAccountingError.Wrap(err, "unable to get transactions")
		a.logger.Error(context.Background(),
			"Error Transaction Module, unable to get accounting transactions", zap.Error(err))

		return nil, err
	}

	var transactions = []accounting_client.Transactions{}
	for _, v := range resp.Data {
		transactions = append(transactions, *v.Transaction)
	}

	return &response.Response{
		OK:       true,
		MetaData: (*response.MetaData)(resp.MetaData),
		Data:     transactions,
	}, nil
}
func (a *account) GetAccountDetail(ctx context.Context,
	merchantID, domain, userID string) (*dto.AccountDetail, error) {
	// Handle USER domain
	if constant.Domain(domain) == constant.User {
		return a.getUserAccountDetail(ctx, userID)
	}

	// Handle MERCHANT domain
	return a.getMerchantAccountDetail(ctx, merchantID)
}

// ----------------------- Helper Functions -----------------------

func (a *account) getUserAccountDetail(ctx context.Context, userID string) (*dto.AccountDetail, error) {
	user, err := a.UserStorage.GetUserByID(ctx, userID)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to get user")
		a.logger.Error(ctx, "unable to get user", zap.String("user-id", userID), zap.Error(err))

		return nil, err
	}

	account, err := a.acc.GetAccount(ctx, user.WalletID)
	if err != nil {
		err = errors.ErrAccountingError.Wrap(err, "unable to get account")
		a.logger.Error(ctx, "unable to get account", zap.Error(err))

		return nil, err
	}

	return buildAccountDetail(account), nil
}

func (a *account) getMerchantAccountDetail(ctx context.Context, merchantID string) (*dto.AccountDetail, error) {
	id, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "invalid merchant id")
		a.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID), zap.Error(err))

		return nil, err
	}

	merchant, err := a.merchantStorage.GetMerchantByID(ctx, id)
	if err != nil {
		return nil, err
	}

	wallet, err := a.wallet.GetPrimaryWalletByMerchantID(ctx, merchant.ID)
	if err != nil {
		return nil, err
	}

	account, err := a.acc.GetAccount(ctx, wallet.WalletID)
	if err != nil {
		err = errors.ErrAccountingError.Wrap(err, "unable to get account")
		a.logger.Error(ctx, "unable to get account", zap.Error(err))

		return nil, err
	}

	return buildAccountDetail(account), nil
}

// ----------------------- Common Builder -----------------------

func buildAccountDetail(account *accounting_client.AccountResponse) *dto.AccountDetail {
	data := account.Data

	return &dto.AccountDetail{
		ID:             data.ID,
		ParentID:       data.ParentID,
		Name:           data.Name,
		Type:           constant.AccountType(data.Type),
		AccountHolder:  data.AccountHolder,
		NormalBalance:  data.NormalBalance,
		Balance:        data.Balance,
		Status:         constant.AccountStatus(data.Status),
		OpeningBalance: data.OpeningBalance,
		CanGoNegative:  data.CanGoNegative,
		IsInternal:     data.IsInternal,
		CreatedAt:      data.CreatedAt,
		UpdatedAt:      data.UpdatedAt,
	}
}
