package dto

import (
	"fmt"
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Product struct {
	// Unique identifier for the product
	ID uuid.UUID `json:"id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001" format:"uuid"`
	// Name of the product
	Name string `json:"name,omitempty" example:"Product A"`
	// Unique identifier for the branch associated with the product
	BranchID uuid.UUID `json:"branch_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440002" format:"uuid"`
	// Unique identifier for the merchant associated with the product
	MerchantID uuid.UUID `json:"merchant_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440003" format:"uuid"`
	// Merchant identifies the merchant associated with the product
	Merchant Merchant `json:"merchant,omitempty"`
	// Prices associated with the product
	Prices []Price `json:"prices,omitempty"`
	// Upgrade policy for the product
	// * OVERWRITE
	// * ADDED
	// * CANCELED
	UpgradePolicy constant.UpgradePolicy `json:"upgrade_policy,omitempty" example:"ADDED"`
	// product picture URL
	PictureURL string `json:"picture_url,omitempty" example:"https://example.com/product-a.jpg"`
	//amount is the price of the product
	Amount decimal.Decimal `json:"amount,omitempty"`

	// Possible values:
	// * ONETIME
	// * RECURRING
	ProductType constant.ProductType `json:"product_type,omitempty" `

	// Description of the product
	Description string `json:"description,omitempty" example:"Product A Description"`
	// Status of the product
	// * PENDING
	// * ACTIVE
	// * INACTIVE
	Status constant.Status `json:"status,omitempty" example:"active"`
	// Timestamp when the product was created
	CreatedAt time.Time `json:"created_at,omitempty" example:"2023-09-11T14:30:00Z" format:"date-time"`
	// Timestamp when the product was last updated
	UpdatedAt time.Time `json:"updated_at,omitempty" example:"2023-09-11T15:45:00Z" format:"date-time"`
}

type CreateProduct struct {
	// Name of the product
	Name string `json:"name" example:"Product A"`
	// Unique identifier for the branch associated with the product
	BranchID uuid.UUID `json:"branch_id" example:"550e8400-e29b-41d4-a716-446655440001"  format:"uuid"`
	// picture URL of the product
	PictureURL string `json:"picture_url,omitempty" example:"https://example.com/product-a.jpg"`
	// Description of the product
	Description string `json:"description" example:"This is Product A"`

	//amount is the price of the product
	Amount decimal.Decimal `json:"amount,omitempty"`

	// Possible values:
	// * ONETIME
	// * RECURRING
	ProductType constant.ProductType `json:"product_type,omitempty" `
}

func (c CreateProduct) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Name,
			validation.Required.Error("product name is required"),
		),
		validation.Field(&c.Amount,
			validation.By(func(value interface{}) error {
				if constant.ProductType(c.ProductType) == constant.ProductType(constant.ProductTypeOneTime) &&
					c.Amount.Cmp(decimal.Zero) <= 0 {
					return fmt.Errorf("amount must be greater than zero for one-time products")
				}

				if constant.ProductType(c.ProductType) == constant.ProductType(constant.ProductTypeRecurring) &&
					c.Amount.Cmp(decimal.Zero) != 0 {
					return fmt.Errorf("amount must be zero for recurring products (price is defined separately)")
				}

				return nil
			})),
	)
}

// UpdateProduct represents the update parameters for a product.
type UpdateProduct struct {
	// Name of the product.
	Name string `json:"name,omitempty" example:"Product A"`
	// Description of the product.
	Description string `json:"description,omitempty" example:"Updated description for Product A"`
	// Upgrade policy for the product.
	// * OVERWRITE
	// * ADDED
	// * CANCELED
	UpgradePolicy constant.UpgradePolicy `json:"upgrade_policy,omitempty" example:"ADDED"`
	// Status of the product
	// * PENDING
	// * ACTIVE
	// * INACTIVE
	// picture URL of the product
	PictureURL string `json:"picture_url,omitempty" example:"https://example.com/product-a.jpg"`

	Amount decimal.Decimal `json:"amount,omitempty"`

	// Possible values:
	// * ONETIME
	// * RECURRING
	ProductType constant.ProductType `json:"product_type,omitempty" `

	Status string `json:"status,omitempty" example:"ACTIVE"`
}

func (c UpdateProduct) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.UpgradePolicy,
			validation.In(
				constant.UpgradePolicyAdded,
				constant.UpgradePolicyCanceled,
				constant.UpgradePolicyOverwrite,
			).Error("invalid upgrade policy provided"),
		),
		validation.Field(&c.Status,
			validation.In(
				string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			).Error("invalid product status provided"),
		),
	)
}
