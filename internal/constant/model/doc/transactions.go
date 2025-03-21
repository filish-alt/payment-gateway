package doc

import (
	"time"

	"github.com/gofrs/uuid"
)

type TransactionType string

const (
	TransactionTypeTransfer TransactionType = "TRANSFER"
	TransactionTypeDeposit  TransactionType = "DEPOSIT"
	TransactionTypeWithdraw TransactionType = "WITHDRAW"
)

type TransactionStatus string

const (
	TransactionStatusPending  TransactionStatus = "PENDING"
	TransactionStatusApproved TransactionStatus = "APPROVED"
	TransactionStatusRejected TransactionStatus = "REJECTED"
)

type Transactions struct {
	ID                     uuid.UUID              `json:"id"`
	Type                   TransactionType        `json:"type"`
	Status                 TransactionStatus      `json:"status"`
	Note                   string                 `json:"note"`
	PaymentReferenceNumber string                 `json:"payment_reference_number"`
	ProductPaymentID       string                 `json:"product_payment_id"`
	Detail                 map[string]interface{} `json:"detail"`
	CreatedAt              time.Time              `json:"created_at"`
}
