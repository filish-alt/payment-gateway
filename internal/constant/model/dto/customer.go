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

type CustomerList struct {
	ID          uuid.UUID       `json:"id"`
	FullName    string          `json:"full_name"`
	PhoneNumber string          `json:"phone_number"`
	Email       string          `json:"email"`
	Status      constant.Status `json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	Merchant    *Merchant       `json:"merchant"`
}
