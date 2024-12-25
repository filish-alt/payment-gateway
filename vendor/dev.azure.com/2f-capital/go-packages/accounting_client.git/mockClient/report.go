package mockClient

import (
	"context"
	"time"

	AccountClient "dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"github.com/shopspring/decimal"
)

func (c *MockAccountingClient) InvoiceReport(ctx context.Context, param AccountClient.InvoiceRequest) (
	*AccountClient.InvoiceResponse, error) {
	acc := []AccountClient.Invoice{}
	for _, v := range c.MockAccounts {
		if len(acc) <= 0 {
			acc = append(acc, AccountClient.Invoice{
				AccountID:     v.ID,
				AccountHolder: v.AccountHolder,
				SubTotal:      v.Balance,
				Quantity:      1,
				CreatedAt:     time.Now(),
			})
		}
		var ok = false
		for i, value := range acc {
			if value.AccountHolder == v.AccountHolder {
				ok = true
				acc[i].SubTotal.Add(v.Balance)
				acc[i].Quantity = acc[i].Quantity + 1
			}
		}
		if !ok {
			acc = append(acc, AccountClient.Invoice{
				AccountID:     v.ID,
				AccountHolder: v.AccountHolder,
				SubTotal:      v.Balance,
				Quantity:      1,
				CreatedAt:     time.Now(),
			})
		}
	}
	return &AccountClient.InvoiceResponse{Data: acc}, nil
}
func (c *MockAccountingClient) InvoiceReportOnDemand(ctx context.Context, param AccountClient.OnDemandInvoiceRequest) (
	*AccountClient.OnDemandInvoiceResponse, error) {

	acc := AccountClient.Invoice{}
	for _, v := range c.MockAccounts {
		if v.AccountHolder == param.CompanyID {
			acc.AccountHolder = v.AccountHolder
			acc.AccountID = v.ID
			acc.SubTotal.Add(v.Balance)
			acc.Quantity = acc.Quantity + 1
		}

	}
	return &AccountClient.OnDemandInvoiceResponse{Data: acc}, nil
}
func (c *MockAccountingClient) BalanceSheetReport(ctx context.Context) (*AccountClient.BalanceSheet, error) {
	var err error
	var totalAssets, totalLiabilities, totalEquity decimal.Decimal
	for _, v := range c.MockAccounts {
		if v.ID == "1000" {
			totalAssets = v.Balance
		}
		if v.ID == "2000" {
			totalLiabilities = v.Balance
		}
		if v.ID == "3000" {
			totalLiabilities = v.Balance
		}
	}
	statement := AccountClient.BalanceSheet{
		TotalAsset:     totalAssets,
		TotalLiability: totalLiabilities,
		TotalEquity:    totalEquity,
	}
	if totalAssets.Equal(totalLiabilities.Add(totalEquity)) {
		statement.Statement = "the statement is balanced, the sum of assets are equal with liabilities plus equities"
	} else {
		statement.Statement = "the statement is not balanced, the sum of assets are not equal with liabilities plus equities"
	}

	return &statement, err
}
func (c *MockAccountingClient) IncomeStatementReport(ctx context.Context) (*AccountClient.IncomeStatement, error) {
	var err error
	var totalRevenue, totalExpense decimal.Decimal
	for _, v := range c.MockAccounts {
		if v.ID == "5000" {
			totalExpense = v.Balance
		}
		if v.ID == "4000" {
			totalRevenue = v.Balance
		}
	}

	return &AccountClient.IncomeStatement{
		TotalRevenue: totalRevenue,
		TotalExpense: totalExpense,
		NetIncome:    totalRevenue.Sub(totalExpense),
	}, err
}
func (c *MockAccountingClient) TrialBalanceReport(ctx context.Context) (interface{}, error) {
	var err error
	var debit, credit decimal.Decimal
	var trialBalance []AccountClient.TrialBalance

	for _, v := range c.MockTransaction {
		for _, l := range v.Ledgers {
			if l.CreditDebitIndicator == AccountClient.BalanceTypeCredit {
				credit.Add(l.Amount)
			}
			if l.CreditDebitIndicator == AccountClient.BalanceTypeDebit {
				debit.Add(l.Amount)
			}
		}
		if !debit.Equal(credit) {
			trialBalance = append(trialBalance, AccountClient.TrialBalance{
				DebitAmount:  debit,
				CreditAmount: credit,
				Transaction:  v.Transaction,
				Ledgers:      v.Ledgers,
			})
		}

	}

	return trialBalance, err
}
