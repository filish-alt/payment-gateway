package dto

import (
	"fmt"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/shopspring/decimal"
)

// UserEphemeralQRRequest represents the request to create a temporary P2P QR code by a user
type UserEphemeralQRRequest struct {
	// Amount is optional - if provided, QR code has fixed amount
	// If nil/omitted, payer can enter any amount
	Amount decimal.Decimal `json:"amount,omitempty"`
	// Description for the payment (optional)
	Description string `json:"description,omitempty"`
	// Size of the QR code image (optional, default: 256)
	Size int `json:"size,omitempty"`
	// ExpiresInMinutes - how long this QR code should remain valid (optional, default: 15 minutes)
	ExpiresInMinutes int `json:"expires_in_minutes,omitempty"`
}

// UserEphemeralQRCode represents a temporary P2P QR code created by a user
type UserEphemeralQRCode struct {
	// ID is a unique identifier for this temporary QR code
	ID string `json:"id"`
	// Amount is the optional fixed amount (nil for payer-entered amounts)
	Amount decimal.Decimal `json:"amount,omitempty"`
	// Description for the payment
	Description string `json:"description,omitempty"`
	// ImageData contains the base64-encoded QR code image
	ImageData string `json:"image_data"`
	// IsUsed indicates if this QR code has been used for payment
	IsUsed bool `json:"is_used"`
	// CreatedAt timestamp when the QR code was created
	CreatedAt time.Time `json:"created_at"`
	// ExpiresAt timestamp when the QR code will expire
	ExpiresAt time.Time `json:"expires_at"`
}

// UserEphemeralQRPaymentRequest represents a payment request for user P2P QR code
type UserEphemeralQRPaymentRequest struct {
	// QRCodeID is the ID of the user ephemeral QR code
	QRCodeID string `json:"qr_code_id"`
	// PayerPhoneNumber of the user making the payment
	PayerPhoneNumber string `json:"payer_phone_number"`
	// PayerFullName of the payer (optional)
	PayerFullName string `json:"payer_full_name,omitempty"`
	// Amount for dynamic QR codes (required if QR doesn't have fixed amount)
	Amount decimal.Decimal `json:"amount,omitempty"`
	// Description override (optional - uses QR description if not provided)
	Description string `json:"description,omitempty"`
	// ReturnURL is the URL to redirect the payer after payment (optional)
	ReturnURL string `json:"return_url,omitempty"`
}

// UserEphemeralQRScanResponse represents the response when scanning a user ephemeral QR code
type UserEphemeralQRScanResponse struct {
	// QRCode information
	QRCode UserEphemeralQRCode `json:"qr_code"`
	// Receiver information (basic user info)
	Receiver UserBasicInfo `json:"receiver"`
	// IsFixedAmount indicates if this QR has a fixed amount
	IsFixedAmount bool `json:"is_fixed_amount"`
	// RequiredAmount is the amount if fixed, otherwise payer can enter any amount
	RequiredAmount decimal.Decimal `json:"required_amount,omitempty"`
}

// UserBasicInfo represents basic user information for QR code display
type UserBasicInfo struct {
	PhoneNumber string `json:"phone_number"`
	FullName    string `json:"full_name,omitempty"`
	UserID      string `json:"user_id,omitempty"`
}

// UserEphemeralQRCacheData represents the data stored in cache for user ephemeral QR codes
type UserEphemeralQRCacheData struct {
	UserEphemeralQRCode
	// ReceiverInfo cached receiver user information
	ReceiverInfo UserBasicInfo `json:"receiver_info"`
}

// Validate validates the UserEphemeralQRRequest
func (u UserEphemeralQRRequest) Validate() error {
	return validation.ValidateStruct(&u,
		validation.Field(&u.Amount,
			validation.When(!u.Amount.Equal(decimal.Zero),
				validation.By(func(value interface{}) error {
					amount, ok := value.(decimal.Decimal)
					if !ok {
						return nil
					}

					if amount.LessThan(decimal.Zero) {
						return fmt.Errorf("amount cannot be less than zero")
					}

					// Add minimum amount validation for P2P transfers
					minAmount := decimal.NewFromFloat(1.0) // 1 ETB minimum
					if amount.LessThan(minAmount) {
						return fmt.Errorf("minimum amount for P2P transfer is %v ETB", minAmount)
					}

					return nil
				}),
			),
		),
		validation.Field(&u.Description,
			validation.Length(0, 200).Error("description must not exceed 200 characters"),
		),
		validation.Field(&u.Size,
			validation.When(u.Size > 0,
				validation.Min(64).Error("size must be at least 64 pixels"),
				validation.Max(1024).Error("size must not exceed 1024 pixels"),
			),
		),
		validation.Field(&u.ExpiresInMinutes,
			validation.When(u.ExpiresInMinutes > 0,
				validation.Min(1).Error("expiry must be at least 1 minute"),
				validation.Max(1440).Error("expiry must not exceed 24 hours (1440 minutes)"),
			),
		),
	)
}

// Validate validates the UserEphemeralQRPaymentRequest
func (u UserEphemeralQRPaymentRequest) Validate(qrCode *UserEphemeralQRCode) error {
	return validation.ValidateStruct(&u,
		validation.Field(&u.PayerPhoneNumber,
			validation.Required.Error("payer phone number is required"),
			validation.By(ValidatePhone),
		),
		validation.Field(&u.Amount,
			validation.When(qrCode != nil && !u.IsFixedAmount(qrCode),
				validation.Required.Error("amount is required for dynamic QR codes"),
				validation.By(func(value interface{}) error {
					amount, ok := value.(decimal.Decimal)
					if !ok {
						return fmt.Errorf("amount is required")
					}

					if amount.LessThanOrEqual(decimal.Zero) {
						return fmt.Errorf("amount must be greater than zero")
					}

					// Add minimum amount validation
					minAmount := decimal.NewFromFloat(1.0) // 1 ETB minimum
					if amount.LessThan(minAmount) {
						return fmt.Errorf("minimum amount for P2P transfer is %v ETB", minAmount)
					}

					return nil
				}),
			),
			validation.When(qrCode != nil && u.IsFixedAmount(qrCode),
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
		validation.Field(&u.Description,
			validation.Length(0, 200).Error("description must not exceed 200 characters"),
		),
	)
}

// IsFixedAmount returns true if the QR code has a fixed amount
func (u UserEphemeralQRPaymentRequest) IsFixedAmount(qrCode *UserEphemeralQRCode) bool {
	return qrCode.Amount.GreaterThan(decimal.Zero)
}

// IsFixedAmount returns true if this QR code has a fixed amount
func (u UserEphemeralQRCode) IsFixedAmount() bool {
	return u.Amount.GreaterThan(decimal.Zero)
}

// GetDefaultExpiryMinutes returns the default expiry time in minutes
func GetDefaultExpiryMinutes() int {
	return 15 // 15 minutes default
}
