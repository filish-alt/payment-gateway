package dto

import (
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
)

type Product struct {
	ID          uuid.UUID       `json:"id,omitempty"`
	Name        string          `json:"name,omitempty"`
	BranchID    uuid.UUID       `json:"branch_id,omitempty"`
	MerchantID  uuid.UUID       `json:"merchant_id,omitempty"`
	Prices      []Price         `json:"prices,omitempty"`
	Description string          `json:"description,omitempty"`
	Status      constant.Status `json:"status,omitempty"`
	CreatedAt   time.Time       `json:"created_at,omitempty"`
	UpdatedAt   time.Time       `json:"updated_at,omitempty"`
}

type CreateProduct struct {
	Name        string    `json:"name"`
	BranchID    uuid.UUID `json:"branch_id"`
	Description string    `json:"description"`
}

func (c CreateProduct) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Name,
			validation.Required.Error("product name is required"),
		),
	)
}
