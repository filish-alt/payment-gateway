package dto

import (
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/google/uuid"
)

type Product struct {
	ID          uuid.UUID       `json:"id"`
	Name        string          `json:"name"`
	BranchID    uuid.UUID       `json:"branch_id"`
	MerchantID  uuid.UUID       `json:"merchant_id"`
	Prices      []Price         `json:"prices"`
	Description string          `json:"description"`
	Status      constant.Status `json:"status"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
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
