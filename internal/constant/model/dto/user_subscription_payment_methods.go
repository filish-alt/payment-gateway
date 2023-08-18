package dto

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/is"
	"github.com/google/uuid"
)

type GetusersubscriptionMethodsParams struct {
	UserSubscriptionID uuid.UUID
	Status             SubscriptionStatus
}
type CreateUserSubscriptionMethodsParams struct {
	UserSubscriptionID uuid.UUID
	PaymentMethodID    uuid.UUID
}
type UpdateUserSubscriptionMethodsParams struct {
	Status SubscriptionStatus
	ID     uuid.UUID
}

func (c CreateUserSubscriptionMethodsParams) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.PaymentMethodID, validation.Required.Error("paymentMethodID is required"),
			is.UUID.Error("Should be valid UUID")),
		validation.Field(&c.UserSubscriptionID, validation.Required.Error("UserSubscriptionID is required"),
			is.UUID.Error("Should be valid UUID")),
	)
}
func (c UpdateUserSubscriptionMethodsParams) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.ID, validation.Required.Error("paymentMethodID is required"),
			is.UUID.Error("Should be valid UUID")),
		validation.Field(&c.Status, validation.Required.Error("Status is required")),
	)
}

type UserSubscriptionPaymentMethod struct {
	ID                 uuid.UUID
	UserSubscriptionID uuid.UUID
	PaymentMethodID    uuid.UUID
	Status             SubscriptionStatus
	CreatedAt          time.Time
	UpdatedAt          time.Time
}
