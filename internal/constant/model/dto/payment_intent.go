package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/shopspring/decimal"
)

type PaymentStatus string

const (
	PaymentStatusPENDING    PaymentStatus = "PENDING"
	PaymentStatusPROCESSING PaymentStatus = "PROCESSING"
	PaymentStatusSUCCEEDED  PaymentStatus = "SUCCEEDED"
	PaymentStatusFAILED     PaymentStatus = "FAILED"
	PaymentStatusEXPIRED    PaymentStatus = "EXPIRED"
)

type PaymentType string

const (
	PaymentTypeRecurring PaymentType = "RECURRING"
	PaymentTypeOneTime   PaymentType = "ONETIME"
)

type PaymentIntent struct {
	ID                       uuid.UUID              `json:"id,omitempty"`
	ThirdPartyPaymentID      string                 `json:"third_party_payment_id,omitempty"`
	UserSubscriptionMethodID uuid.UUID              `json:"user_subscription_method_id,omitempty"`
	PaymentType              string                 `json:"payment_type,omitempty"`
	Amount                   decimal.Decimal        `json:"amount,omitempty"`
	StatusCode               string                 `json:"status_code,omitempty"`
	ReasonFailed             string                 `json:"reason_failed,omitempty"`
	CurrencyID               uuid.UUID              `json:"currency_id,omitempty"`
	CallBackURL              string                 `json:"call_back_url,omitempty"`
	ReturnURL                string                 `json:"return_url,omitempty"`
	RecurringCycle           int                    `json:"recurring_cycle,omitempty"`
	BranchID                 uuid.UUID              `json:"branch_id,omitempty"`
	Description              string                 `json:"description,omitempty"`
	Extra                    map[string]interface{} `json:"extra,omitempty"`
	Customer                 *Customer              `json:"customer,omitempty"`
	BillRefNO                string                 `json:"bill_ref_no,omitempty"`
	SplitBill                StatusBool             `json:"split_bill,omitempty"`
	CreatedAt                time.Time              `json:"created_at,omitempty"`
	UpdatedAt                time.Time              `json:"updated_at,omitempty"`
}

type CreatePaymentIntent struct {
	ID                       uuid.UUID              `json:"id,omitempty"`
	ThirdPartyPaymentID      string                 `json:"third_party_payment_id,omitempty"`
	UserSubscriptionMethodID uuid.UUID              `json:"user_subscription_method_id,omitempty"`
	PaymentType              string                 `json:"payment_type,omitempty"`
	Amount                   decimal.Decimal        `json:"amount,omitempty"`
	StatusCode               string                 `json:"status_code,omitempty"`
	ReasonFailed             string                 `json:"reason_failed,omitempty"`
	CurrencyID               uuid.UUID              `json:"currency_id,omitempty"`
	CallBackURL              string                 `json:"call_back_url,omitempty"`
	ReturnURL                string                 `json:"return_url,omitempty"`
	RecurringCycle           int                    `json:"recurring_cycle,omitempty"`
	BranchID                 uuid.UUID              `json:"branch_id,omitempty"`
	Description              string                 `json:"description,omitempty"`
	Extra                    map[string]interface{} `json:"extra,omitempty"`
	CustomerID               uuid.UUID              `json:"customer_id,omitempty"`
	BillRefNO                string                 `json:"bill_ref_no,omitempty"`
	SplitBill                StatusBool             `json:"split_bill,omitempty"`
}
