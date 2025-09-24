package dto

import (
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// EphemeralQRCode represents a temporary QR code that doesn't persist in database
type EphemeralQRCode struct {
	// ID is a unique identifier for this temporary QR code
	ID string `json:"id"`
	// MerchantID is the ID of the merchant generating this QR code
	MerchantID uuid.UUID `json:"merchant_id"`
	// WalletID is the wallet that will receive payments
	WalletID uuid.UUID `json:"wallet_id"`
	// Amount is the optional fixed amount (nil for customer-entered amounts)
	Amount decimal.Decimal `json:"amount,omitempty"`
	// Description for the payment
	Description string `json:"description,omitempty"`
	// ImageData contains the base64-encoded QR code image
	ImageData string `json:"image_data"`
	// IsUsed indicates if this QR code has been used for payment
	IsUsed bool `json:"is_used"`
	// PaymentChannels available for this QR code
	PaymentChannels []PaymentMethod `json:"payment_channels,omitempty"`
}

// CreateEphemeralQRRequest represents the request to create a temporary QR code
type CreateEphemeralQRRequest struct {
	// Amount is optional - if provided, QR code has fixed amount
	// If nil/omitted, customer can enter any amount
	Amount decimal.Decimal `json:"amount,omitempty"`
	// Description for the payment (optional)
	Description string `json:"description,omitempty"`
	// WalletID to receive payments (optional - uses primary wallet if not specified)
	WalletID uuid.UUID `json:"wallet_id,omitempty"`
	// PaymentChannels to allow for this QR code (optional - uses wallet's channels if not specified)
	PaymentChannels []uuid.UUID `json:"payment_channels,omitempty"`
	// Size of the QR code image (optional, default: 256)
	Size int `json:"size,omitempty"`
}

// EphemeralQRPaymentRequest represents a payment request for temporary QR code
type EphemeralQRPaymentRequest struct {
	// QRCodeID is the ID of the ephemeral QR code
	QRCodeID string `json:"qr_code_id"`
	// PhoneNumber of the customer making the payment
	PhoneNumber string `json:"phone_number"`
	// FullName of the customer (optional)
	FullName string `json:"full_name,omitempty"`
	// Email of the customer (optional)
	Email string `json:"email,omitempty"`
	// Amount for dynamic QR codes (required if QR doesn't have fixed amount)
	Amount decimal.Decimal `json:"amount,omitempty"`
	// PaymentMethodID to use for the payment (optional - customer can choose)
	PaymentMethodID uuid.UUID `json:"payment_method_id,omitempty"`
	ReturnURL       string    `json:"return_url,omitempty"`
}

// EphemeralQRScanResponse represents the response when scanning an ephemeral QR code
type EphemeralQRScanResponse struct {
	// QRCode information
	QRCode EphemeralQRCode `json:"qr_code"`
	// Merchant information
	Merchant Merchant `json:"merchant"`
	// PaymentMethods available for this QR code
	PaymentMethods []PaymentMethod `json:"payment_methods"`
	// IsFixedAmount indicates if this QR has a fixed amount
	IsFixedAmount bool `json:"is_fixed_amount"`
	// RequiredAmount is the amount if fixed, otherwise customer can enter any amount
	RequiredAmount decimal.Decimal `json:"required_amount,omitempty"`
}

// CustomerInfo represents basic customer information for QR code updates
type CustomerInfo struct {
	PhoneNumber string `json:"phone_number,omitempty"`
	FullName    string `json:"full_name,omitempty"`
	Email       string `json:"email,omitempty"`
}

// EphemeralQRCacheData represents the data stored in cache for ephemeral QR codes
type EphemeralQRCacheData struct {
	EphemeralQRCode
	// MerchantInfo cached merchant information
	MerchantInfo Merchant `json:"merchant_info"`
	// WalletInfo cached wallet information
	WalletInfo Wallet `json:"wallet_info"`
	// PaymentChannelIDs for validation
	PaymentChannelIDs []uuid.UUID `json:"payment_channel_ids"` //nolint:tagliatelle
}

// Validate validates the CreateEphemeralQRRequest
func (c CreateEphemeralQRRequest) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Amount,
			validation.When(!c.Amount.Equal(decimal.Zero),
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
		validation.Field(&c.Description,
			validation.Length(0, 200).Error("description must not exceed 200 characters"),
		),
		validation.Field(&c.Size,
			validation.When(c.Size > 0,
				validation.Min(64).Error("size must be at least 64 pixels"),
				validation.Max(1024).Error("size must not exceed 1024 pixels"),
			),
		),
	)
}

// Validate validates the EphemeralQRPaymentRequest
func (e EphemeralQRPaymentRequest) Validate(qrCode *EphemeralQRCode) error {
	return validation.ValidateStruct(&e,
		validation.Field(&e.PhoneNumber,
			validation.Required.Error("phone number is required"),
			validation.By(ValidatePhone),
		),
		validation.Field(&e.Amount,
			validation.When(qrCode != nil && !e.IsFixedAmount(qrCode),
				validation.Required.Error("amount is required for dynamic QR codes"),
				validation.By(func(value interface{}) error {
					amount, ok := value.(decimal.Decimal)
					if !ok {
						return fmt.Errorf("amount is required")
					}

					if amount.LessThanOrEqual(decimal.Zero) {
						return fmt.Errorf("amount must be greater than zero")
					}

					return nil
				}),
			),
			validation.When(qrCode != nil && e.IsFixedAmount(qrCode),
				validation.By(func(value interface{}) error {
					// For fixed amount QR codes, the amount should match or be nil
					amount, ok := value.(decimal.Decimal)
					if ok && !amount.Equal(decimal.Zero) && !amount.Equal(qrCode.Amount) {
						return fmt.Errorf("amount cannot be modified for fixed amount QR codes")
					}

					return nil
				}),
			),
		),
		validation.Field(&e.ReturnURL,
			validation.When(e.ReturnURL != "",
				validation.Required.Error("return url is required"),
				is.URL.Error("invalid return url provided"),
			),
		),
	)
}

// IsFixedAmount returns true if the QR code has a fixed amount
func (e EphemeralQRPaymentRequest) IsFixedAmount(qrCode *EphemeralQRCode) bool {
	return qrCode.Amount.GreaterThan(decimal.Zero)
}

// IsFixedAmount returns true if this QR code has a fixed amount
func (e EphemeralQRCode) IsFixedAmount() bool {
	return e.Amount.GreaterThan(decimal.Zero)
}
