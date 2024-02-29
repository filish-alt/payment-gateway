package dto

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Account struct {
	ID                        uuid.UUID    `json:"id"`
	MerchantID                uuid.UUID    `json:"merchant_id"`
	AssetAccountID            string       `json:"asset_account_id"`
	LiabilityAccountID        string       `json:"liability_account_id"`
	EquityAccountID           string       `json:"equity_account_id"`
	RevenueAccountID          string       `json:"revenue_account_id"`
	ExpenseAccountID          string       `json:"expense_account_id"`
	BankAccounts              string       `json:"bank_accounts"`
	BankIn                    string       `json:"bank_in"`
	BankOut                   string       `json:"bank_out"`
	TelebirrAccountIn         string       `json:"telebirr_account_in"`
	TelebirrAccountOut        string       `json:"telebirr_account_out"`
	EnatBankAccountIn         string       `json:"enat_bank_account_in"`
	EnatBankAccountOut        string       `json:"enat_bank_account_out"`
	CbeAccountCbeBirrCashIn   string       `json:"cbe_account_cbe_birr_cash_in"`
	CbeAccountCbeMobileCashIn string       `json:"cbe_account_cbe_mobile_cash_in"`
	MpesaAccountIn            string       `json:"mpesa_account_in"`
	AmharaBankAccountIn       string       `json:"amhara_bank_account_in"`
	ZemenBankAccountIn        string       `json:"zemen_bank_account_in"`
	EtswitchAccountIn         string       `json:"etswitch_account_in"`
	ReceivableAccount         string       `json:"receivable_account"`
	VatAccount                string       `json:"vat_account"`
	RetainedEarningsAccount   string       `json:"retained_earnings_account"`
	MerchantRevenue           string       `json:"merchant_revenue"`
	ReimbursementAccount      string       `json:"reimbursement_account"`
	GiftAccount               string       `json:"gift_account"`
	OperationalCostAccount    string       `json:"operational_cost_account"`
	PgPayable                 string       `json:"pg_payable"`
	CreatedAt                 time.Time    `json:"created_at"`
	UpdatedAt                 time.Time    `json:"updated_at"`
	DeletedAt                 sql.NullTime `json:"deleted_at"`
}

type CreateAccountsParams struct {
	MerchantID              uuid.UUID `json:"merchant_id"`
	AssetAccountID          string    `json:"asset_account_id"`
	LiabilityAccountID      string    `json:"liability_account_id"`
	EquityAccountID         string    `json:"equity_account_id"`
	RevenueAccountID        string    `json:"revenue_account_id"`
	ExpenseAccountID        string    `json:"expense_account_id"`
	BankAccounts            string    `json:"bank_accounts"`
	BankIn                  string    `json:"bank_in"`
	BankOut                 string    `json:"bank_out"`
	ReceivableAccount       string    `json:"receivable_account"`
	VatAccount              string    `json:"vat_account"`
	RetainedEarningsAccount string    `json:"retained_earnings_account"`
	MerchantRevenue         string    `json:"merchant_revenue"`
	ReimbursementAccount    string    `json:"reimbursement_account"`
	GiftAccount             string    `json:"gift_account"`
	OperationalCostAccount  string    `json:"operational_cost_account"`
	PgPayable               string    `json:"pg_payable"`
}
type UpdateAccountsParams struct {
	ID                        uuid.UUID `json:"id"`
	TelebirrAccountIn         string    `json:"telebirr_account_in"`
	TelebirrAccountOut        string    `json:"telebirr_account_out"`
	EnatBankAccountIn         string    `json:"enat_bank_account_in"`
	EnatBankAccountOut        string    `json:"enat_bank_account_out"`
	CbeAccountCbeBirrCashIn   string    `json:"cbe_account_cbe_birr_cash_in"`
	CbeAccountCbeMobileCashIn string    `json:"cbe_account_cbe_mobile_cash_in"`
	MpesaAccountIn            string    `json:"mpesa_account_in"`
	AmharaBankAccountIn       string    `json:"amhara_bank_account_in"`
	ZemenBankAccountIn        string    `json:"zemen_bank_account_in"`
	EtswitchAccountIn         string    `json:"etswitch_account_in"`
}
