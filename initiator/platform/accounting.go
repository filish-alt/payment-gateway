package platform

import (
	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/accounting_client.git/mockClient"
	"github.com/avast/retry-go"
	"github.com/spf13/viper"
)

func InitAccounting() accounting_client.AccountingClient {
	return accounting_client.NewAccountClient(
		viper.GetString("service.accounting.url"),
		viper.GetString("service.accounting.secret"),
		viper.GetString("service.accounting.product_id"),
		[]retry.Option{
			retry.Attempts(viper.GetUint("service.accounting.client.retry")),
			retry.DelayType(retry.RandomDelay),
		},
	)
}
func InitMockAccounting() accounting_client.AccountingClient {
	return mockClient.NewMockAccountingClient(
		viper.GetString("service.accounting.ProductID"),
		viper.GetString("service.accounting.secret"),
		viper.GetString("service.accounting.URL"),
		[]retry.Option{
			retry.Attempts(1),
			retry.DelayType(retry.RandomDelay),
		},
		[]accounting_client.Account{},
		[]accounting_client.MakeTransactionRequest{},
	)
}
