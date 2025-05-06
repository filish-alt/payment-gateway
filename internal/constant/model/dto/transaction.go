package dto

import (
	"paymentgateway/internal/constant"
	"time"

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
	// Payment intent associated with the transaction.
	Payment PaymentIntent `json:"-"`
	// Customer involved in the transaction.
	Customer Customer `json:"-"`
	// Payment method used for the transaction.
	PaymentMethod PaymentMethod `json:"-"`
	// Timestamp when the transaction occurred.
	TransTime string `json:"trans_time"`
	// Status of the transaction.
	Status constant.Status `json:"status"`
	// Timestamp when the transaction was created.
	CreatedAt time.Time `json:"created_at"`
	// Timestamp when the transaction was last updated.
	UpdatedAt time.Time `json:"updated_at"`
	// Unique identifier for the associated accounting transaction.
	AccTransactionID uuid.UUID `json:"acc_transaction_id"`
}

// CreateTransaction represents the details required to create a new transaction.
type CreateTransaction struct {
	// Unique identifier for the transaction.
	ID uuid.UUID `json:"id"`

	// Identifier for the transaction provided by the payment provider.
	ProviderTransID string `json:"provider_trans_id"`

	// Amount involved in the transaction.
	Amount decimal.Decimal `json:"amount"`

	// Identifier for the associated payment.
	PaymentID uuid.UUID `json:"payment_id"`

	// Identifier for the customer involved in the transaction.
	CustomerID uuid.UUID `json:"customer_id"`

	// Identifier for the payment method used in the transaction.
	PaymentMethodID uuid.UUID `json:"payment_method_id"`

	// Timestamp when the transaction occurred.
	TransTime string `json:"trans_time"`

	// Status of the transaction.
	Status constant.Status `json:"status"`

	// Timestamp when the transaction was created.
	CreatedAt time.Time `json:"created_at"`

	// Timestamp when the transaction was last updated.
	UpdatedAt time.Time `json:"updated_at"`

	// Identifier for the accounting transaction associated with this transaction.
	AccTransactionID uuid.UUID `json:"acc_transaction_id"`
}
