package mockClient

import (
	accountingClient "dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"github.com/avast/retry-go"
)

type MockAccountingClient struct {
	URL             string         // accounting server url
	Secret          string         // product secret
	ProductID       string         // product id
	RetryOptions    []retry.Option // Retry all errors, not just the last error
	MockAccounts    []accountingClient.Account
	MockTransaction []accountingClient.MakeTransactionRequest
}

func NewMockAccountingClient(
	url, secret, productID string,
	retryOptions []retry.Option,
	mockAccounts []accountingClient.Account,
	mockTransaction []accountingClient.MakeTransactionRequest) accountingClient.AccountingClient {
	return &MockAccountingClient{
		URL:             url,
		Secret:          secret,
		ProductID:       productID,
		RetryOptions:    retryOptions,
		MockAccounts:    mockAccounts,
		MockTransaction: mockTransaction,
	}
}
