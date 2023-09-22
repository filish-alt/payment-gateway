package zemenbank

import "github.com/shopspring/decimal"

type PaymentConfirmation struct {
	ID            string `json:"id"`
	Amount        int    `json:"amount"`
	TransactionID string `json:"transaction_id"`
	Timestamp     int64  `json:"timestamp"`
	Signature     string `json:"signature"`
}

type Payment struct {
	Amount      decimal.Decimal `json:"amount"`
	Description string          `json:"description"`
	Merchant    string          `json:"merchant"`
	Timestamp   int64           `json:"timestamp"`
	Status      string          `json:"status"`
	BillRefNo   string          `json:"bill_ref_no"`
}
