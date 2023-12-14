package dto

import (
	"fmt"
	"paymentgateway/internal/constant"
	"time"

	"github.com/dongri/phonenumber"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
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
	OTP             string    `json:"otp,omitempty"`
	AccountNumber   string    `json:"account_number,omitempty"`
	PaymentMethodID uuid.UUID `json:"payment_method_id,omitempty"`
}
type CustomerPaymentMethod struct {
	ID              uuid.UUID      `json:"id"`
	CustomerID      uuid.UUID      `json:"customer_id"`
	Customer        *Customer      `json:"customer"`
	PaymentMethodID uuid.UUID      `json:"payment_method_id"`
	PaymentMethod   *PaymentMethod `json:"payment_method"`
	AccountNumber   string         `json:"account_number"`
	Status          string         `json:"status"`
	CreatedAt       time.Time      `json:"created_at,omitempty"`
	UpdatedAt       time.Time      `json:"updated_at,omitempty"`
}
type CustomerPayment struct {
	ID                      uuid.UUID              `json:"id"`
	PaymentIntentID         uuid.UUID              `json:"payment_intent_id"`
	CustomerPaymentMethodID uuid.UUID              `json:"customer_payment_method_id"`
	CustomerPaymentMethod   *CustomerPaymentMethod `json:"-"`
	OrderID                 string                 `json:"order_id"`
	CreatedAt               time.Time              `json:"created_at"`
	UpdatedAt               time.Time              `json:"updated_at"`
}

func (c CustomerConsent) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.OTP,
			validation.Required.Error("otp is required"),
		),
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
