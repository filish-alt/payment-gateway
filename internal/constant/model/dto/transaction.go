package dto

import (
	"paymentgateway/internal/constant"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Transaction represents the details of a financial transaction.
type Transaction struct {
	// Unique identifier for the transaction.
	ID uuid.UUID `json:"id"`
	// Identifier for the transaction with the provider.
	ProviderTransID string `json:"provider_trans_id"`
	// Amount involved in the transaction.
	Amount decimal.Decimal `json:"amount"`
	// Timestamp when the transaction occurred.
	TransTime string `json:"trans_time"`
	// Status of the transaction.
	Status constant.Status `json:"status"`
}
