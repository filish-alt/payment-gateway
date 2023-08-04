package dto

import (
	"errors"
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/google/uuid"
)

// SubscriptionStatus represents the status of a user subscription.
type SubscriptionStatus string

const (
	// SubscriptionStatusActive represents an active user subscription.
	SubscriptionStatusActive SubscriptionStatus = "ACTIVE"
	// SubscriptionStatusPending represents a pending user subscription.
	SubscriptionStatusPending SubscriptionStatus = "PENDING"
	// SubscriptionStatusCanceled represents a canceled user subscription.
	SubscriptionStatusCanceled SubscriptionStatus = "CANCELED"
	// SubscriptionStatusExpired represents an expired user subscription.
	SubscriptionStatusExpired SubscriptionStatus = "EXPIRED"
)

type UserSubscription struct {
	ID              uuid.UUID `json:"id,omitempty"`
	CustomerID      uuid.UUID `json:"customer_id"`
	Customer        *Customer
	PriceID         uuid.UUID `json:"price_id"`
	Subscription    *Price
	PaymentMethodID uuid.UUID `json:"payment_method_id"`
	PaymentMethod   *PaymentMethod

	Status                   SubscriptionStatus `json:"status"`
	LastPaid                 time.Time          `json:"last_paid"`
	NextPaymentExpected      time.Time          `json:"next_payment_expected"`
	TotalCyclesPaid          int64              `json:"total_cycles_paid"`
	Remark                   string             `json:"remark"`
	ProcessorInitiated       Status             `json:"processor_initiated"`
	TrialStart               time.Time          `json:"trial_start"`
	TrialEnd                 time.Time          `json:"trial_end"`
	CurrentPeriodStart       time.Time          `json:"current_period_start"`
	CurrentPeriodEnd         time.Time          `json:"current_period_end"`
	CancelledAt              time.Time          `json:"cancelled_at"`
	CancelAtPeriodEnd        Status             `json:"cancel_at_period_end"`
	RequirePaymentInitiation Status             `json:"require_payment_initiation"`
	CreatedAt                time.Time          `json:"created_at"`
	UpdatedAt                time.Time          `json:"updated_at"`
}

type CreateUserSubscription struct {
	PriceID    uuid.UUID `json:"price_id"`
	CustomerID uuid.UUID `json:"customer_id"`
}

func (c CreateUserSubscription) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.PriceID,
			validation.Required.Error("price id is required"),
			validation.By(func(value interface{}) error {
				// Check if the value is a null UUID
				if v, ok := value.(uuid.UUID); !ok || v == uuid.Nil {
					return errors.New("price id cannot be a null")
				}
				return nil
			}),
		),
		validation.Field(&c.CustomerID,
			validation.Required.Error("customer id is required"),
			validation.By(func(value interface{}) error {
				// Check if the value is a null UUID
				if v, ok := value.(uuid.UUID); !ok || v == uuid.Nil {
					return errors.New("customer id cannot be a null")
				}
				return nil
			}),
		),
	)
}
