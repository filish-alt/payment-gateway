package dto

import (
	"time"

	"github.com/google/uuid"
)

type CustomerPayment struct {
	ID                      uuid.UUID              `json:"id"`
	PaymentIntentID         uuid.UUID              `json:"payment_intent_id"`
	CustomerPaymentMethodID uuid.UUID              `json:"customer_payment_method_id"`
	CustomerPaymentMethod   *CustomerPaymentMethod `json:"-"`
	OrderID                 string                 `json:"order_id"`
	CreatedAt               time.Time              `json:"created_at"`
	UpdatedAt               time.Time              `json:"updated_at"`
}
