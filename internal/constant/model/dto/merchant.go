package dto

import (
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/google/uuid"
)

type UpdateMerchantParams struct {
	ID              uuid.UUID       `json:"id,omitempty"`
	Name            string          `json:"name,omitempty"`
	Status          constant.Status `json:"status,omitempty"`
	Email           string          `json:"email,omitempty"`
	PhoneNumber     string          `json:"phone_number,omitempty"`
	Address         string          `json:"address,omitempty"`
	MerchantName    string          `json:"merchant_name,omitempty"`
	LicenseDocument string          `json:"license_document,omitempty"`
	Logo            string          `json:"logo,omitempty"`
	Recurring       string          `json:"recurring,omitempty"`
	Detail          string          `json:"detail,omitempty"`
	ReturnURL       string          `json:"return_url,omitempty"`
	CallbackURL     string          `json:"callback_url,omitempty"`
}

func (c UpdateMerchantParams) Validate() error {
	return validation.ValidateStruct(&c,
		// Validate the ID as UUID if it has a value.
		validation.Field(&c.ID, validation.When(c.ID != uuid.Nil, is.UUID.Error("id is not a valid uuid"))),
		// Validate the Status if it has a value.
		validation.Field(&c.Status, validation.When(c.Status != "", validation.In(constant.StatusActive,
			constant.StatusInactive, constant.StatusPending).Error("invalid status"))),
		// Validate the PhoneNumber using the ValidatePhone function if it has a value.
		validation.Field(&c.PhoneNumber, validation.When(c.PhoneNumber != "", validation.By(ValidatePhone))),
		// Validate the Email as an email if it has a value.
		validation.Field(&c.Email, validation.When(c.Email != "", is.Email.Error("invalid email"))),
	)
}

type Merchant struct {
	ID              uuid.UUID           `json:"id,omitempty"`
	Name            string              `json:"name,omitempty"`
	Email           string              `json:"email,omitempty"`
	PhoneNumber     string              `json:"phone_number,omitempty"`
	Address         string              `json:"address,omitempty"`
	MerchantName    string              `json:"merchant_name,omitempty"`
	LicenseDocument string              `json:"license_document,omitempty"`
	LicenseNumber   string              `json:"license_number,omitempty"`
	TINNumber       string              `json:"tin_number,omitempty"`
	Secret          string              `json:"secret,omitempty"`
	Logo            string              `json:"logo,omitempty"`
	Recurring       constant.StatusBool `json:"recurring,omitempty"`
	Detail          string              `json:"detail,omitempty"`
	ReturnURL       string              `json:"return_url,omitempty"`
	CallbackURL     string              `json:"callback_url,omitempty"`
	Status          constant.Status     `json:"status,omitempty"`
	WalletID        string              `json:"wallet_id,omitempty"`
	CreatedAt       time.Time           `json:"created_at,omitempty"`
	UpdatedAt       time.Time           `json:"updated_at,omitempty"`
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

type MerchantKey struct {
	ID            uuid.UUID
	TokenID       uuid.UUID
	WebhookSecret string
	Merchant      Merchant
	Status        constant.Status
	CreatedAt     time.Time
}
type CreateMerchantKeyParams struct {
	TokenID       uuid.UUID `json:"token_id"`
	MerchantID    uuid.UUID `json:"merchant_id"`
	WebhookSecret string    `json:"webhook_secret"`
}
