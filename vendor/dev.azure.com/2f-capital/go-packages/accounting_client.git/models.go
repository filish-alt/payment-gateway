package accounting_client

import (
	"time"

	db_pgnflt "dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type AccountResponse struct {
	Data Account `json:"data,omitempty"`
}
type GetAccountsResponse struct {
	Data []Account `json:"data,omitempty"`
}
type Account struct {
	ID             string          `db:"id,omitempty"`
	ParentID       string          `json:"parent_id,omitempty"`
	Name           string          `json:"name,omitempty"`
	AccountHolder  string          `json:"account_holder,omitempty"`
	NormalBalance  string          `json:"normal_balance,omitempty"`
	Status         AccountStatus   `json:"status,omitempty"`
	Type           AccountType     `json:"type,omitempty"`
	Balance        decimal.Decimal `json:"balance,omitempty"`
	OpeningBalance decimal.Decimal `json:"opening_balance,omitempty"`
	CanGoNegative  bool            `json:"can_go_negative,omitempty"`
	IsInternal     bool            `json:"is_internal,omitempty"`

	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}
type CreateAccountRequest struct {
	ParentID      string          `json:"parent_id,omitempty"`
	AccountHolder string          `json:"account_holder,omitempty"`
	Name          string          `json:"name,omitempty"`
	Balance       decimal.Decimal `json:"balance,omitempty"`
	IsInternal    bool            `json:"is_internal,omitempty"`
}
type ErrorResponse struct {
	Error struct {
		ErrorCode        int    `json:"errorCode"`
		ErrorDescription string `json:"errorDescription"`
		ErrorMessage     string `json:"errorMessage"`
	} `json:"error"`
}

// ledger entries of transaction
type Ledgers struct {
	ID                   uuid.UUID       `json:"id,omitempty"`
	TransactionID        uuid.UUID       `json:"transaction_id,omitempty"`
	AccountID            string          `json:"account_id" validate:"required"`
	Amount               decimal.Decimal `json:"amount" validate:"required"`
	CreditDebitIndicator BalanceType     `json:"credit_debit_indicator"`
	CreatedAt            time.Time       `json:"created_at,omitempty"`
}

// make transaction request model for create new transaction
type MakeTransactionRequest struct {
	Ledgers     []Ledgers   `json:"ledger_entries"`
	Transaction Transaction `json:"transaction"`
}
type MetaData struct {
	db_pgnflt.FilterParams
	// Total is the total number of data without pagination
	Total int `json:"total"`
	// Extra contains other response specific data
	Extra interface{} `json:"extra"`
}
type GetTransactionsResponse struct {
	MetaData *MetaData        `json:"meta_data"`
	Data     []GetTransaction `json:"data"`
}

type GetTransaction struct {
	Ledger      []Ledgers     `json:"ledger_entries"`
	Transaction *Transactions `json:"transaction"`
}
type MakeTransactionResponse struct {
	Data MakeTransactionRequest `json:"data"`
}
type ReverseCustomAmountFromTransaction struct {
	TransactionID uuid.UUID       `json:"transaction_id"`
	Amount        decimal.Decimal `json:"amount"`
}
type GetTransactionsByAccountResponse struct {
	Data []Ledgers `json:"data"`
}
type Transactions struct {
	ID                     uuid.UUID              `json:"id"`
	Type                   TransactionType        `json:"type"`
	Status                 TransactionStatus      `json:"status"`
	Note                   string                 `json:"note"`
	PaymentReferenceNumber string                 `json:"payment_reference_number"`
	ProductPaymentID       string                 `json:"product_payment_id"`
	Detail                 map[string]interface{} `json:"detail"`
	CreatedAt              time.Time              `json:"created_at"`
}
type Transaction struct {
	ID                     uuid.UUID              `json:"id,omitempty"`
	Type                   TransactionType        `json:"type,omitempty"`
	Status                 TransactionStatus      `json:"status,omitempty"`
	Note                   string                 `json:"note,omitempty"`
	PaymentReferenceNumber string                 `json:"payment_reference_number"`
	ProductPaymentID       string                 `json:"product_payment_id"`
	Detail                 map[string]interface{} `json:"detail,omitempty"`
	CreatedAt              time.Time              `json:"created_at,omitempty"`
}

// Get list of accounts response model
type GetAccounts struct {
	MetaData struct {
		db_pgnflt.FilterParams
		// Total is the total number of data without pagination
		Total int `json:"total"`
		// Extra contains other response specific data
		Extra interface{} `json:"extra"`
	} `json:"meta_data"`
	Data []Account `json:"data"`
}

type IncomeStatement struct {
	TotalRevenue decimal.Decimal `json:"total_revenue"`
	TotalExpense decimal.Decimal `json:"total_expense"`
	NetIncome    decimal.Decimal `json:"net_income"`
}
type TrialBalance struct {
	DebitAmount  decimal.Decimal `json:"debit_amount"`
	CreditAmount decimal.Decimal `json:"credit_amount"`
	Transaction  Transaction     `json:"transaction"`
	Ledgers      []Ledgers       `json:"ledgers"`
}

type BalanceSheet struct {
	Statement      string          `json:"statement"`
	TotalAsset     decimal.Decimal `json:"total_assets"`
	TotalLiability decimal.Decimal `json:"total_liabilities"`
	TotalEquity    decimal.Decimal `json:"total_equities"`
	Deference      decimal.Decimal `json:"deference"`
}
type InvoiceRequest struct {
	From string `json:"from"`
	To   string `json:"to"`
}
type OnDemandInvoiceRequest struct {
	From      string `json:"from"`
	To        string `json:"to"`
	CompanyID string `json:"company_id"`
}
type ReportResponse struct {
	Data interface{} `json:"data"`
}
type Invoice struct {
	AccountID     string          `json:"account_id"`
	AccountHolder string          `json:"account_holder"`
	Quantity      int32           `json:"quantity"`
	SubTotal      decimal.Decimal `json:"subtotal"`
	CreatedAt     time.Time       `json:"created_at"`
}
type InvoiceResponse struct {
	Data []Invoice `json:"data"`
}
type OnDemandInvoiceResponse struct {
	Data Invoice `json:"data"`
}
