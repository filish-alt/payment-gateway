package dto

import (
	"time"

	uuid "github.com/google/uuid"
)

type PaymentMethod struct {
	ID                uuid.UUID `json:"id"`
	Label             string    `json:"label"`
	Name              string    `json:"name"`
	Logo              string    `json:"logo"`
	Status            string    `json:"status"`
	DefaultPlatform   string    `json:"default_platform"`
	RecurringPayments bool      `json:"recurring_payments"`
	Platform          string    `json:"platform"`
	Services          string    `json:"services"`
	RegistrationURL   string    `json:"registration_url"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}
