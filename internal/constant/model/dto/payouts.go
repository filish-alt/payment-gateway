package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type PayOut struct {
	ID              uuid.UUID       `json:"id,omitempty"`
	TransactionID   uuid.UUID       `json:"transaction_id,omitempty"`
	CallBackURL     string          `json:"call_back_url,omitempty"`
	PaidTo          uuid.UUID       `json:"paid_to,omitempty"`
	Status          string          `json:"status,omitempty"`
	ReasonFailed    string          `json:"reason_failed,omitempty"`
	Remark          string          `json:"remark,omitempty"`
	ProviderTransID string          `json:"provider_trans_id,omitempty"`
	Amount          decimal.Decimal `json:"amount,omitempty"`
	CreatedAt       time.Time       `json:"created_at,omitempty"`
	UpdatedAt       time.Time       `json:"updated_at,omitempty"`
}
