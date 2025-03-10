package account

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type account struct {
	// logger
	logger          logit.Logger
	acc             accounting_client.AccountingClient
	merchantStorage storage.Merchant
}

func NewAccount(logger logit.Logger, acc accounting_client.AccountingClient,
	merchantStorage storage.Merchant) module.Account {
	return &account{
		logger:          logger,
		acc:             acc,
		merchantStorage: merchantStorage,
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
	account, err := a.acc.GetAccount(ctx, merchant.WalletID)
	if err != nil {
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
