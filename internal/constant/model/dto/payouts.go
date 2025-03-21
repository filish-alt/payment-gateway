package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// PayOut represents the details of a payout transaction.
type PayOut struct {
	// Unique identifier for the payout.
	ID uuid.UUID `json:"id,omitempty"`
	// Identifier of the associated transaction.
	TransactionID uuid.UUID `json:"transaction_id,omitempty"`
	// URL for the callback after the payout is processed.
	CallBackURL string `json:"call_back_url,omitempty"`
	// Identifier of the recipient of the payout.
	PaidTo uuid.UUID `json:"paid_to,omitempty"`
	// Status of the payout.
	Status string `json:"status,omitempty"`
	// Reason for payout failure, if any.
	ReasonFailed string `json:"reason_failed,omitempty"`
	// Additional remarks about the payout.
	Remark string `json:"remark,omitempty"`
	// Identifier for the transaction with the provider.
	ProviderTransID string `json:"provider_trans_id,omitempty"`
	// Amount of the payout.
	Amount decimal.Decimal `json:"amount,omitempty"`
	// Timestamp when the payout was created.
	CreatedAt time.Time `json:"created_at,omitempty"`
	// Timestamp when the payout was last updated.
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}
