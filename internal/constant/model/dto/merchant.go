package dto

import (
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/google/uuid"
)

type Merchant struct {
	ID              uuid.UUID           `json:"id"`
	Name            string              `json:"name"`
	Email           string              `json:"email"`
	PhoneNumber     string              `json:"phone_number"`
	Address         string              `json:"address"`
	MerchantName    string              `json:"merchant_name"`
	LicenseDocument string              `json:"license_document"`
	LicenseNumber   string              `json:"license_number"`
	TINNumber       string              `json:"tin_number"`
	Secret          string              `json:"secret"`
	Logo            string              `json:"logo"`
	Recurring       constant.StatusBool `json:"recurring"`
	Detail          string              `json:"detail"`
	ReturnURL       string              `json:"return_url"`
	CallbackURL     string              `json:"callback_url"`
	Status          constant.Status     `json:"status"`
	CreatedAt       time.Time           `json:"created_at"`
	UpdatedAt       time.Time           `json:"updated_at"`
}

func (m Merchant) Validate() error {
	return validation.ValidateStruct(&m,
		validation.Field(&m.Name,
			validation.Required.Error("name is required"),
		),
		validation.Field(&m.Email,
			validation.Required.Error("email is required"),
			is.Email.Error("invalid email provided")),
		validation.Field(&m.PhoneNumber,
			validation.Required.Error("phone number is required"),
			validation.By(ValidatePhone),
		),
	)
}
