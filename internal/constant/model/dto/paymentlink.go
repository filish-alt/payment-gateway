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

// PaymentLinkDetail represents a complete payment link with its allowed payment methods
// This is typically used when returning detailed payment link information to clients
type PaymentLinkDetail struct {
	// PaymentLink contains the core payment link information
	PaymentLink PaymentLink `json:"payment_link"`
	// AllowedPaymentMethods lists all payment methods available for this payment link
	AllowedPaymentMethods []PaymentMethod `json:"allowed_payment_methods,omitempty"`
}

// PaymentLink represents a payment link entity with all its associated data
// This is the main DTO used for payment link operations and API responses
type PaymentLink struct {
	// ID is the unique identifier for the payment link
	ID uuid.UUID `json:"id,omitempty"`

	// MerchantID identifies the merchant who owns this payment link
	MerchantID uuid.UUID `json:"merchant_id,omitempty"`

	// Title is the display name for the payment link
	Title string `json:"title,omitempty"`

	// Description provides additional details about the payment link purpose
	Description string `json:"description,omitempty"`

	// CurrencyID specifies the currency for payments made through this link
	CurrencyID uuid.UUID `json:"currency_id,omitempty"`
	// CustomerPhone is a pre-bound customer phone number (optional)
	CustomerPhone string `json:"customer_phone,omitempty"`
	// CustomerName is a pre-bound customer name (optional)
	CustomerName string `json:"customer_name,omitempty"`
	// CustomerEmail is a pre-bound customer email (optional)
	CustomerEmail string `json:"customer_email,omitempty"`
	// LinkURL is the full URL where customers can access this payment link
	LinkURL string `json:"link_url,omitempty"`
	// Code is a short code for the link (for easier sharing)
	Code string `json:"code,omitempty"`

	// ExpiresAt defines when this payment link expires and becomes inactive
	ExpiresAt *time.Time `json:"expires_at,omitempty"`

	// Status indicates if the payment link is active, inactive, etc.
	Status constant.Status `json:"status,omitempty"`

	// MaxUsage limits how many times this payment link can be used (0 = unlimited)
	MaxUsage int64 `json:"max_usage,omitempty"`

	// PaymentMethodList specifies which payment methods are allowed for this link
	PaymentMethodList []uuid.UUID `json:"payment_method_list,omitempty"`

	// Merchant contains the full merchant information (populated from joins)
	Merchant Merchant `json:"merchant,omitempty"`

	// Wallet specifies the wallet to receive payments (optional)
	Wallet Wallet `json:"wallet,omitempty"`
	// IsProductBased indicates if this link is for specific products or a fixed amount
	IsProductBased constant.StatusBool `json:"is_product_based,omitempty"`
	// Products contains comprehensive product details with prices (used for responses)
	Products []PaymentLinkProduct `json:"products,omitempty"`
	// TotalAmount is the fixed amount for non-product-based links
	TotalAmount decimal.Decimal `json:"total_amount,omitempty"`
	// QRCode contains QR code data for this payment link (generated on-demand)
	QRCode *PaymentLinkQRCode `json:"qr_code,omitempty"`
	// CreatedAt indicates when this payment link was created
	CreatedAt time.Time `json:"created_at,omitempty" example:"2023-09-11T14:30:00Z" format:"date-time"`
	// UpdatedAt indicates when this payment link was last modified
	UpdatedAt time.Time `json:"updated_at,omitempty" example:"2023-09-12T10:15:00Z" format:"date-time"`
	// Currency contains the full currency information (populated from joins)
	Currency Currency `json:"currency,omitempty"`
}

// CreatePaymentLink represents the data required to create a new payment link
// This DTO is used for payment link creation requests from clients
type CreatePaymentLink struct {
	// MerchantID identifies the merchant creating this payment link (required)
	MerchantID uuid.UUID `json:"merchant_id"`
	// LinkURL is the full URL where customers can access this payment link (required)
	LinkURL string `json:"link_url"`
	// Code is a short code for the link for easier sharing (required)
	Code string `json:"code"`
	// Title is the display name for the payment link (required)
	Title string `json:"title"`
	// IsProductBased indicates if this link is for specific products or a fixed amount (required)
	IsProductBased constant.StatusBool `json:"is_product_based"`
	// Description provides additional details about the payment link purpose (optional)
	Description string `json:"description,omitempty"`
	// CurrencyID specifies the currency for payments (optional - uses default if not provided)
	CurrencyID uuid.UUID `json:"currency_id,omitempty"`
	// CustomerPhone allows pre-binding a customer phone number (optional)
	CustomerPhone string `json:"customer_phone,omitempty"`
	// CustomerName allows pre-binding a customer name (optional)
	CustomerName string `json:"customer_name,omitempty"`
	// CustomerEmail allows pre-binding a customer email (optional)
	CustomerEmail string `json:"customer_email,omitempty"`
	// PaymentMethodList restricts which payment methods are allowed (optional)
	PaymentMethodList []uuid.UUID `json:"payment_method_list,omitempty"`
	// CallBackURL is the URL for payment notifications (optional)
	CallBackURL string `json:"call_back_url,omitempty"`
	// ReturnURL is the URL to redirect after payment completion (optional)
	ReturnURL string `json:"return_url,omitempty"`
	// WalletID specifies which wallet should receive payments (optional)
	WalletID uuid.UUID `json:"wallet_id,omitempty"`
	// ExpiresAt defines when this payment link expires (required)
	ExpiresAt *time.Time `json:"expires_at"`
	// Items contains products to be included if IsProductBased is true (optional)
	Items []PaymentLinkItemInput `json:"items,omitempty"`
	// MaxUsage limits how many times this link can be used - 0 means unlimited (required)
	MaxUsage int64 `json:"max_usage"`
	// TotalAmount is the fixed amount for non-product-based links (required)
	TotalAmount decimal.Decimal `json:"total_amount"`
}

// CreatePaymentLinkInput represents input data for creating a payment link
// This is a simplified version of CreatePaymentLink used in specific contexts
type CreatePaymentLinkInput struct {
	// Title is the display name for the payment link (required)
	Title string `json:"title"`
	// Description provides additional details about the payment link (optional)
	Description string `json:"description,omitempty"`
	// CurrencyID specifies the currency for payments (optional)
	CurrencyID uuid.UUID `json:"currency_id,omitempty"`
	// CustomerPhone allows pre-binding a customer phone number (optional)
	CustomerPhone string `json:"customer_phone,omitempty"`
	// CustomerName allows pre-binding a customer name (optional)
	CustomerName string `json:"customer_name,omitempty"`
	// CustomerEmail allows pre-binding a customer email (optional)
	CustomerEmail string `json:"customer_email,omitempty"`
	// PaymentMethodList restricts which payment methods are allowed (optional)
	PaymentMethodList []uuid.UUID `json:"payment_method_list,omitempty"`
	// CallBackURL is the URL for payment notifications (optional)
	CallBackURL string `json:"call_back_url,omitempty"`
	// ReturnURL is the URL to redirect after payment completion (optional)
	ReturnURL string `json:"return_url,omitempty"`
	// WalletID specifies which wallet should receive payments (optional)
	WalletID uuid.UUID `json:"wallet_id,omitempty"`
	// ExpiresAt defines when this payment link expires (required)
	ExpiresAt *time.Time `json:"expires_at"`
	// Items contains products to be included in the payment link (required)
	Items []PaymentLinkItemInput `json:"items"`
	// MaxUsage limits how many times this link can be used - 0 means unlimited (required)
	MaxUsage int64 `json:"max_usage"`
	// TotalAmount is the total amount for this payment link (required)
	TotalAmount decimal.Decimal `json:"total_amount"`
}

// PaymentLinkItemInput represents a basic product item input for payment links
// This DTO is used when creating or updating payment links with product information
type PaymentLinkItemInput struct {
	// ID is the unique identifier for this payment link item
	ID uuid.UUID `json:"id"`
	// PaymentLinkID is the ID of the payment link this item belongs to
	PaymentLinkID uuid.UUID `json:"payment_link_id"`
	// ProductID identifies the product being included in the payment link
	ProductID uuid.UUID `json:"product_id"`
	// Quantity is the default quantity set by the merchant
	Quantity int64 `json:"quantity"`
	// CustomerCanAdjust indicates if customers can modify the quantity
	CustomerCanAdjust bool `json:"customer_can_adjust"`
	// MinQuantity is the minimum quantity allowed if CustomerCanAdjust is true
	MinQuantity int64 `json:"min_quantity"`
	// MaxQuantity is the maximum quantity allowed if CustomerCanAdjust is true
	MaxQuantity int64 `json:"max_quantity"`
}

// PaymentLinkProduct represents a comprehensive product in a payment link with full details
// This DTO is used in API responses where complete product information is needed,
// including pricing details and quantity configuration
type PaymentLinkProduct struct {
	// ProductID is the unique identifier of the product
	ProductID uuid.UUID `json:"product_id"`
	// Name is the product name/title
	Name string `json:"name"`
	// Description provides additional details about the product (optional)
	Description string `json:"description,omitempty"`
	// Amount is the base price of the product (optional - may use price variations)
	Amount decimal.Decimal `json:"amount,omitempty"`
	// PictureURL is the URL to the product image (optional)
	PictureURL string `json:"picture_url,omitempty"`
	// Status indicates if the product is active, inactive, etc.
	Status constant.Status `json:"status"`
	// Type categorizes the product (e.g., digital, physical, subscription)
	Type constant.ProductType `json:"type,omitempty"`
	// UpgradePolicy defines how this product can be upgraded (optional)
	UpgradePolicy constant.UpgradePolicy `json:"upgrade_policy,omitempty"`
	// BranchID associates the product with a specific merchant branch (optional)
	BranchID uuid.UUID `json:"branch_id,omitempty"`
	// CreatedAt indicates when this product was created
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt indicates when this product was last modified
	UpdatedAt time.Time `json:"updated_at"`
	// MerchantQuantity is the default quantity set by the merchant for this payment link
	MerchantQuantity int32 `json:"merchant_quantity"`
	// AllowCustomerQty indicates if customers can adjust the quantity
	AllowCustomerQty bool `json:"allow_customer_qty"`
	// MinQuantity is the minimum allowed quantity if customer adjustment is enabled
	MinQuantity int64 `json:"min_quantity,omitempty"`
	// MaxQuantity is the maximum allowed quantity if customer adjustment is enabled
	MaxQuantity int64 `json:"max_quantity,omitempty"`
	// Prices contains all pricing variations available for this product
	Prices []PaymentLinkProductPrice `json:"prices,omitempty"`
}

// PaymentLinkProductPrice represents a comprehensive price configuration for a product in a payment link
// This DTO contains all pricing details including recurring billing, surcharges, and currency information
type PaymentLinkProductPrice struct {
	// ID is the unique identifier for this price configuration
	ID uuid.UUID `json:"id"`
	// Name is the display name for this price option
	Name string `json:"name"`
	// Description provides additional details about this pricing option (optional)
	Description string `json:"description,omitempty"`
	// Amount is the price value in the specified currency
	Amount decimal.Decimal `json:"amount"`
	// Expiration defines when this price expires (optional - for promotional pricing)
	Expiration time.Time `json:"expiration,omitempty"`
	// Frequency defines the billing frequency for recurring payments
	Frequency constant.Frequency `json:"frequency"`
	// FrequencyInterval works with Frequency to define billing intervals (e.g., every 2 months)
	FrequencyInterval int64 `json:"frequency_interval"`
	// Status indicates if this price option is active, inactive, etc.
	Status constant.Status `json:"status"`
	// RecurringCycle defines how many billing cycles this price applies to
	RecurringCycle int64 `json:"recurring_cycle"`
	// GracePeriod defines the grace period for late payments (optional)
	GracePeriod string `json:"grace_period,omitempty"`
	// ImmediateCancelRequire indicates if immediate cancellation is required
	ImmediateCancelRequire constant.StatusBool `json:"immediate_cancel_require"`
	// SurchargeMerchant indicates if surcharges should be applied to the merchant
	SurchargeMerchant constant.StatusBool `json:"surcharge_merchant"`
	// ServiceID associates this price with a specific service (optional)
	ServiceID string `json:"service_id,omitempty"`
	// Extra contains additional metadata for this price configuration (optional)
	Extra map[string]interface{} `json:"extra,omitempty"`
	// CreatedAt indicates when this price configuration was created
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt indicates when this price configuration was last modified
	UpdatedAt time.Time `json:"updated_at"`
	// Currency contains the complete currency information for this price
	Currency Currency `json:"currency"`
}

// UpdatePaymentLink represents the data that can be updated for an existing payment link
// This DTO is used for payment link update requests, allowing partial updates of specific fields
type UpdatePaymentLink struct {
	// Title updates the display name for the payment link (optional)
	Title string `json:"title,omitempty" example:"Updated Invoice Payment"`
	// Description updates the payment link description (optional)
	Description string `json:"description,omitempty"`
	// Status updates the payment link status (e.g., ACTIVE, INACTIVE) (optional)
	Status constant.Status `json:"status,omitempty" example:"INACTIVE"`
	// ExpiresAt updates when this payment link expires (optional)
	ExpiresAt *time.Time `json:"expires_at,omitempty"  format:"date-time"`
	// MaxUsage updates the usage limit - 0 means unlimited (required)
	MaxUsage int64 `json:"max_usage"`
	// Items updates the products associated with this payment link (required)
	Items []PaymentLinkItemInput `json:"items"`
}

func (u UpdatePaymentLink) Validate() error {
	return validation.ValidateStruct(&u,
		validation.Field(&u.ExpiresAt,
			validation.When(!u.ExpiresAt.IsZero(),
				validation.By(func(value interface{}) error {
					expiresAt, ok := value.(time.Time)
					if !ok {
						return fmt.Errorf("expires_at must be a valid date")
					}

					if expiresAt.Before(time.Now()) {
						return fmt.Errorf("expires_at must be in the future")
					}

					return nil
				}),
			),
		),
		validation.Field(&u.MaxUsage,
			validation.When(u.MaxUsage > 0,
				validation.Min(int64(1)).Error("max_usage must be at least 1"),
			),
		),
		validation.Field(&u.Status,
			validation.When(string(u.Status) != "",
				validation.In(
					constant.StatusActive,
					constant.StatusInactive,
				).Error("invalid payment link status provided"),
			),
		),
		validation.Field(&u.ExpiresAt,
			validation.When(u.ExpiresAt != nil,
				validation.By(func(value interface{}) error {
					expiresAt, ok := value.(*time.Time)
					if !ok || expiresAt == nil {
						return nil
					}

					if expiresAt.Before(time.Now()) {
						return fmt.Errorf("expires_at must be in the future")
					}

					return nil
				},
				),
			),
		),
	)
}

// PaymentLinkCheckout represents the data submitted when a customer checks out via a payment link
// This DTO captures customer information and product selections for the checkout process
type PaymentLinkCheckout struct {
	// CustomerPhone is the customer's phone number for payment processing
	CustomerPhone string `json:"customer_phone,omitempty" example:"+251912345678"`
	// CustomerName is the customer's full name (optional)
	CustomerName string `json:"customer_name,omitempty" example:"John Doe"`
	// CustomerEmail is the customer's email address (optional)
	CustomerEmail string `json:"customer_email,omitempty" example:"john@example.com"`
	// Amount is the payment amount for fixed-amount payment links
	Amount decimal.Decimal `json:"amount,omitempty"`
	// SelectedItems contains customer product selections for product-based payment links
	SelectedItems []PaymentLinkSelectedItem `json:"selected_items,omitempty"`
	ReturnURL     string                    `json:"return_url,omitempty"`
}

// PaymentLinkSelectedItem represents a customer's product selection during checkout
type PaymentLinkSelectedItem struct {
	// ProductID identifies the product the customer is purchasing
	ProductID uuid.UUID `json:"product_id"`
	// Quantity is the customer's selected quantity
	Quantity int32 `json:"quantity"`
	// SelectedPriceID is the customer's selected price option for recurring products
	SelectedPriceID *uuid.UUID `json:"selected_price_id,omitempty"`
}

func (c PaymentLinkCheckout) Validate(
	hasPreBoundPhone bool,
	paymentLink *PaymentLink) error {
	isProductBased := paymentLink.IsProductBased == constant.StatusBoolYes
	hasFixedAmount := !isProductBased && paymentLink.TotalAmount.GreaterThan(decimal.Zero)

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
		// For product-based payment links, validate selected items are provided
		validation.Field(&c.SelectedItems,
			validation.When(isProductBased,
				validation.Required.Error("selected_items is required for product-based payment links"),
				validation.Length(1, 100).Error("at least one product must be selected"),
				validation.Each(validation.By(func(value interface{}) error {
					if item, ok := value.(PaymentLinkSelectedItem); ok {
						return item.Validate()
					}

					return fmt.Errorf("invalid selected item format")
				})),
			),
		),
		// For flexible amount payment links (not product-based and no fixed amount), require customer amount
		validation.Field(&c.Amount,
			validation.When(!hasFixedAmount,
				validation.By(func(value interface{}) error {
					amount, ok := value.(decimal.Decimal)
					if !ok || amount.LessThanOrEqual(decimal.Zero) {
						return fmt.Errorf("amount is required and must be greater than zero for flexible amount payment links")
					}

					return nil
				}),
			),
			validation.When(hasFixedAmount,
				validation.By(func(value interface{}) error {
					amount, ok := value.(decimal.Decimal)
					if !ok || !amount.Equal(decimal.Zero) && !amount.Equal(paymentLink.TotalAmount) {
						return fmt.Errorf("amount cannot be modified for fixed amount QR codes")
					}

					return nil
				}),
			),
		),
		validation.Field(&c.ReturnURL,
			validation.When(c.ReturnURL != "",
				validation.Required.Error("return url is required"),
				is.URL.Error("invalid return url provided"),
			),
		))
}

// Validate validates a PaymentLinkSelectedItem
func (s PaymentLinkSelectedItem) Validate() error {
	return validation.ValidateStruct(&s,
		validation.Field(&s.ProductID,
			validation.Required.Error("product_id is required"),
		),
		validation.Field(&s.Quantity,
			validation.Required.Error("quantity is required"),
			validation.Min(int32(1)).Error("quantity must be at least 1"),
		),
	)
}

func (p PaymentLinkItemInput) Validate() error {
	return validation.ValidateStruct(&p,
		validation.Field(&p.MinQuantity,
			validation.When(p.CustomerCanAdjust,
				validation.By(func(value interface{}) error {
					val, ok := value.(int64)
					if !ok {
						return fmt.Errorf("quantity is required")
					}

					if val < 1 {
						return validation.NewError("400", "min quantity must be greater than zero")
					}

					if val > p.Quantity {
						return fmt.Errorf("quantity cannot be less than min")
					}

					return nil
				})).Else(
				validation.By(func(value interface{}) error {
					val, ok := value.(int64)
					if !ok {
						return fmt.Errorf("quantity is required")
					}

					if val > 0 {
						return fmt.Errorf("min quantity can only be set if customer can adjust quantity")
					}

					return nil
				}),
			)),
		validation.Field(&p.MaxQuantity,
			validation.When(p.CustomerCanAdjust,
				validation.By(func(value interface{}) error {
					val, ok := value.(int64)
					if !ok {
						return fmt.Errorf("quantity is required")
					}

					if val < 1 {
						return validation.NewError("400", "max quantity must be greater than zero")
					}

					if p.Quantity > val {
						return fmt.Errorf("quantity cannot be greater than max")
					}

					return nil
				})).Else(
				validation.By(func(value interface{}) error {
					val, ok := value.(int64)
					if !ok {
						return fmt.Errorf("quantity is required")
					}

					if val > 0 {
						return fmt.Errorf("max quantity can only be set if customer can adjust quantity")
					}

					return nil
				}),
			)),
		validation.Field(&p.Quantity,
			validation.Required.Error("quantity is required"),
			validation.By(func(value interface{}) error {
				val, ok := value.(int64)
				if !ok {
					return fmt.Errorf("quantity is required")
				}

				if val < 1 {
					return fmt.Errorf("quantity can not be less than one")
				}

				return nil
			}),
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
		validation.Field(&c.CustomerPhone,
			validation.When(c.CustomerPhone != "",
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
		validation.Field(&c.MaxUsage,
			validation.When(c.MaxUsage > 0,
				validation.Min(int64(1)).Error("max_usage must be at least 1"),
			),
		),
		validation.Field(
			&c.TotalAmount, validation.When(
				len(c.Items) > 0,
				validation.By(func(value interface{}) error {
					v, ok := value.(decimal.Decimal)
					if !ok {
						return fmt.Errorf("invalid link amount")
					}

					if v.GreaterThan(decimal.Zero) {
						return fmt.Errorf("amount must not be set for product link")
					}

					return nil
				}),
			),
			validation.When(!c.TotalAmount.Equal(decimal.Zero),
				validation.By(func(value interface{}) error {
					amount, ok := value.(decimal.Decimal)
					if !ok {
						return nil
					}

					if amount.LessThan(decimal.Zero) {
						return fmt.Errorf("amount can not be less than zero")
					}

					return nil
				}),
			),
		),
	)
}

// PaymentLinkQRCode represents QR code data for a payment link
// This DTO is used to return generated QR code images to clients
type PaymentLinkQRCode struct {
	// ImageData contains the base64-encoded PNG image data of the QR code
	ImageData string `json:"image_data"`
	// Size is the QR code image size in pixels (e.g., 256 for 256x256)
	Size int `json:"size"`
}
