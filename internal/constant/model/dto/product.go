package dto

import (
	"fmt"
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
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
	Amount decimal.Decimal `json:"amount,omitempty"`

	// Possible values:
	// * ONETIME
	// * RECURRING
	PaymentType constant.PaymentType `json:"payment_type,omitempty" `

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
	PaymentType constant.PaymentType `json:"payment_type" `
}

func (c CreateProduct) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Name,
			validation.Required.Error("product name is required"),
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

// PaymentLinkDetail represents detailed information about a payment link for public access
type PaymentLinkDetail struct {
	PaymentLink           PaymentLink               `json:"payment_link"`
	AllowedPaymentMethods []PaymentMethod           `json:"allowed_payment_methods,omitempty"`
	AutomaticDiscount     DiscountApplicationDetail `json:"automatic_discount,omitempty"`
	IsExpired             bool                      `json:"is_expired"`
	CanAccess             bool                      `json:"can_access"`
	AccessMessage         string                    `json:"access_message,omitempty"`
}

type PaymentLink struct {
	// Unique identifier for the payment link
	ID uuid.UUID `json:"id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001" format:"uuid"`

	MerchantID uuid.UUID `json:"merchant_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440003" format:"uuid"`

	Title string `json:"title,omitempty" example:"Invoice Payment for Order #123"`

	Description string `json:"description,omitempty" example:"Payment for premium subscription service"`

	Amount decimal.Decimal `json:"amount,omitempty" example:"100.50"`

	CurrencyID uuid.UUID `json:"currency_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440004" format:"uuid"`
	// Pre-bound customer phone number (optional)
	CustomerPhone string `json:"customer_phone,omitempty" example:"+251912345678"`
	// Pre-bound customer name (optional)
	CustomerName string `json:"customer_name,omitempty" example:"John Doe"`
	// Pre-bound customer email (optional)
	CustomerEmail string `json:"customer_email,omitempty" example:"john@example.com"`
	// Public shareable URL for the payment link
	LinkURL string `json:"link_url,omitempty" example:"https://pay.example.com/link/abc123"`
	// Short code for the link (for easier sharing)
	ShortCode string `json:"short_code,omitempty" example:"PAY123"`
	// Link expiration time (optional)
	ExpiresAt *time.Time `json:"expires_at,omitempty" example:"2024-12-31T23:59:59Z" format:"date-time"`
	// Current status of the link
	Status constant.Status `json:"status,omitempty" example:"ACTIVE"`
	// Number of times the link has been accessed
	AccessCount int64 `json:"access_count,omitempty" example:"5"`
	// Payment method restrictions
	PaymentMethodList []uuid.UUID `json:"payment_method_list,omitempty"`
	// Associated payment intent details
	PaymentIntent *PaymentIntent `json:"payment_intent,omitempty"`
	// Merchant details
	Merchant Merchant `json:"merchant,omitempty"`
	// Currency details
	Currency Currency `json:"currency,omitempty"`
	// Wallet details
	Wallet Wallet `json:"wallet_id,omitempty"`
	// Timestamps
	ProductID      []uuid.UUID            `json:"product_id"`
	IsProductBased bool                   `json:"is_product_based"`
	Items          []PaymentLinkItemInput `json:"items"`
	TotalAmount    decimal.Decimal        `json:"total_amount"`
	CreatedAt      time.Time              `json:"created_at,omitempty" example:"2023-09-11T14:30:00Z" format:"date-time"`
	UpdatedAt      time.Time              `json:"updated_at,omitempty" example:"2023-09-12T10:15:00Z" format:"date-time"`
}
type CreatePaymentLinkInput struct {
	ID             uuid.UUID `json:"id"`
	MerchantID     uuid.UUID `json:"merchant_id"`
	LinkURL        string    `json:"-"`
	Code           string    `json:"-"`
	Title          string    `json:"title"`
	IsProductBased bool      `json:"is_product_based"`
	Description    string    `json:"description,omitempty" example:"Payment for premium subscription service"`
	// Amount to be paid
	Amount decimal.Decimal `json:"amount" example:"100.50"`
	// Currency for the payment
	CurrencyID uuid.UUID `json:"currency_id" example:"550e8400-e29b-41d4-a716-446655440004" format:"uuid"`
	// Pre-bind customer phone number (optional)
	Phone string `json:"phone,omitempty" example:"+251912345678"`
	// Pre-bound customer name (optional)
	CustomerName string `json:"customer_name,omitempty" example:"John Doe"`
	// Pre-bound customer email (optional)
	CustomerEmail     string      `json:"customer_email,omitempty" example:"john@example.com"`
	PaymentMethodList []uuid.UUID `json:"payment_method_list,omitempty"`
	// CallBackURL URL for payment notifications
	CallBackURL string `json:"call_back_url,omitempty" example:"https://merchant.com/webhook"`
	// Return URL after payment completion
	ReturnURL string `json:"return_url,omitempty" example:"https://merchant.com/success"`
	// Wallet ID for the payment
	WalletID    uuid.UUID              `json:"wallet_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440005" format:"uuid"`
	ExpiresAt   *time.Time             `json:"expires_at"`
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

type UpdatePaymentLink struct {
	Title       string                 `json:"title,omitempty" example:"Updated Invoice Payment"`
	Description string                 `json:"description,omitempty" example:"Updated payment description"`
	Status      constant.Status        `json:"status,omitempty" example:"INACTIVE"`
	ExpiresAt   *time.Time             `json:"expires_at,omitempty" example:"2024-12-31T23:59:59Z" format:"date-time"`
	MaxUsage    int64                  `json:"max_usage"`
	Items       []PaymentLinkItemInput `json:"items"`
}

type PaymentLinkCheckout struct {
	CustomerPhone string `json:"customer_phone,omitempty" example:"+251912345678"`
	CustomerName  string `json:"customer_name,omitempty" example:"John Doe"`
	CustomerEmail string `json:"customer_email,omitempty" example:"john@example.com"`
}

func (c PaymentLinkCheckout) Validate(hasPreBoundPhone bool) error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.CustomerPhone,
			validation.When(!hasPreBoundPhone,
				validation.Required.Error("customer phone is required"),
				validation.By(ValidatePhone),
			),
		),
		validation.Field(&c.CustomerEmail,
			validation.When(c.CustomerEmail != "",
				is.EmailFormat.Error("invalid email format"),
			),
		),
	)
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

func (c CreatePaymentLinkInput) Validate(pm []PaymentMethod) error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Title,
			validation.Required.Error("title is required"),
			validation.Length(1, 100).Error("title must be between 1 and 100 characters"),
		),
		validation.Field(&c.CurrencyID,
			validation.Required.Error("currency_id is required"),
			validation.By(func(value interface{}) error {
				currencyID, ok := value.(uuid.UUID)
				if !ok {
					return fmt.Errorf("currency_id must be uuid")
				}

				if currencyID == uuid.Nil {
					return fmt.Errorf("currency_id must be valid uuid")
				}

				return nil
			}),
		),
		validation.Field(&c.Phone,
			validation.When(c.Phone != "",
				validation.By(ValidatePhone),
			),
		),
		validation.Field(&c.ExpiresAt,
			validation.When(c.ExpiresAt != nil,
				validation.By(func(value interface{}) error {
					expiresAt, ok := value.(*time.Time)
					if !ok || expiresAt == nil {
						return nil
					}

					if expiresAt.Before(time.Now()) {
						return fmt.Errorf("expires_at must be in the future")
					}

					return nil
				}),
			),
		),
		validation.Field(&c.PaymentMethodList,
			validation.By(func(value interface{}) error {
				v, ok := value.([]uuid.UUID)
				if !ok {
					return fmt.Errorf("invalid payment method list")
				}

				if len(v) > 0 {
					if !VerifyPaymentMethod(pm, v) {
						return fmt.Errorf("invalid payment method")
					}
				}

				return nil
			}),
		),
		validation.Field(&c.CallBackURL,
			validation.When(c.CallBackURL != "",
				is.URL.Error("invalid callback url"),
			),
		),
		validation.Field(&c.ReturnURL,
			validation.When(c.ReturnURL != "",
				is.URL.Error("invalid return url"),
			),
		),
	)
}
