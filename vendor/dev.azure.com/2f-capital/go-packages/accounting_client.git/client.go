package accounting_client

import (
	"context"
	"net/http"

	db_pgnflt "dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/avast/retry-go"
	"github.com/google/uuid"
)

type AccountClient struct {
	URL          string         // accounting server url
	Secret       string         // product secret
	ProductID    string         // product id
	RetryOptions []retry.Option // Retry all errors, not just the last error
	HttpClient   *http.Client   //http client package

}
type AccountingClient interface {
	// Account management operations
	CreateAccount(ctx context.Context, accParam CreateAccountRequest) (*AccountResponse, error)
	GetAccounts(ctx context.Context, param db_pgnflt.PgnFltQueryParams) (*GetAccounts, error)
	GetAccount(ctx context.Context, id string) (*AccountResponse, error)
	GetAccountByHolder(ctx context.Context, accountHolder string) (*GetAccountsResponse, error)
	ChangeStatus(ctx context.Context, id string, status AccountStatus) (*AccountResponse, error)

	// Transaction management operations
	MakeTransaction(ctx context.Context, tX MakeTransactionRequest) (*MakeTransactionResponse, error)
	GetTransaction(ctx context.Context, id uuid.UUID) (*MakeTransactionResponse, error)
	GetTransactions(ctx context.Context, param db_pgnflt.PgnFltQueryParams) (*GetTransactionsResponse, error)
	GetPlusCommissionTransactions(ctx context.Context, param db_pgnflt.PgnFltQueryParams) (*GetTransactionsResponse, error)
	GetRideCommissionTransactions(ctx context.Context, param db_pgnflt.PgnFltQueryParams) (*GetTransactionsResponse, error)
	Reverse(ctx context.Context, id uuid.UUID) (*MakeTransactionResponse, error)
	ReverseCustomAmountFromTransaction(ctx context.Context, param ReverseCustomAmountFromTransaction) (*MakeTransactionResponse, error)

	//Report management operations
	InvoiceReport(ctx context.Context, param InvoiceRequest) (*InvoiceResponse, error)
	InvoiceReportOnDemand(ctx context.Context, param OnDemandInvoiceRequest) (
		*OnDemandInvoiceResponse, error)
	BalanceSheetReport(ctx context.Context) (*BalanceSheet, error)
	IncomeStatementReport(ctx context.Context) (*IncomeStatement, error)
	TrialBalanceReport(ctx context.Context) (interface{}, error)
}

func NewAccountClient(url string, secret string, productID string, retryOptions []retry.Option) AccountingClient {
	transport := &http.Transport{
		MaxIdleConns:        1000000,
		MaxIdleConnsPerHost: 1000000,
	}
	httpClient := &http.Client{
		Transport: transport,
	}
	return &AccountClient{
		URL:          url,
		Secret:       secret,
		ProductID:    productID,
		RetryOptions: retryOptions,
		HttpClient:   httpClient,
	}
}
