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

type PaymentLinkDetail struct {
	PaymentLink           PaymentLink     `json:"payment_link"`
	AllowedPaymentMethods []PaymentMethod `json:"allowed_payment_methods,omitempty"`
}

type PaymentLink struct {
	ID uuid.UUID `json:"id,omitempty"`

	MerchantID uuid.UUID `json:"merchant_id,omitempty"`

	Title string `json:"title,omitempty"`

	Description string `json:"description,omitempty"`

	CurrencyID uuid.UUID `json:"currency_id,omitempty"`
	// Pre-bound customer phone number (optional)
	CustomerPhone string `json:"customer_phone,omitempty"`
	// Pre-bound customer name (optional)
	CustomerName string `json:"customer_name,omitempty" `
	// Pre-bound customer email (optional)
	CustomerEmail string `json:"customer_email,omitempty"`
	LinkURL       string `json:"link_url,omitempty"`
	// code for the link (for easier sharing)
	Code string `json:"code,omitempty"`

	ExpiresAt *time.Time `json:"expires_at,omitempty"`

	Status constant.Status `json:"status,omitempty"`

	MaxUsage int64 `json:"max_usage,omitempty"`

	PaymentMethodList []uuid.UUID `json:"payment_method_list,omitempty"`

	Merchant Merchant `json:"merchant,omitempty"`

	Wallet Wallet `json:"wallet,omitempty"`

	IsProductBased constant.StatusBool    `json:"is_product_based"`
	Items          []PaymentLinkItemInput `json:"items"`
	TotalAmount    decimal.Decimal        `json:"total_amount,omitempty"`
	CreatedAt      time.Time              `json:"created_at,omitempty" example:"2023-09-11T14:30:00Z" format:"date-time"`
	UpdatedAt      time.Time              `json:"updated_at,omitempty" example:"2023-09-12T10:15:00Z" format:"date-time"`
}

type CreatePaymentLink struct {
	MerchantID     uuid.UUID           `json:"merchant_id"`
	LinkURL        string              `json:"link_url"`
	Code           string              `json:"code"`
	Title          string              `json:"title"`
	IsProductBased constant.StatusBool `json:"is_product_based"`
	Description    string              `json:"description,omitempty"`
	CurrencyID     uuid.UUID           `json:"currency_id,omitempty"`
	// Pre-bind customer phone number (optional)
	CustomerPhone string `json:"customer_phone,omitempty"`
	// Pre-bound customer name (optional)
	CustomerName string `json:"customer_name,omitempty"`
	// Pre-bound customer email (optional)
	CustomerEmail     string      `json:"customer_email,omitempty"`
	PaymentMethodList []uuid.UUID `json:"payment_method_list,omitempty"`
	// CallBackURL URL for payment notifications
	CallBackURL string `json:"call_back_url,omitempty"`
	// Return URL after payment completion
	ReturnURL string `json:"return_url,omitempty"`
	// Wallet ID for the payment
	WalletID    uuid.UUID              `json:"wallet_id,omitempty"`
	ExpiresAt   *time.Time             `json:"expires_at"`
	Items       []PaymentLinkItemInput `json:"items,omitempty"`
	MaxUsage    int64                  `json:"max_usage"`
	TotalAmount decimal.Decimal        `json:"total_amount"`
}

type CreatePaymentLinkInput struct {
	Title       string    `json:"title"`
	Description string    `json:"description,omitempty"`
	CurrencyID  uuid.UUID `json:"currency_id,omitempty"`
	// Pre-bind customer phone number (optional)
	CustomerPhone string `json:"customer_phone,omitempty"`
	// Pre-bound customer name (optional)
	CustomerName string `json:"customer_name,omitempty"`
	// Pre-bound customer email (optional)
	CustomerEmail     string      `json:"customer_email,omitempty"`
	PaymentMethodList []uuid.UUID `json:"payment_method_list,omitempty"`
	// CallBackURL URL for payment notifications
	CallBackURL string `json:"call_back_url,omitempty"`
	// Return URL after payment completion
	ReturnURL string `json:"return_url,omitempty"`
	// Wallet ID for the payment
	WalletID    uuid.UUID              `json:"wallet_id,omitempty"`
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

type UpdatePaymentLink struct {
	Title       string                 `json:"title,omitempty" example:"Updated Invoice Payment"`
	Description string                 `json:"description,omitempty"`
	Status      constant.Status        `json:"status,omitempty" example:"INACTIVE"`
	ExpiresAt   time.Time              `json:"expires_at,omitempty"  format:"date-time"`
	MaxUsage    int64                  `json:"max_usage"`
	Items       []PaymentLinkItemInput `json:"items"`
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
	)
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
	)
}
