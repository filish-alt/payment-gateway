package dto

import (
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/google/uuid"
)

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
	WebhookSecret uuid.UUID
	MerchantID    uuid.UUID
	Status        constant.Status
	CreatedAt     time.Time
}
type CreateMerchantkEYParams struct {
	TokenID       uuid.UUID `json:"token_id"`
	MerchantID    uuid.UUID `json:"merchant_id"`
	WebhookSecret uuid.UUID `json:"webhook_secret"`
}

type UpdateMerchantKeyParams struct {
	Status     constant.Status `json:"status"`
	DeletedAt  time.Time       `json:"deleted_at"`
	MerchantID uuid.UUID       `json:"merchant_id"`
}
