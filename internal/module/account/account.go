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
	wallet          storage.Wallet
}

func Init(logger logit.Logger,
	acc accounting_client.AccountingClient,
	merchantStorage storage.Merchant,
	wallet storage.Wallet,
) module.Account {
	return &account{
		logger:          logger,
		acc:             acc,
		merchantStorage: merchantStorage,
		wallet:          wallet,
	}
}
func (a *account) GetAccountDetail(ctx context.Context,
	merchantID string) (*dto.AccountDetail, error) {
	id, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		a.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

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
		a.logger.Error(context.Background(),
			"Error Account Module, unable to get account", zap.Error(err))

		return nil, err
	}

	return &dto.AccountDetail{
		ID:             account.Data.ID,
		ParentID:       account.Data.ParentID,
		Name:           account.Data.Name,
		Type:           constant.AccountType(account.Data.Type),
		AccountHolder:  account.Data.AccountHolder,
		NormalBalance:  account.Data.NormalBalance,
		Balance:        account.Data.Balance,
		Status:         constant.AccountStatus(account.Data.Status),
		OpeningBalance: account.Data.OpeningBalance,
		CanGoNegative:  account.Data.CanGoNegative,
		IsInternal:     account.Data.IsInternal,
		CreatedAt:      account.Data.CreatedAt,
		UpdatedAt:      account.Data.UpdatedAt,
	}, nil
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
