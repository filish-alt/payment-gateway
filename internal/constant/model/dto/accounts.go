package dto

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Account struct {
	ID                        uuid.UUID
	MerchantID                uuid.UUID
	AssetAccountID            string
	LiabilityAccountID        string
	EquityAccountID           string
	RevenueAccountID          string
	ExpenseAccountID          string
	BankAccounts              string
	BankIn                    string
	BankOut                   string
	TelebirrAccountIn         string
	TelebirrAccountOut        string
	EnatBankAccountIn         string
	EnatBankAccountOut        string
	CbeAccountCbeBirrCashIn   string
	CbeAccountCbeMobileCashIn string
	MpesaAccountIn            string
	AmharaBankAccountIn       string
	ZemenBankAccountIn        string
	EtswitchAccountIn         string
	ReceivableAccount         string
	VatAccount                string
	RetainedEarningsAccount   string
	MerchantRevenue           string
	ReimbursementAccount      string
	GiftAccount               string
	OperationalCostAccount    string
	PgPayable                 string
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
	DeletedAt                 sql.NullTime
}

type CreateAccountsParams struct {
	MerchantID              uuid.UUID
	AssetAccountID          string
	LiabilityAccountID      string
	EquityAccountID         string
	RevenueAccountID        string
	ExpenseAccountID        string
	BankAccounts            string
	BankIn                  string
	BankOut                 string
	ReceivableAccount       string
	VatAccount              string
	RetainedEarningsAccount string
	MerchantRevenue         string
	ReimbursementAccount    string
	GiftAccount             string
	OperationalCostAccount  string
	PgPayable               string
}
type UpdateAccountsParams struct {
	ID                        uuid.UUID
	TelebirrAccountIn         string
	TelebirrAccountOut        string
	EnatBankAccountIn         string
	EnatBankAccountOut        string
	CbeAccountCbeBirrCashIn   string
	CbeAccountCbeMobileCashIn string
	MpesaAccountIn            string
	AmharaBankAccountIn       string
	ZemenBankAccountIn        string
	EtswitchAccountIn         string
}
