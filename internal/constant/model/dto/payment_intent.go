package dto

import (
	"paymentgateway/internal/constant"
	"time"

	"github.com/google/uuid"

	"github.com/shopspring/decimal"
)

//type PaymentType string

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
	SplitBill                constant.StatusBool    `json:"split_bill,omitempty"`
	AccountingTransactionID  uuid.UUID              `json:"accounting_transaction_id"`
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
	BranchID                 uuid.UUID              `json:"branch_id,omitempty"`
	Description              string                 `json:"description,omitempty"`
	Extra                    map[string]interface{} `json:"extra,omitempty"`
	CustomerID               uuid.UUID              `json:"customer_id,omitempty"`
	BillRefNO                string                 `json:"bill_ref_no,omitempty"`
	SplitBill                constant.StatusBool    `json:"split_bill,omitempty"`
	AccountingTransactionID  uuid.UUID              `json:"accounting_transaction_id"`
}

type PaymentIntentDetail struct {
	PaymentIntent
	TransactionIDS []string  `json:"transaction_ids"`
	MerchantID     uuid.UUID `json:"merchant_id"`
}
