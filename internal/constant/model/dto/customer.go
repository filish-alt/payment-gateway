package dto

import (
	"fmt"
	"paymentgateway/internal/constant"
	"time"

	"github.com/dongri/phonenumber"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Customer represents a customer entity.
type Customer struct {
	// Unique identifier for the customer.
	ID uuid.UUID `json:"id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001" format:"uuid"`
	// Unique identifier for the merchant associated with the customer.
	MerchantID uuid.UUID `json:"merchant_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440002" format:"uuid"`
	// Full name of the customer.
	FullName string `json:"full_name,omitempty" example:"John Doe"`
	// Phone number of the customer.
	PhoneNumber string `json:"phone_number,omitempty" example:"+1234567890"`
	// Email address of the customer.
	Email string `json:"email,omitempty" example:"john.doe@example.com"`
	// Status of the customer.
	// * ACTIVE
	// * INACTIVE
	Status constant.Status `json:"status,omitempty" example:"active"`
	// Timestamp when the customer was created.
	CreatedAt time.Time `json:"created_at,omitempty" example:"2023-09-11T14:30:00Z" format:"date-time"`
	// Timestamp when the customer was last updated.
	UpdatedAt time.Time `json:"updated_at,omitempty" example:"2023-09-12T10:15:00Z" format:"date-time"`
}

func ValidatePhone(phone any) error {
	str := phonenumber.Parse(fmt.Sprintf("%v", phone), "ET")
	if str == "" {
		return fmt.Errorf("invalid phone number")
	}

	return nil
}

type CustomerList struct {
	// Unique identifier for the customer
	ID uuid.UUID `json:"id" example:"550e8400-e29b-41d4-a716-446655440000" format:"uuid"`
	// Full name of the customer
	FullName string `json:"full_name" example:"John Doe"`
	// Phone number of the customer
	PhoneNumber string `json:"phone_number" example:"+1234567890"`
	// Email address of the customer
	Email string `json:"email" example:"john.doe@example.com"`
	// Status of the customer (active, inactive)
	Status constant.Status `json:"status" example:"active"`
	// Timestamp when the customer was created
	CreatedAt time.Time `json:"created_at" example:"2023-09-11T14:30:00Z" format:"date-time"`
	// Timestamp when the customer was last updated
	UpdatedAt time.Time `json:"updated_at" example:"2023-09-11T15:45:00Z" format:"date-time"`
	// Merchant associated with the customer
	Merchant Merchant `json:"merchant"`
}

type CustomerConsent struct {
	OTP           string `json:"otp,omitempty"`
	AccountNumber string `json:"account_number,omitempty"`
}

type ValidateCustomerConsent struct {
	AccountNumber   string    `json:"account_number,omitempty"`
	PaymentMethodID uuid.UUID `json:"payment_method_id,omitempty"`
}

func (c ValidateCustomerConsent) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.AccountNumber,
			validation.Required.Error("account number is required"),
		),
		validation.Field(&c.PaymentMethodID,
			validation.Required.Error("payment method id is required"),
			validation.By(func(value interface{}) error {
				if v, ok := value.(uuid.UUID); !ok || v == uuid.Nil {
					return fmt.Errorf("payment method cannot be null")
				}

				return nil
			}),
		),
	)
}

// TopSpendingCustomersQueryParams defines the query parameters
// for fetching the top spending customers.
//
// Fields:
//   - PaymentType: Filter by payment type (optional).
//   - Page: Page number for pagination (optional).
//   - PerPage: Number of items per page (optional).
//   - StartTime: Start of the date range filter (required).
//   - EndTime: End of the date range filter (required, must be after StartTime).
type TopSpendingCustomersQueryParams struct {
	PaymentType string    `form:"payment_type"` // Optional filter for payment type
	Page        int       `form:"page"`         // Optional page number for pagination
	PerPage     int       `form:"per_page"`     // Optional number of items per page
	StartTime   time.Time `form:"start_time"`   // Required: start of the time range
	EndTime     time.Time `form:"end_time"`     // Required: end of the time range
}

// Validate checks that the required query parameters are valid.
func (q TopSpendingCustomersQueryParams) Validate() error {
	return validation.ValidateStruct(&q,
		validation.Field(&q.StartTime,
			validation.Required.Error("start_time is required"),
		),
		validation.Field(&q.EndTime,
			validation.Required.Error("end_time is required"),
			validation.By(func(value interface{}) error {
				endTime, ok := value.(time.Time)
				if !ok {
					return fmt.Errorf("invalid end_time value")
				}

				if !endTime.After(q.StartTime) {
					return fmt.Errorf("end_time must be after start_time")
				}

				return nil
			}),
		),
	)
}

// GetTopSpendingCustomersRow represents a customer's spending summary for reporting
type GetTopSpendingCustomersRow struct {
	Customer
	// Sum of all successful payments in ETB
	TotalSpending decimal.Decimal `json:"total_spending"`
	// UTC timestamp of most recent successful payment
	LastPurchase time.Time `json:"last_purchase"`
}
