package dto

import (
	"paymentgateway/internal/constant"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Transaction struct {
	ID              uuid.UUID       `json:"id"`
	ProviderTransID string          `json:"provider_trans_id"`
	Amount          decimal.Decimal `json:"amount"`
	Payment         PaymentIntent   `json:"-"`
	Customer        Customer        `json:"-"`
	PaymentMethod   PaymentMethod   `json:"-"`
	TransTime       string          `json:"trans_time"`
	Status          constant.Status `json:"status"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}
type CreateTransaction struct {
	ID                      uuid.UUID       `json:"id"`
	ProviderTransID         string          `json:"provider_trans_id"`
	Amount                  decimal.Decimal `json:"amount"`
	PaymentID               uuid.UUID       `json:"payment_id"`
	CustomerID              uuid.UUID       `json:"customer_id"`
	PaymentMethod           uuid.UUID       `json:"payment_method"`
	TransTime               string          `json:"trans_time"`
	Status                  constant.Status `json:"status"`
	CreatedAt               time.Time       `json:"created_at"`
	UpdatedAt               time.Time       `json:"updated_at"`
	AccountingTransactionID uuid.UUID       `json:"accounting_transaction_id"`
}
