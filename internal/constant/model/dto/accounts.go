package dto

import (
	"database/sql"
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Account represents an account entity with various financial account details.
type Account struct {
	// Unique identifier for the account.
	ID uuid.UUID `json:"id"`
	// Unique identifier for the associated merchant.
	MerchantID uuid.UUID `json:"merchant_id"`
	// Identifier for the asset account.
	AssetAccountID string `json:"asset_account_id"`
	// Identifier for the liability account.
	LiabilityAccountID string `json:"liability_account_id"`
	// Identifier for the equity account.
	EquityAccountID string `json:"equity_account_id"`
	// Identifier for the revenue account.
	RevenueAccountID string `json:"revenue_account_id"`
	// Identifier for the expense account.
	ExpenseAccountID string `json:"expense_account_id"`
	// Identifier for the bank accounts.
	BankAccounts string `json:"bank_accounts"`
	// Identifier for the bank in account.
	BankIn string `json:"bank_in"`
	// Identifier for the bank out account.
	BankOut string `json:"bank_out"`
	// Identifier for the Telebirr account in.
	TelebirrAccountIn string `json:"telebirr_account_in"`
	// Identifier for the Telebirr account out.
	TelebirrAccountOut string `json:"telebirr_account_out"`
	// Identifier for the airtime account in.
	AirtimeAccountIn string `json:"airtime_account_in"`
	// Identifier for the airtime account out.
	AirtimeAccountOut string `json:"airtime_account_out"`
	// Identifier for the Enat Bank account in.
	EnatBankAccountIn string `json:"enat_bank_account_in"`
	// Identifier for the Enat Bank account out.
	EnatBankAccountOut string `json:"enat_bank_account_out"`
	// Identifier for the CBE account CBE Birr cash in.
	CbeAccountCbeBirrCashIn string `json:"cbe_account_cbe_birr_cash_in"`
	// Identifier for the CBE account CBE mobile cash in.
	CbeAccountCbeMobileCashIn string `json:"cbe_account_cbe_mobile_cash_in"`
	// awash bank account in
	AwashAccountIn string `json:"awash_account_in"`
	// Identifier for the Mpesa account in.
	MpesaAccountIn string `json:"mpesa_account_in"`
	// Identifier for the Amhara Bank account in.
	AmharaBankAccountIn string `json:"amhara_bank_account_in"`
	// Identifier for the Zemen Bank account in.
	ZemenBankAccountIn string `json:"zemen_bank_account_in"`
	// Identifier for the Etswitch account in.
	EtswitchAccountIn string `json:"etswitch_account_in"`
	// Identifier for the receivable account.
	ReceivableAccount string `json:"receivable_account"`
	// Identifier for the VAT account.
	VatAccount string `json:"vat_account"`
	// Identifier for the retained earnings account.
	RetainedEarningsAccount string `json:"retained_earnings_account"`
	// Identifier for the merchant revenue account.
	MerchantRevenue string `json:"merchant_revenue"`
	// Identifier for the reimbursement account.
	ReimbursementAccount string `json:"reimbursement_account"`
	// Identifier for the gift account.
	GiftAccount string `json:"gift_account"`
	// Identifier for the operational cost account.
	OperationalCostAccount string `json:"operational_cost_account"`
	// Identifier for the PG payable account.
	PgPayable string `json:"pg_payable"`
	// Timestamp when the account was created.
	CreatedAt time.Time `json:"created_at"`
	// Timestamp when the account was last updated.
	UpdatedAt time.Time `json:"updated_at"`
	// Timestamp when the account was deleted, if applicable.
	DeletedAt sql.NullTime `json:"deleted_at"`
}

// CreateAccountsParams represents the parameters required to create accounts for a merchant.
type CreateAccountsParams struct {
	// Unique identifier for the merchant.
	MerchantID uuid.UUID `json:"merchant_id"`
	// Identifier for the asset account.
	AssetAccountID string `json:"asset_account_id"`
	// Identifier for the liability account.
	LiabilityAccountID string `json:"liability_account_id"`
	// Identifier for the equity account.
	EquityAccountID string `json:"equity_account_id"`
	// Identifier for the revenue account.
	RevenueAccountID string `json:"revenue_account_id"`
	// Identifier for the expense account.
	ExpenseAccountID string `json:"expense_account_id"`
	// Bank accounts associated with the merchant.
	BankAccounts string `json:"bank_accounts"`
	// Identifier for the bank in account.
	BankIn string `json:"bank_in"`
	// Identifier for the bank out account.
	BankOut string `json:"bank_out"`
	// Identifier for the receivable account.
	ReceivableAccount string `json:"receivable_account"`
	// Identifier for the VAT account.
	VatAccount string `json:"vat_account"`
	// Identifier for the retained earnings account.
	RetainedEarningsAccount string `json:"retained_earnings_account"`
	// Identifier for the merchant revenue account.
	MerchantRevenue string `json:"merchant_revenue"`
	// Identifier for the reimbursement account.
	ReimbursementAccount string `json:"reimbursement_account"`
	// Identifier for the gift account.
	GiftAccount string `json:"gift_account"`
	// Identifier for the operational cost account.
	OperationalCostAccount string `json:"operational_cost_account"`
	// Identifier for the payable account for payment gateways.
	PgPayable string `json:"pg_payable"`
}

func (v CreateAccountsParams) Validate() error {
	return validation.ValidateStruct(&v,
		validation.Field(&v.MerchantID, validation.Required.Error("merchant ID is required")),
		validation.Field(&v.AssetAccountID, validation.Required.Error("asset account id is required")),
		validation.Field(&v.LiabilityAccountID, validation.Required.Error("liability account id is required")),
		validation.Field(&v.EquityAccountID, validation.Required.Error("equity account id is required")),
		validation.Field(&v.RevenueAccountID, validation.Required.Error("revenue account id is required")),
		validation.Field(&v.ExpenseAccountID, validation.Required.Error("expense account id is required")),
		validation.Field(&v.BankAccounts, validation.Required.Error("bank accounts are required")),
		validation.Field(&v.BankIn, validation.Required.Error("bank in account is required")),
		validation.Field(&v.BankOut, validation.Required.Error("bank out account is required")),
		validation.Field(&v.ReceivableAccount, validation.Required.Error("receivable account is required")),
		validation.Field(&v.VatAccount, validation.Required.Error("vat account is required")),
		validation.Field(&v.RetainedEarningsAccount, validation.Required.Error("retained earnings account is required")),
		validation.Field(&v.MerchantRevenue, validation.Required.Error("merchant revenue account is required")),
		validation.Field(&v.ReimbursementAccount, validation.Required.Error("reimbursement account is required")),
		validation.Field(&v.GiftAccount, validation.Required.Error("gift account is required")),
		validation.Field(&v.OperationalCostAccount, validation.Required.Error("operational cost account is required")),
		validation.Field(&v.PgPayable, validation.Required.Error("pg payable account is required")))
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
	AwashAccountIn            string    `json:"awash_account_in"`
}

// AccountDetail represents the details of an account.
type AccountDetail struct {
	// Unique identifier for the account.
	ID string `db:"id,omitempty"`
	// Identifier of the parent account.
	ParentID string `json:"parent_id,omitempty"`
	// Name of the account.
	Name string `json:"name,omitempty"`
	// Name of the account holder.
	AccountHolder string `json:"account_holder,omitempty"`
	// Normal balance type of the account.
	NormalBalance string `json:"normal_balance,omitempty"`
	// Status of the account.
	Status constant.AccountStatus `json:"status,omitempty"`
	// Type of the account.
	Type constant.AccountType `json:"type,omitempty"`
	// Current balance of the account.
	Balance decimal.Decimal `json:"balance,omitempty"`
	// Opening balance of the account.
	OpeningBalance decimal.Decimal `json:"opening_balance,omitempty"`
	// Indicates if the account can have a negative balance.
	CanGoNegative bool `json:"can_go_negative,omitempty"`
	// Indicates if the account is internal.
	IsInternal bool `json:"is_internal,omitempty"`
	// Timestamp when the account was created.
	CreatedAt time.Time `json:"created_at,omitempty"`
	// Timestamp when the account was last updated.
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}
