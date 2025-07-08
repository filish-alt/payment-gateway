package account

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"go.uber.org/zap"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
)

type account struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func NewAccount(persistence persistencedb.PersistenceDB, logger logit.Logger) storage.Accounts {
	return &account{
		persistenceQueries: persistence,
		logger:             logger,
	}
}
func (a *account) CreateAccount(ctx context.Context,
	req dto.CreateAccountsParams) (*dto.Account, error) {
	acc, err := a.persistenceQueries.CreateAccounts(ctx,
		db.CreateAccountsParams{
			MerchantID:              sql.UUIDOrNull(req.MerchantID),
			AssetAccountID:          req.AssetAccountID,
			UserID:                  sql.StringOrNull(req.UserID),
			LiabilityAccountID:      req.LiabilityAccountID,
			EquityAccountID:         req.EquityAccountID,
			RevenueAccountID:        req.RevenueAccountID,
			ExpenseAccountID:        req.ExpenseAccountID,
			BankAccounts:            req.BankAccounts,
			BankIn:                  req.BankIn,
			BankOut:                 req.BankOut,
			ReceivableAccount:       req.ReceivableAccount,
			VatAccount:              req.VatAccount,
			RetainedEarningsAccount: req.RetainedEarningsAccount,
			MerchantRevenue:         req.MerchantRevenue,
			ReimbursementAccount:    req.ReimbursementAccount,
			GiftAccount:             req.GiftAccount,
			OperationalCostAccount:  req.OperationalCostAccount,
			PgPayable:               req.PgPayable,
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create account")
		a.logger.Error(ctx,
			"unable to create account", zap.Error(err))

		return nil, err
	}

	return &dto.Account{
		ID:                        acc.ID,
		UserID:                    acc.UserID.String,
		MerchantID:                acc.MerchantID.UUID,
		AssetAccountID:            acc.AssetAccountID,
		LiabilityAccountID:        acc.LiabilityAccountID,
		EquityAccountID:           acc.EquityAccountID,
		RevenueAccountID:          acc.RevenueAccountID,
		ExpenseAccountID:          acc.ExpenseAccountID,
		BankAccounts:              acc.BankAccounts,
		BankIn:                    acc.BankIn,
		BankOut:                   acc.BankOut,
		TelebirrAccountIn:         acc.TelebirrAccountIn.String,
		TelebirrAccountOut:        acc.TelebirrAccountOut.String,
		AirtimeAccountIn:          acc.AirtimeAccountIn.String,
		AirtimeAccountOut:         acc.AirtimeAccountOut.String,
		EnatBankAccountIn:         acc.EnatBankAccountIn.String,
		EnatBankAccountOut:        acc.EnatBankAccountOut.String,
		CbeAccountCbeBirrCashIn:   acc.CbeAccountCbeBirrCashIn.String,
		CbeAccountCbeMobileCashIn: acc.CbeAccountCbeMobileCashIn.String,
		MpesaAccountIn:            acc.MpesaAccountIn.String,
		AmharaBankAccountIn:       acc.AmharaBankAccountIn.String,
		ZemenBankAccountIn:        acc.ZemenBankAccountIn.String,
		EtswitchAccountIn:         acc.EtswitchAccountIn.String,
		ReceivableAccount:         acc.ReceivableAccount,
		VatAccount:                acc.VatAccount,
		RetainedEarningsAccount:   acc.RetainedEarningsAccount,
		MerchantRevenue:           acc.MerchantRevenue,
		ReimbursementAccount:      acc.ReimbursementAccount,
		GiftAccount:               acc.GiftAccount,
		OperationalCostAccount:    acc.OperationalCostAccount,
		PgPayable:                 acc.PgPayable,
		CreatedAt:                 acc.CreatedAt,
		UpdatedAt:                 acc.UpdatedAt,
	}, nil
}
func (a *account) UpdateAccount(ctx context.Context, req dto.UpdateAccountsParams) (*dto.Account, error) {
	acc, err := a.persistenceQueries.UpdateAccounts(ctx, db.UpdateAccountsParams{
		ID:                        req.ID,
		TelebirrAccountIn:         sql.StringOrNull(req.TelebirrAccountIn),
		TelebirrAccountOut:        sql.StringOrNull(req.TelebirrAccountOut),
		AirtimeAccountIn:          sql.StringOrNull(req.AirtimeAccountIn),
		AirtimeAccountOut:         sql.StringOrNull(req.AirtimeAccountOut),
		EnatBankAccountIn:         sql.StringOrNull(req.EnatBankAccountIn),
		EnatBankAccountOut:        sql.StringOrNull(req.EnatBankAccountOut),
		CbeAccountCbeBirrCashIn:   sql.StringOrNull(req.CbeAccountCbeBirrCashIn),
		CbeAccountCbeMobileCashIn: sql.StringOrNull(req.CbeAccountCbeMobileCashIn),
		MpesaAccountIn:            sql.StringOrNull(req.MpesaAccountIn),
		AmharaBankAccountIn:       sql.StringOrNull(req.AmharaBankAccountIn),
		ZemenBankAccountIn:        sql.StringOrNull(req.ZemenBankAccountIn),
		EtswitchAccountIn:         sql.StringOrNull(req.EtswitchAccountIn),
	})
	if err != nil {
		return nil, err
	}

	return &dto.Account{
		ID:                        acc.ID,
		MerchantID:                acc.MerchantID.UUID,
		UserID:                    acc.UserID.String,
		AssetAccountID:            acc.AssetAccountID,
		LiabilityAccountID:        acc.LiabilityAccountID,
		EquityAccountID:           acc.EquityAccountID,
		RevenueAccountID:          acc.RevenueAccountID,
		ExpenseAccountID:          acc.ExpenseAccountID,
		BankAccounts:              acc.BankAccounts,
		BankIn:                    acc.BankIn,
		BankOut:                   acc.BankOut,
		TelebirrAccountIn:         acc.TelebirrAccountIn.String,
		TelebirrAccountOut:        acc.TelebirrAccountOut.String,
		AirtimeAccountIn:          acc.AirtimeAccountIn.String,
		AirtimeAccountOut:         acc.AirtimeAccountOut.String,
		EnatBankAccountIn:         acc.EnatBankAccountIn.String,
		EnatBankAccountOut:        acc.EnatBankAccountOut.String,
		CbeAccountCbeBirrCashIn:   acc.CbeAccountCbeBirrCashIn.String,
		CbeAccountCbeMobileCashIn: acc.CbeAccountCbeMobileCashIn.String,
		MpesaAccountIn:            acc.MpesaAccountIn.String,
		AmharaBankAccountIn:       acc.AmharaBankAccountIn.String,
		ZemenBankAccountIn:        acc.ZemenBankAccountIn.String,
		EtswitchAccountIn:         acc.EtswitchAccountIn.String,
		ReceivableAccount:         acc.ReceivableAccount,
		VatAccount:                acc.VatAccount,
		RetainedEarningsAccount:   acc.RetainedEarningsAccount,
		MerchantRevenue:           acc.MerchantRevenue,
		ReimbursementAccount:      acc.ReimbursementAccount,
		GiftAccount:               acc.GiftAccount,
		OperationalCostAccount:    acc.OperationalCostAccount,
		PgPayable:                 acc.PgPayable,
		CreatedAt:                 acc.CreatedAt,
		UpdatedAt:                 acc.UpdatedAt,
	}, nil
}
func (a *account) GetAccount(ctx context.Context,
	merchantID uuid.UUID, userID string) (*dto.Account, bool, error) {
	acc, err := a.persistenceQueries.GetAccounts(ctx, db.GetAccountsParams{
		MerchantID: sql.UUIDOrNull(merchantID),
		UserID:     sql.StringOrNull(userID),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err = errors.ErrNoRecordFound.Wrap(err, "account not found for given merchant")
			a.logger.Error(ctx, "account not found for given merchant", zap.Error(err))

			return nil, false, nil
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get account information")
		a.logger.Error(ctx, "unable to find account information due to db error", zap.Error(err))

		return nil, false, err
	}

	return &dto.Account{
		ID:                        acc.ID,
		UserID:                    acc.UserID.String,
		MerchantID:                acc.MerchantID.UUID,
		AssetAccountID:            acc.AssetAccountID,
		LiabilityAccountID:        acc.LiabilityAccountID,
		EquityAccountID:           acc.EquityAccountID,
		RevenueAccountID:          acc.RevenueAccountID,
		ExpenseAccountID:          acc.ExpenseAccountID,
		BankAccounts:              acc.BankAccounts,
		BankIn:                    acc.BankIn,
		BankOut:                   acc.BankOut,
		TelebirrAccountIn:         acc.TelebirrAccountIn.String,
		TelebirrAccountOut:        acc.TelebirrAccountOut.String,
		AirtimeAccountIn:          acc.AirtimeAccountIn.String,
		AirtimeAccountOut:         acc.AirtimeAccountOut.String,
		EnatBankAccountIn:         acc.EnatBankAccountIn.String,
		EnatBankAccountOut:        acc.EnatBankAccountOut.String,
		CbeAccountCbeBirrCashIn:   acc.CbeAccountCbeBirrCashIn.String,
		CbeAccountCbeMobileCashIn: acc.CbeAccountCbeMobileCashIn.String,
		MpesaAccountIn:            acc.MpesaAccountIn.String,
		AmharaBankAccountIn:       acc.AmharaBankAccountIn.String,
		ZemenBankAccountIn:        acc.ZemenBankAccountIn.String,
		EtswitchAccountIn:         acc.EtswitchAccountIn.String,
		ReceivableAccount:         acc.ReceivableAccount,
		VatAccount:                acc.VatAccount,
		RetainedEarningsAccount:   acc.RetainedEarningsAccount,
		MerchantRevenue:           acc.MerchantRevenue,
		ReimbursementAccount:      acc.ReimbursementAccount,
		GiftAccount:               acc.GiftAccount,
		OperationalCostAccount:    acc.OperationalCostAccount,
		PgPayable:                 acc.PgPayable,
		CreatedAt:                 acc.CreatedAt,
		UpdatedAt:                 acc.UpdatedAt,
	}, true, nil
}
