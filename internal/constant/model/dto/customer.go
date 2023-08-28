package dto

import (
	"fmt"
	"paymentgateway/internal/constant"
	"time"

	"github.com/dongri/phonenumber"
	"github.com/google/uuid"
)

type Customer struct {
	ID          uuid.UUID       `json:"id"`
	MerchantID  uuid.UUID       `json:"merchant_id"`
	FullName    string          `json:"full_name"`
	PhoneNumber string          `json:"phone_number"`
	Email       string          `json:"email"`
	Status      constant.Status `json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

func ValidatePhone(phone any) error {
	str := phonenumber.Parse(fmt.Sprintf("%v", phone), "ET")
	if str == "" {
		return fmt.Errorf("invalid phone number")
	}
	return nil
}

type CustomerConsent struct {
	OTP             string `json:"otp,omitempty"`
	AccountNumber   string `json:"account_number,omitempty"`
	PaymentMethodID string `json:"payment_method_id,omitempty"`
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
