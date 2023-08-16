package dto

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/is"
	"github.com/google/uuid"
)

type CreateUserMandateRow struct {
	ID              uuid.UUID
	PaymentMethodID uuid.UUID
	PayerRefID      uuid.UUID
	Status          SubscriptionStatus
	CreatedAt       time.Time
	UpdatedAt       time.Time
}
type UpdateUserMandateStatusParams struct {
	Status SubscriptionStatus
	ID     uuid.UUID
}

func (c UpdateUserMandateStatusParams) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.ID, validation.Required.Error("mandateID is required"),
			is.UUID.Error("Should be valid UUID")),
		validation.Field(&c.Status, validation.Required.Error("Status is required")),
	)
}
