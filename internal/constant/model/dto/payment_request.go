package dto

import (
	"fmt"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// PaymentRequestStatus represents the lifecycle states of a payment request
// This follows enterprise state management patterns for audit and compliance
type PaymentRequestStatus string

const (
	// PaymentRequestStatusPending - Initial state when request is created
	PaymentRequestStatusPending PaymentRequestStatus = "PENDING"

	// PaymentRequestStatusAccepted - Payer has accepted and payment intent is created
	PaymentRequestStatusAccepted PaymentRequestStatus = "ACCEPTED"

	// PaymentRequestStatusDeclined - Payer has explicitly declined the request
	PaymentRequestStatusDeclined PaymentRequestStatus = "DECLINED"

	// PaymentRequestStatusPaid - Payment has been completed successfully
	PaymentRequestStatusPaid PaymentRequestStatus = "PAID"

	// PaymentRequestStatusExpired - Request expired without payer response
	PaymentRequestStatusExpired PaymentRequestStatus = "EXPIRED"

	// PaymentRequestStatusCanceled - Requester canceled before payer response
	PaymentRequestStatusCanceled PaymentRequestStatus = "CANCELED"

	// PaymentRequestStatusFailed - Payment failed after acceptance
	PaymentRequestStatusFailed PaymentRequestStatus = "FAILED"
)

// CreatePaymentRequest represents the request payload for creating a payment request
// Enterprise validation ensures data integrity and business rule compliance
type CreatePaymentRequest struct {
	// PayerID is the SSO ID of the user who will pay (recipient of the request)
	PayerID string `json:"payer_id" example:"user_123456"`

	// Amount to be paid - must be positive and within limits
	Amount decimal.Decimal `json:"amount" example:"150.50"`

	// CurrencyID specifies the currency for the payment request
	CurrencyID uuid.UUID `json:"currency_id" example:"550e8400-e29b-41d4-a716-446655440000"`

	// Note explains the purpose of the payment request (required for audit)
	Note string `json:"note" example:"Dinner bill split from Restaurant ABC"`

	// ExpiresAt sets when the request expires (optional, defaults to 7 days)
	ExpiresAt *time.Time `json:"expires_at,omitempty" example:"2024-10-19T15:00:00Z"`
}

// Validate implements comprehensive enterprise validation for payment request creation
func (c CreatePaymentRequest) Validate() error {
	return validation.ValidateStruct(&c,
		// Payer validation
		validation.Field(&c.PayerID,
			validation.Required.Error("payer ID is required for payment request"),
			validation.Length(1, 255).Error("payer ID must be between 1 and 255 characters"),
		),

		// Amount validation with business rules
		validation.Field(&c.Amount, validation.Required.Error("amount is required"),
			validation.By(ValidateDecimalMin(decimal.NewFromFloat(0.01),
				"amount must be greater than 0"))),

		// Currency validation
		validation.Field(&c.CurrencyID,
			validation.Required.Error("currency ID is required"),
			validation.By(func(value interface{}) error {
				currencyID, ok := value.(uuid.UUID)
				if !ok {
					return fmt.Errorf("currency ID must be a valid UUID")
				}

				if currencyID == uuid.Nil {
					return fmt.Errorf("currency ID is required")
				}

				return nil
			}),
		),

		// Expiry validation
		validation.Field(&c.ExpiresAt, validation.By(func(value interface{}) error {
			if expiresAt, ok := value.(*time.Time); ok && expiresAt != nil {
				now := time.Now()
				if expiresAt.Before(now) {
					return fmt.Errorf("expiry time must be in the future")
				}
			}

			return nil
		})),
	)
}

// PaymentRequest represents a complete payment request entity with all tracking data
type PaymentRequest struct {
	// Core identification
	ID          uuid.UUID `json:"id"           example:"550e8400-e29b-41d4-a716-446655440000"`
	RequesterID string    `json:"requester_id" example:"user_789012"`
	PayerID     string    `json:"payer_id"     example:"user_123456"`

	// Financial details
	Amount        decimal.Decimal      `json:"amount"                   example:"150.50"`
	CurrencyID    uuid.UUID            `json:"currency_id"              example:"550e8400-e29b-41d4-a716-446655440001"`
	Note          string               `json:"note"                     example:"Dinner bill split from Restaurant ABC"`
	Status        PaymentRequestStatus `json:"status"                   example:"PENDING"`
	DeclineReason string               `json:"decline_reason,omitempty" example:"Unable to pay at this time"`
	CancelReason  string               `json:"cancel_reason,omitempty"  example:"Request no longer needed"`

	// Lifecycle timestamps
	CreatedAt time.Time  `json:"created_at"           example:"2024-10-12T15:00:00Z"`
	UpdatedAt time.Time  `json:"updated_at"           example:"2024-10-12T15:00:00Z"`
	ExpiresAt *time.Time `json:"expires_at,omitempty" example:"2024-10-19T15:00:00Z"`
	// Related entities (populated based on context)
	Requester *UserInfo `json:"requester,omitempty"`
	Payer     *UserInfo `json:"payer,omitempty"`
	Currency  *Currency `json:"currency,omitempty"`
}

// AcceptPaymentRequest represents the payload for accepting a payment request
type AcceptPaymentRequest struct {
	// ReturnURL where user is redirected after payment completion
	ReturnURL string `json:"return_url" example:"https://app.example.com/payment-success"`
}

// Validate implements validation for payment request acceptance
func (a AcceptPaymentRequest) Validate() error {
	return validation.ValidateStruct(&a,
		validation.Field(&a.ReturnURL,
			validation.Required.Error("return URL is required"),
			is.URL.Error("return URL must be a valid URL"),
		),
	)
}

// DeclinePaymentRequest represents declining a payment request with reason
type DeclinePaymentRequest struct {
	// Reason for declining (required for audit and user feedback)
	Reason string `json:"reason" example:"Unable to pay at this time"`
}

// CancelPaymentRequest represents canceling a payment request by the requester
type CancelPaymentRequest struct {
	// Reason for cancellation (required for audit)
	Reason string `json:"reason" example:"Request no longer needed"`
}

// Business logic methods for PaymentRequest

// IsExpired checks if the payment request has expired
func (pr *PaymentRequest) IsExpired() bool {
	return pr.ExpiresAt != nil && !pr.ExpiresAt.IsZero() && pr.ExpiresAt.Before(time.Now())
}

// CanAccept determines if the payment request can be accepted by the payer
func (pr *PaymentRequest) CanAccept() bool {
	return pr.Status == PaymentRequestStatusPending && !pr.IsExpired()
}

// CanDecline determines if the payment request can be declined by the payer
func (pr *PaymentRequest) CanDecline() bool {
	return pr.Status == PaymentRequestStatusPending && !pr.IsExpired()
}

// CanCancel determines if the payment request can be canceled by the requester
func (pr *PaymentRequest) CanCancel() bool {
	return pr.Status == PaymentRequestStatusPending
}
