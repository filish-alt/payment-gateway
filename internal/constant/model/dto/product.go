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
	Amount decimal.Decimal `json:"amount"`

	// Possible values:
	// * ONETIME
	// * RECURRING
	PaymentType constant.PaymentType `json:"payment_type" `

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
	Amount decimal.Decimal `json:"amount"`

	// Possible values:
	// * ONETIME
	// * RECURRING
	PaymentType constant.PaymentType `json:"payment_type" `
}

func (c CreateProduct) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Name,
			validation.Required.Error("product name is required"),
		),
		validation.Field(&c.PaymentType,
			validation.Required.Error("payment type is required"),
		),
		validation.Field(&c.Amount,
			validation.By(func(value interface{}) error {
				if c.PaymentType == constant.PaymentTypeOneTime && c.Amount.Cmp(decimal.Zero) <= 0 {
					return fmt.Errorf("amount must be greater than zero for one-time products")
				}
				if c.PaymentType == constant.PaymentTypeRecurring && c.Amount.Cmp(decimal.Zero) != 0 {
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
	Status     string `json:"status,omitempty" example:"ACTIVE"`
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

type PaymentLink struct {
	ID          uuid.UUID       `json:"id"`
	MerchantID  uuid.UUID       `json:"merchant_id"`
	Title       string          `json:"title"`
	ExpiresAt   time.Time       `json:"expires_at"`
	MaxUsage    int64           `json:"max_usage"`
	TotalAmount decimal.Decimal `json:"total_amount"`
	Status      string          `json:"status"`
}
type CreatePaymentLinkInput struct {
	ID          uuid.UUID              `json:"id"`
	MerchantID  uuid.UUID              `json:"merchant_id"`
	Title       string                 `json:"title"`
	ExpiresAt   time.Time              `json:"expires_at"`
	Items       []PaymentLinkItemInput `json:"items"`
	MaxUsage    int64                  `json:"max_usage"`
	TotalAmount decimal.Decimal        `json:"total_amount"`
}
type PaymentLinkItemInput struct {
	ID                uuid.UUID `json:"id"`
	PaymentLinkID     uuid.UUID `json:"payment_link_id"`
	ProductID         uuid.UUID `json:"product_id"`
	Quantity          int32     `json:"quantity"`
	CustomerCanAdjust bool      `json:"customer_can_adjust"`
	MinQuantity       int64     `json:"min_quantity"`
	MaxQuantity       int64     `json:"max_quantity"`
}

type CreatePaymentLinkResponse struct {
	ID          uuid.UUID       `json:"id"`
	URL         string          `json:"url"`
	MerchantID  uuid.UUID       `json:"merchant_id"`
	Title       string          `json:"title"`
	ExpiresAt   time.Time       `json:"expires_at"`
	Products    []Product       `json:"products"`
	TotalAmount decimal.Decimal `json:"total_amount"`
}

type PaymentLinkOutput struct {
	ID         uuid.UUID   `json:"id"`
	ProductID  []uuid.UUID `json:"product_id"`
	MerchantID uuid.UUID   `json:"merchant_id"`
	Title      string      `json:"title"`
	ExpiresAt  time.Time   `json:"expires_at"`
	Status     string      `json:"status"`
}

func (p PaymentLinkItemInput) Validate() error {
	return validation.ValidateStruct(&p,
		validation.Field(&p.MinQuantity,
			validation.By(func(value interface{}) error {
				if !p.CustomerCanAdjust && p.MinQuantity > 0 {
					return fmt.Errorf("min_quantity can only be set if customer_can_adjust is true")
				}
				if p.MinQuantity > int64(p.Quantity) {
					return fmt.Errorf("quantity cannot be less than min")
				}
				return nil
			})),
		validation.Field(&p.MaxQuantity,
			validation.By(func(value interface{}) error {
				if !p.CustomerCanAdjust && p.MaxQuantity > 0 {
					return fmt.Errorf("max_quantity can only be set if customer_can_adjust is true")
				}
				if int64(p.Quantity) > p.MaxQuantity {
					return fmt.Errorf("quantity cannot be greater than max")
				}
				return nil
			})),
		validation.Field(&p.Quantity,
			validation.Required.Error("quantity is required"),
		),
	)

}

func (i CreatePaymentLinkInput) Validate() error {
	return validation.ValidateStruct(&i,
		validation.Field(&i.MerchantID, validation.Required),
		validation.Field(&i.ExpiresAt, validation.Required),
	)
}
