package mockClient

import (
	"context"
	"fmt"
	"time"

	AccountClient "dev.azure.com/2f-capital/go-packages/accounting_client.git"
	db_pgnflt "dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

func (c *MockAccountingClient) MakeTransaction(ctx context.Context, tX AccountClient.MakeTransactionRequest) (*AccountClient.MakeTransactionResponse, error) {
	var debit, credit decimal.Decimal

	for _, v := range tX.Ledgers {
		var exist = false
		for k, ac := range c.MockAccounts {
			if v.AccountID == ac.ID && ac.Status != AccountClient.AccountStatusActive {
				return nil, fmt.Errorf("account is deactivated")
			}

			if v.AccountID == ac.ID && ac.NormalBalance == string(AccountClient.BalanceTypeCredit) {
				exist = true
				if v.CreditDebitIndicator == AccountClient.BalanceTypeCredit {
					c.MockAccounts[k].Balance = ac.Balance.Add(v.Amount)
				}

				if v.CreditDebitIndicator == AccountClient.BalanceTypeDebit {
					if v.Amount.GreaterThan(ac.Balance) {
						return nil, fmt.Errorf("insufficient account balance")
					}

					c.MockAccounts[k].Balance = ac.Balance.Sub(v.Amount)
				}
			}

			if v.AccountID == ac.ID && ac.NormalBalance == string(AccountClient.BalanceTypeDebit) {
				exist = true
				if v.CreditDebitIndicator == AccountClient.BalanceTypeDebit {
					c.MockAccounts[k].Balance = ac.Balance.Add(v.Amount)
				} else if v.CreditDebitIndicator == AccountClient.BalanceTypeCredit {
					if v.Amount.GreaterThan(ac.Balance) {
						return nil, fmt.Errorf("insufficient account balance")
					}

					c.MockAccounts[k].Balance = ac.Balance.Sub(v.Amount)
				}
			}
		}

		if !exist {
			return nil, fmt.Errorf("account not exist")
		}

		if v.CreditDebitIndicator == AccountClient.BalanceTypeCredit {
			credit.Add(v.Amount)
		}

		if v.CreditDebitIndicator == AccountClient.BalanceTypeDebit {
			debit.Add(v.Amount)
		}
	}

	if !debit.Equal(credit) {
		return nil, fmt.Errorf(
			fmt.Sprintf("debit and credits are not equal Debits: %s Credits:%s", debit, credit))
	}
	var transaction = AccountClient.MakeTransactionRequest{
		Ledgers: tX.Ledgers,
		Transaction: AccountClient.Transaction{
			ID:                     uuid.New(),
			Type:                   tX.Transaction.Type,
			Status:                 AccountClient.TransactionStatusApproved,
			Note:                   tX.Transaction.Note,
			ProductPaymentID:       tX.Transaction.ProductPaymentID,
			PaymentReferenceNumber: tX.Transaction.PaymentReferenceNumber,
			CreatedAt:              time.Now(),
		},
	}
	c.MockTransaction = append(c.MockTransaction, transaction)
	return &AccountClient.MakeTransactionResponse{
		Data: transaction,
	}, nil
}

func (c *MockAccountingClient) GetTransaction(ctx context.Context, id uuid.UUID) (
	*AccountClient.MakeTransactionResponse, error) {
	if id == uuid.Nil {
		return nil, fmt.Errorf("invalid transaction id provided")
	}
	for _, v := range c.MockTransaction {
		if id == v.Transaction.ID {
			return &AccountClient.MakeTransactionResponse{Data: v}, nil
		}
	}
	return nil, fmt.Errorf("transaction not found")
}

func (c *MockAccountingClient) Reverse(ctx context.Context, id uuid.UUID) (*AccountClient.MakeTransactionResponse, error) {
	if id == uuid.Nil {
		return nil, fmt.Errorf("invalid transaction id provided")
	}
	var tX AccountClient.MakeTransactionRequest
	for _, v := range c.MockTransaction {
		if id == v.Transaction.ID {
			for _, l := range v.Ledgers {
				if l.CreditDebitIndicator == AccountClient.BalanceTypeCredit {

					tX.Ledgers = append(tX.Ledgers, AccountClient.Ledgers{
						AccountID:            l.AccountID,
						Amount:               l.Amount,
						TransactionID:        l.TransactionID,
						CreditDebitIndicator: AccountClient.BalanceTypeDebit})
				} else if l.CreditDebitIndicator == AccountClient.BalanceTypeDebit {
					tX.Ledgers = append(tX.Ledgers, AccountClient.Ledgers{
						AccountID:            l.AccountID,
						Amount:               l.Amount,
						TransactionID:        l.TransactionID,
						CreditDebitIndicator: AccountClient.BalanceTypeCredit})
				}
			}
		}
		tX.Transaction = v.Transaction
		tX.Transaction.ProductPaymentID = uuid.NewString()
		tX.Transaction.PaymentReferenceNumber = uuid.NewString()
	}
	return &AccountClient.MakeTransactionResponse{
		Data: tX,
	}, nil
}
func (acc *MockAccountingClient) GetTransactions(ctx context.Context,
	param db_pgnflt.PgnFltQueryParams) (*AccountClient.GetTransactionsResponse, error) {

	trResp := []AccountClient.GetTransaction{}
	for _, v := range acc.MockTransaction {
		var tr AccountClient.GetTransaction

		for _, l := range v.Ledgers {
			tr.Ledger = append(tr.Ledger, AccountClient.Ledgers{
				ID:                   l.ID,
				TransactionID:        l.TransactionID,
				Amount:               l.Amount,
				CreditDebitIndicator: l.CreditDebitIndicator,
				CreatedAt:            l.CreatedAt,
				AccountID:            l.AccountID,
			})
		}

		tr.Transaction = &AccountClient.Transactions{
			ID:                     v.Transaction.ID,
			Type:                   v.Transaction.Type,
			Status:                 v.Transaction.Status,
			Note:                   v.Transaction.Note,
			Detail:                 v.Transaction.Detail,
			ProductPaymentID:       v.Transaction.ProductPaymentID,
			PaymentReferenceNumber: v.Transaction.PaymentReferenceNumber,
		}
		trResp = append(trResp, tr)

	}

	return &AccountClient.GetTransactionsResponse{
		Data:     trResp,
		MetaData: &AccountClient.MetaData{},
	}, nil
}

func (c *MockAccountingClient) ReverseCustomAmountFromTransaction(ctx context.Context,
	param AccountClient.ReverseCustomAmountFromTransaction) (*AccountClient.MakeTransactionResponse, error) {
	if param.TransactionID == uuid.Nil {
		return nil, fmt.Errorf("invalid transaction id provided")
	} else if param.Amount.Equal(decimal.Zero) || param.Amount.LessThan(decimal.Zero) {
		return nil, fmt.Errorf("transaction reversal amount should be grater than zero")
	}
	var tX AccountClient.MakeTransactionRequest
	for _, v := range c.MockTransaction {
		if param.TransactionID == v.Transaction.ID {
			for _, l := range v.Ledgers {
				if l.Amount.LessThan(param.Amount) {
					return nil, fmt.Errorf("unable to reverse amount more than the transaction amount")
				}

				if l.CreditDebitIndicator == AccountClient.BalanceTypeCredit {
					if l.Amount.LessThan(param.Amount) {
						return nil, fmt.Errorf("unable to reverse amount more than the transaction amount")
					}
					tX.Ledgers = append(tX.Ledgers, AccountClient.Ledgers{
						AccountID:            l.AccountID,
						Amount:               param.Amount,
						TransactionID:        l.TransactionID,
						CreditDebitIndicator: AccountClient.BalanceTypeDebit})
				} else if l.CreditDebitIndicator == AccountClient.BalanceTypeDebit {

					tX.Ledgers = append(tX.Ledgers, AccountClient.Ledgers{

						AccountID:            l.AccountID,
						Amount:               l.Amount,
						TransactionID:        l.TransactionID,
						CreditDebitIndicator: AccountClient.BalanceTypeCredit})
				}
			}
		}
		tX.Transaction = v.Transaction
		tX.Transaction.ProductPaymentID = uuid.NewString()
		tX.Transaction.PaymentReferenceNumber = uuid.NewString()
	}
	return &AccountClient.MakeTransactionResponse{
		Data: tX,
	}, nil
}

func (acc *MockAccountingClient) GetRideCommissionTransactions(ctx context.Context,
	param db_pgnflt.PgnFltQueryParams) (*AccountClient.GetTransactionsResponse, error) {

	trResp := []AccountClient.GetTransaction{}
	for _, v := range acc.MockTransaction {
		var tr AccountClient.GetTransaction
		var trType string
		if v.Transaction.Detail["type"] != nil {
			trType = v.Transaction.Detail["type"].(string)

		}

		if trType == "Buy Ride Credit" || trType == "Change Ride Credit" {
			for _, l := range v.Ledgers {
				tr.Ledger = append(tr.Ledger, AccountClient.Ledgers{
					ID:                   l.ID,
					TransactionID:        l.TransactionID,
					Amount:               l.Amount,
					CreditDebitIndicator: l.CreditDebitIndicator,
					CreatedAt:            l.CreatedAt,
					AccountID:            l.AccountID,
				})
			}

			tr.Transaction = &AccountClient.Transactions{
				ID:                     v.Transaction.ID,
				Type:                   v.Transaction.Type,
				Status:                 v.Transaction.Status,
				Note:                   v.Transaction.Note,
				Detail:                 v.Transaction.Detail,
				ProductPaymentID:       v.Transaction.ProductPaymentID,
				PaymentReferenceNumber: v.Transaction.PaymentReferenceNumber,
			}
			trResp = append(trResp, tr)
		}
	}

	return &AccountClient.GetTransactionsResponse{
		Data:     trResp,
		MetaData: &AccountClient.MetaData{},
	}, nil
}

func (acc *MockAccountingClient) GetPlusCommissionTransactions(ctx context.Context,
	param db_pgnflt.PgnFltQueryParams) (*AccountClient.GetTransactionsResponse, error) {

	trResp := []AccountClient.GetTransaction{}
	for _, v := range acc.MockTransaction {
		var tr AccountClient.GetTransaction
		var trType string

		if v.Transaction.Detail["type"] != nil {
			trType = v.Transaction.Detail["type"].(string)

		}
		if trType == "Buy Street Pickup Credit" || trType == "Change Street Pickup Credit" {

			for _, l := range v.Ledgers {
				tr.Ledger = append(tr.Ledger, AccountClient.Ledgers{
					ID:                   l.ID,
					TransactionID:        l.TransactionID,
					Amount:               l.Amount,
					CreditDebitIndicator: l.CreditDebitIndicator,
					CreatedAt:            l.CreatedAt,
					AccountID:            l.AccountID,
				})
			}

			tr.Transaction = &AccountClient.Transactions{
				ID:                     v.Transaction.ID,
				Type:                   v.Transaction.Type,
				Status:                 v.Transaction.Status,
				Note:                   v.Transaction.Note,
				Detail:                 v.Transaction.Detail,
				ProductPaymentID:       v.Transaction.ProductPaymentID,
				PaymentReferenceNumber: v.Transaction.PaymentReferenceNumber,
			}
			trResp = append(trResp, tr)
		}

	}

	return &AccountClient.GetTransactionsResponse{
		Data:     trResp,
		MetaData: &AccountClient.MetaData{},
	}, nil
}
