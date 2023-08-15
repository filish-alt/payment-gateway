package dto

import (
	"time"

	"github.com/google/uuid"
)

type PaymentMethod struct {
	ID               uuid.UUID  `json:"id"`
	Label            string     `json:"label"`
	Name             string     `json:"name"`
	Logo             string     `json:"logo"`
	Status           Status     `json:"status"`
	WebSupport       StatusBool `json:"web_support"`
	BillSupport      StatusBool `json:"bill_support"`
	RecurringSupport StatusBool `json:"recurring_support"`
	PayoutSupport    StatusBool `json:"payout_support"`
	UpdatedAt        time.Time  `json:"updated_at"`
	CreatedAt        time.Time  `json:"created_at"`
}
