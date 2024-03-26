package dto

import (
	"database/sql"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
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
	AirtimeAccountIn          string       `json:"airtime_account_in"`
	AirtimeAccountOut         string       `json:"airtime_account_out"`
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

func (v CreateAccountsParams) Validate() error {
	return validation.ValidateStruct(&v,
		validation.Field(&v.MerchantID, validation.Required.Error("discount code is required")),
		validation.Field(&v.AssetAccountID, validation.Required.Error("discount code is required")),
		validation.Field(&v.LiabilityAccountID, validation.Required.Error("discount code is required")),
		validation.Field(&v.EquityAccountID, validation.Required.Error("discount code is required")),
		validation.Field(&v.RevenueAccountID, validation.Required.Error("discount code is required")),
		validation.Field(&v.ExpenseAccountID, validation.Required.Error("discount code is required")),
		validation.Field(&v.BankAccounts, validation.Required.Error("discount code is required")),
		validation.Field(&v.BankIn, validation.Required.Error("discount code is required")),
		validation.Field(&v.BankOut, validation.Required.Error("discount code is required")),
		validation.Field(&v.ReceivableAccount, validation.Required.Error("discount code is required")),
		validation.Field(&v.VatAccount, validation.Required.Error("discount code is required")),
		validation.Field(&v.RetainedEarningsAccount, validation.Required.Error("discount code is required")),
		validation.Field(&v.MerchantRevenue, validation.Required.Error("discount code is required")),
		validation.Field(&v.ReimbursementAccount, validation.Required.Error("discount code is required")),
		validation.Field(&v.GiftAccount, validation.Required.Error("discount code is required")),
		validation.Field(&v.OperationalCostAccount, validation.Required.Error("discount code is required")),
		validation.Field(&v.PgPayable, validation.Required.Error("discount code is required")),
	)
}

type UpdateAccountsParams struct {
	ID                        uuid.UUID `json:"id"`
	TelebirrAccountIn         string    `json:"telebirr_account_in"`
	TelebirrAccountOut        string    `json:"telebirr_account_out"`
	AirtimeAccountIn          string    `json:"airtime_account_in"`
	AirtimeAccountOut         string    `json:"airtime_account_out"`
	EnatBankAccountIn         string    `json:"enat_bank_account_in"`
	EnatBankAccountOut        string    `json:"enat_bank_account_out"`
	CbeAccountCbeBirrCashIn   string    `json:"cbe_account_cbe_birr_cash_in"`
	CbeAccountCbeMobileCashIn string    `json:"cbe_account_cbe_mobile_cash_in"`
	MpesaAccountIn            string    `json:"mpesa_account_in"`
	AmharaBankAccountIn       string    `json:"amhara_bank_account_in"`
	ZemenBankAccountIn        string    `json:"zemen_bank_account_in"`
	EtswitchAccountIn         string    `json:"etswitch_account_in"`
}
