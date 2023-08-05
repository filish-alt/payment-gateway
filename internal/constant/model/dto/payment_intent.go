package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/shopspring/decimal"
)

type PaymentIntent struct {
	ID                  uuid.UUID       `json:"id"`
	ThirdPartyPaymentID string          `json:"third_party_payment_id"`
	UserSubscriptionID  uuid.UUID       `json:"user_subscription_id"`
	PaymentType         string          `json:"payment_type"`
	Amount              decimal.Decimal `json:"amount"`
	StatusCode          string          `json:"status_code"`
	ReasonFailed        string          `json:"reason_failed"`
	CurrencyID          uuid.UUID       `json:"currency_id"`
	CallBackUrl         string          `json:"call_back_url"`
	RecurringCycle      int             `json:"recurring_cycle"`
	BranchID            uuid.UUID       `json:"branch_id"`
	Description         string          `json:"description"`
	Extra               string          `json:"extra"`
	Method              string          `json:"method"`
	TransactionName     string          `json:"transaction_name"`
	TransactionID       uuid.UUID       `json:"transaction_id"`
	CustomerID          uuid.UUID       `json:"customer_id"`
	Customer            *Customer       `json:"customer"`
	BillRefNO           string          `json:"bill_reference_no"`
	CreatedAt           time.Time       `json:"created_at,omitempty"`
	UpdatedAt           time.Time       `json:"updated_at,omitempty"`
}
