package dto

import (
	"paymentgateway/internal/constant"
	"time"

	"github.com/google/uuid"
)

// PaymentMethod represents the details of a payment method.
type PaymentMethod struct {
	// Unique identifier for the payment method.
	ID uuid.UUID `json:"id"`
	// Label of the payment method.
	Label string `json:"label"`
	// Name of the payment provider.
	Name constant.PaymentProvider `json:"name"`
	// Logo URL of the payment method.
	Logo string `json:"logo"`
	// Status of the payment method.
	// * PENDING
	// * ACTIVE
	// * INACTIVE
	Status constant.Status `json:"status"`
	// Indicates if web support is available.
	// * YES
	// * NO
	WebSupport constant.StatusBool `json:"web_support"`
	// Indicates if bill support is available.
	// * YES
	// * NO
	BillSupport constant.StatusBool `json:"bill_support"`
	// Indicates if recurring support is available.
	// * YES
	// * NO
	RecurringSupport constant.StatusBool `json:"recurring_support"`
	// Indicates if payment initiation is required.
	// * YES
	// * NO
	RequirePaymentInitiation constant.StatusBool `json:"require_payment_initiation"`
	// Indicates if payout support is available.
	// * YES
	// * NO
	PayoutSupport constant.StatusBool `json:"payout_support"`
	// Indicates if an account is required.
	// * YES
	// * NO
	RequireAccount constant.StatusBool `json:"require_account"`
	// Timestamp when the payment method was last updated.
	UpdatedAt time.Time `json:"updated_at"`
	// Timestamp when the payment method was created.
	CreatedAt time.Time `json:"created_at"`
}
