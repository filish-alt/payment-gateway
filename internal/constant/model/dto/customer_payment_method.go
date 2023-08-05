package dto

import (
	"time"

	"github.com/google/uuid"
)

type CustomerPaymentMethod struct {
	ID              uuid.UUID      `json:"id"`
	CustomerID      uuid.UUID      `json:"customer_id"`
	Customer        *Customer      `json:"customer"`
	PaymentMethodID uuid.UUID      `json:"payment_method_id"`
	PaymentMethod   *PaymentMethod `json:"payment_method"`
	AccountNumber   string         `json:"account_number"`
	Status          string         `json:"status"`
	CreatedAt       time.Time      `json:"created_at,omitempty"`
	UpdatedAt       time.Time      `json:"updated_at,omitempty"`
}
