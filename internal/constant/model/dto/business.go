package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Status string

const (
	StatusPending  Status = "PENDING"
	StatusActive   Status = "ACTIVE"
	StatusInactive Status = "INACTIVE"
)

type Business struct {
	ID              uuid.UUID       `json:"id"`
	Name            string          `json:"name"`
	Email           string          `json:"email"`
	PhoneNumber     string          `json:"phone_number"`
	Address         string          `json:"address"`
	BusinessName    string          `json:"business_name"`
	LicenseDocument string          `json:"license_document"`
	LicenseNumber   string          `json:"license_number"`
	TINNumber       string          `json:"tin_number"`
	Secret          string          `json:"secret"`
	Logo            string          `json:"logo"`
	UnitAmount      decimal.Decimal `json:"unit_amount"`
	Recurring       string          `json:"recurring"`
	Detail          string          `json:"detail"`
	ReturnURL       string          `json:"return_url"`
	CallbackURL     string          `json:"call_back_url"`
	Commission      string          `json:"commission"`
	Status          Status          `json:"status"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
	DeletedAt       time.Time       `json:"deleted_at"`
}
