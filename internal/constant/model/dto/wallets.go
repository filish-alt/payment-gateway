package dto

import (
	"fmt"
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CreateWalletsParams struct {
	// Name is the name of the wallet.
	Name string `json:"name"`
	// Description provides additional details about the wallet.
	Description string `json:"description"`
	// PaymentChannels is a list of UUIDs representing the payment channels associated with the wallet.
	PaymentChannels []uuid.UUID `json:"payment_channels"`
}

func (w CreateWalletsParams) Validate(pm []PaymentMethod) error {
	return validation.ValidateStruct(&w,
		validation.Field(&w.Name, validation.Required.Error("name is required")),
		validation.Field(&w.Description, validation.Required.Error("description is required")),
		validation.Field(&w.PaymentChannels, validation.By(func(value interface{}) error {
			v, ok := value.([]uuid.UUID)
			if !ok {
				return fmt.Errorf("invalid payment channels list")
			}

			if v != nil {
				if !VerifyPaymentMethod(pm, v) {
					return fmt.Errorf("invalid payment channel")
				}
			}

			return nil
		})),
	)
}

// Wallet represents the structure for a wallet's details.
// It includes fields for the wallet's ID, merchant ID, name, description, type, wallet ID, status, and timestamps.
type Wallet struct {
	// ID is the unique identifier for the wallet.
	ID uuid.UUID `json:"id,omitempty"`
	// Merchant identifies the merchant associated with the wallet
	Merchant *Merchant `json:"merchant,omitempty"`
	// MerchantID is the unique identifier for the merchant associated with the wallet.
	MerchantID uuid.UUID `json:"merchant_id,omitempty"`
	// Name is the name of the wallet.
	Name string `json:"name,omitempty"`
	// Description provides additional details about the wallet.
	Description string `json:"description,omitempty"`
	// Type specifies the type of the wallet.
	// Types of the wallet
	// * MAIN
	// * GIG
	Type constant.WalletType `json:"type,omitempty"`
	// WalletID is the unique identifier for the wallet.
	WalletID string `json:"wallet_id,omitempty"`
	// Status indicates the current status of the wallet.
	// Status of the wallet
	// * ACTIVE
	// * INACTIVE
	Status constant.Status `json:"status,omitempty"`
	// CreatedAt is the timestamp when the wallet was created.
	CreatedAt time.Time `json:"created_at,omitempty"`
	// UpdatedAt is the timestamp when the wallet was last updated.
	UpdatedAt time.Time `json:"updated_at,omitempty"`
	// PaymentChannels is a list of payment methods associated with the wallet.
	PaymentChannels []PaymentMethod `json:"payment_channels,omitempty"`
	// AccountDetail is the financial information of the wallet.
	AccountDetail *AccountDetail `json:"account_detail,omitempty"`
	// QRCode represents the qr_code of the wallet.
	QRCodes []QrCode `json:"qr_codes,omitempty"`
}

// UpdateWallet represents the structure for updating a wallet's details.
// It includes fields for the wallet's name, description, type, status, and associated payment channels.
type UpdateWallet struct {
	// Name is the name of the wallet.
	Name string `json:"name"`
	// Description provides additional details about the wallet.
	Description string `json:"description"`
	// Status indicates the current status of the wallet.
	// Status of the wallet
	// * ACTIVE
	// * INACTIVE
	Status constant.Status `json:"status"`
	// PaymentChannels is a list of UUIDs representing the payment channels associated with the wallet.
	PaymentChannels []uuid.UUID `json:"payment_channels"`
}

func (u *UpdateWallet) Validate(pm []PaymentMethod) error {
	return validation.ValidateStruct(u,
		validation.Field(&u.Status, validation.When(u.Status != constant.Status(""),
			validation.In(
				constant.StatusActive, constant.StatusInactive,
			).Error(
				fmt.Sprintf("status is invalid,it must be either %v or %v",
					constant.StatusActive,
					constant.StatusInactive,
				),
			),
		)),
		validation.Field(&u.PaymentChannels,
			validation.When(
				len(u.PaymentChannels) != 0, validation.By(func(value interface{}) error {
					v, ok := value.([]uuid.UUID)
					if !ok {
						return fmt.Errorf("invalid payment channels list")
					}

					if v != nil {
						if !VerifyPaymentMethod(pm, v) {
							return fmt.Errorf("invalid payment channel")
						}
					}

					return nil
				}))),
	)
}

// QrCode represents a QR code associated with a wallet.
// It contains details about the QR code, such as its ID, amount, type, status, and associated wallet information.
type QrCode struct {
	// ID is the unique identifier of the QR code.
	ID uuid.UUID `json:"id,omitempty"`
	// Amount represents the monetary value associated with the QR code.
	Amount decimal.Decimal `json:"amount,omitempty"`
	// Type specifies the type of the QR code.
	// Possible values:
	// * DYNAMIC: The QR code is dynamically generated and may change.
	// * STATIC: The QR code is static and does not change.
	Type constant.QrCodeType `json:"type,omitempty"`
	// Status indicates the current status of the QR code.
	// Possible values:
	// * ACTIVE: The QR code is active and can be used.
	// * INACTIVE: The QR code is inactive and cannot be used.
	Status constant.Status `json:"status,omitempty"`
	// WalletID is the unique identifier of the wallet associated with the QR code.
	WalletID uuid.UUID `json:"wallet_id,omitempty"`
	// Wallet contains additional details about the wallet associated with the QR code.
	Wallet *Wallet `json:"wallet,omitempty"`
	// CreatedAt is the timestamp when the QR code was created.
	CreatedAt time.Time `json:"created_at,omitempty"`
	// UpdatedAt is the timestamp when the QR code was last updated.
	UpdatedAt time.Time `json:"updated_at,omitempty"`
	// ImageData contains the base64-encoded image data of the QR code.
	ImageData string `json:"image_data,omitempty"`
	// ExpiresAt is the timestamp when the QR code will expire.
	ExpiresAt time.Time `json:"expires_at,omitempty"`
	// PaymentChannels is a list of payment methods for this QR code
	PaymentChannels []PaymentMethod `json:"payment_channels,omitempty"`
	// Products is a list of products this QR code can be used for
	Products []Product `json:"products,omitempty"`
	// Name is an optional name/description for the QR code
	Name string `json:"name,omitempty"`
	// Description provides additional details about the QR code
	Description string `json:"description,omitempty"`
}

type CreateQrCode struct {
	// Amount represents the monetary value associated with the QR code.
	Amount decimal.Decimal `json:"amount,omitempty"`
	// Type specifies the type of the wallet.
	// Types of the wallet
	// * DYNAMIC
	// * STATIC
	Type constant.QrCodeType `json:"type,omitempty"`
	// ExpiresAt is the timestamp when the QR code will expire.
	ExpiresAt time.Time `json:"expires_at,omitempty"`
	// WalletID is the optional wallet ID to link the QR code to
	// If not provided, will use the merchant's main wallet
	WalletID *uuid.UUID `json:"wallet_id,omitempty"`
	// PaymentChannels is a list of payment methods for this QR code
	// If not provided, will use the wallet's payment methods
	PaymentChannels []uuid.UUID `json:"payment_channels,omitempty"`
	// ProductIDs is a list of products this QR code can be used for
	ProductIDs []uuid.UUID `json:"product_ids,omitempty"` //nolint:tagliatelle
	// Name is an optional name/description for the QR code
	Name string `json:"name,omitempty"`
	// Description provides additional details about the QR code
	Description string `json:"description,omitempty"`
}

func (c CreateQrCode) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Amount,
			validation.When(
				c.Type == constant.QrCodeTypeStatic, validation.By(
					ValidateDecimalMin(
						decimal.NewFromInt(1),
						fmt.Sprintf("amount must be greater than or equal to %v", 1),
					),
				),
			),
			validation.When(
				c.Type == constant.QrCodeTypeDynamic, validation.By(func(value interface{}) error {
					val, ok := value.(decimal.Decimal)
					if !ok {
						return fmt.Errorf("value must be a Decimal type: %T", value)
					}

					if !val.Equal(decimal.Zero) {
						return validation.NewError("400", "amount should be zero for dynamic QR codes")
					}

					return nil
				})),
		),
		validation.Field(&c.Type,
			validation.Required.Error("qr code type is required"),
			validation.In(
				constant.QrCodeTypeDynamic, constant.QrCodeTypeStatic,
			).Error(
				fmt.Sprintf("invalid qr code type,it must be either %v or %v",
					constant.QrCodeTypeDynamic, constant.QrCodeTypeStatic,
				),
			),
		),
		validation.Field(&c.ExpiresAt, validation.When(!c.ExpiresAt.IsZero(), validation.By(ValidateAfterCurrentTime))),
	)
}

// UpdateQrCode represents the structure for updating QR code details.
// It includes fields that can be modified after QR code creation.
type UpdateQrCode struct {
	// Amount represents the monetary value associated with the QR code.
	// For STATIC QR codes, this updates the fixed amount.
	// For DYNAMIC QR codes, this should remain zero.
	Amount decimal.Decimal `json:"amount,omitempty"`
	// Status indicates the current status of the QR code.
	// Possible values:
	// * ACTIVE: The QR code is active and can be used.
	// * INACTIVE: The QR code is inactive and cannot be used.
	Status constant.Status `json:"status,omitempty"`
	// ExpiresAt is the timestamp when the QR code will expire.
	ExpiresAt *time.Time `json:"expires_at,omitempty"`
	// PaymentChannels is a list of payment methods for this QR code
	// If provided, replaces the existing payment channels
	PaymentChannels []uuid.UUID `json:"payment_channels,omitempty"`
	// ProductIDs is a list of products this QR code can be used for
	// If provided, replaces the existing product associations
	ProductIDs []uuid.UUID `json:"product_ids,omitempty"` //nolint:tagliatelle
	// Name is an optional name/description for the QR code
	Name string `json:"name,omitempty"`
	// Description provides additional details about the QR code
	Description string `json:"description,omitempty"`
}

// Validate validates the update QR code request
func (u UpdateQrCode) Validate(currentQR *QrCode) error {
	return validation.ValidateStruct(&u,
		validation.Field(&u.Amount,
			validation.When(
				!u.Amount.Equal(decimal.Zero) && currentQR.Type == constant.QrCodeTypeStatic,
				validation.By(
					ValidateDecimalMin(
						decimal.NewFromInt(1),
						fmt.Sprintf("amount must be greater than or equal to %v", 1),
					),
				),
			),
			validation.When(
				!u.Amount.Equal(decimal.Zero) && currentQR.Type == constant.QrCodeTypeDynamic,
				validation.By(func(value interface{}) error {
					val, ok := value.(*decimal.Decimal)
					if !ok {
						return fmt.Errorf("value must be a Decimal pointer type: %T", value)
					}

					if val != nil && !val.Equal(decimal.Zero) {
						return validation.NewError("400", "amount should be zero for dynamic QR codes")
					}

					return nil
				}),
			),
		),
		validation.Field(&u.Status,
			validation.When(
				u.Status != constant.Status(""),
				validation.In(constant.StatusActive, constant.StatusInactive).Error(
					fmt.Sprintf("status must be either %v or %v",
						constant.StatusActive, constant.StatusInactive),
				),
			),
		),
		validation.Field(&u.ExpiresAt,
			validation.When(
				u.ExpiresAt != nil && !u.ExpiresAt.IsZero(),
				validation.By(func(value interface{}) error {
					val, ok := value.(*time.Time)
					if !ok {
						return fmt.Errorf("value must be a time type: %T", value)
					}

					if !val.After(time.Now()) {
						return validation.NewError("400", "expires_at must be after current time")
					}

					return nil
				}),
			),
		),
	)
}

type QRPayment struct {
	Amount      decimal.Decimal `json:"amount,omitempty"`
	PhoneNumber string          `json:"phone_number,omitempty"`
	Reason      string          `json:"reason,omitempty"`
	FullName    string          `json:"full_name,omitempty"`
	Email       string          `json:"email,omitempty"`
}

func (q QRPayment) Validate(qr *QrCode) error {
	return validation.ValidateStruct(&q,
		validation.Field(&q.PhoneNumber,
			validation.Required.Error("phone number is required"),
			validation.By(ValidatePhone)),
		validation.Field(&q.Amount, validation.When(
			qr.Type == constant.QrCodeTypeDynamic, validation.By(
				ValidateDecimalMin(
					decimal.NewFromInt(1),
					fmt.Sprintf("amount must be greater than or equal to %v", 1),
				),
			),
		),
			validation.When(
				qr.Type == constant.QrCodeTypeStatic, validation.By(func(value interface{}) error {
					val, ok := value.(decimal.Decimal)
					if !ok {
						return fmt.Errorf("value must be a Decimal type: %T", value)
					}

					// For static QR codes, amount in the payment request should be zero
					// because the amount is already defined in the QR code itself
					if !val.Equal(decimal.Zero) {
						return validation.NewError("400", "amount should be zero for static QR codes as the amount is predefined")
					}

					return nil
				})),
		),
	)
}

// WalletTransfer represents a transfer request between merchant wallets
// WalletTransfer represents the details of a wallet-to-wallet transfer between merchants.
// It includes information about the sender and receiver merchant IDs, the amount and type of transfer,
// a reference description, unique identifiers, status, timestamps,
// the actual transferred amount (for percentage-based transfers),
// and the associated transaction ID.
type WalletTransfer struct {
	// FromMerchantID is the merchant ID of the sender
	FromMerchantID uuid.UUID `json:"from_merchant_id,omitempty"`
	// ToMerchantID is the merchant ID of the receiver
	ToMerchantID uuid.UUID `json:"to_merchant_id,omitempty"`
	// Amount is the transfer amount (can be flat amount or percentage)
	Amount decimal.Decimal `json:"amount,omitempty"`
	// AmountType specifies whether the amount is "FLAT" or "PERCENT"
	AmountType constant.AmountType `json:"amount_type,omitempty"`
	// Description is a description for the transfer
	Description string `json:"description,omitempty"`
	// ID is the unique identifier for the transfer
	ID uuid.UUID `json:"id,omitempty"`
	// Status indicates the current status of the transfer
	Status constant.Status `json:"status,omitempty"`
	// CreatedAt is the timestamp when the transfer was created
	CreatedAt time.Time `json:"created_at,omitempty"`
	// UpdatedAt is the timestamp when the transfer was last updated
	UpdatedAt time.Time `json:"updated_at,omitempty"`
	// ActualTransferAmount is the calculated amount that was transferred (for percentage types)
	ActualTransferAmount decimal.Decimal `json:"actual_transfer_amount,omitempty"`
	// TransactionID represents the unique identifier of the transaction associated with the wallet.
	TransactionID uuid.UUID `json:"transaction_id,omitempty"`
	// ReferenceKey represents a unique reference identifier associated with the wallet transaction or operation.
	ReferenceKey string `json:"reference_key,omitempty"`
}

// CreateWalletTransfer represents the request structure for creating a wallet transfer
type CreateWalletTransfer struct {
	// ToMerchantID is the merchant ID of the receiver
	ToMerchantID uuid.UUID `json:"to_merchant_id,omitempty"`
	// Amount is the transfer amount (can be flat amount or percentage)
	// Optional - if not provided, will use partner configuration defaults
	Amount decimal.Decimal `json:"amount,omitempty"`
	// AmountType specifies whether the amount is "FLAT" or "PERCENT"
	// Optional - if not provided, will use partner configuration defaults
	AmountType constant.AmountType `json:"amount_type,omitempty"`
	// Description is a description for the transfer
	Description string `json:"description,omitempty"`
	// PaymentIntentID is the payment detail associated with the request
	PaymentIntentID uuid.UUID `json:"payment_intent_id,omitempty"`
	// ReferenceKey represents a unique reference identifier associated with the wallet transaction or operation.
	ReferenceKey string `json:"reference_key,omitempty"`
}

// Validate validates the wallet transfer request
// ValidateDecimalMax validates that a decimal value does not exceed a maximum value
func ValidateDecimalMax(maxValue decimal.Decimal, message string) validation.RuleFunc {
	return func(value interface{}) error {
		val, ok := value.(decimal.Decimal)
		if !ok {
			return fmt.Errorf("value must be a Decimal type: %T", value)
		}

		if val.GreaterThan(maxValue) {
			return validation.NewError("400", message)
		}

		return nil
	}
}

func (w CreateWalletTransfer) Validate() error {
	return validation.ValidateStruct(&w,
		validation.Field(&w.ToMerchantID,
			validation.Required.Error("to_merchant_id is required"),
			validation.By(func(value interface{}) error {
				id, ok := value.(uuid.UUID)
				if !ok {
					return fmt.Errorf("invalid merchant ID format")
				}

				if id == uuid.Nil {
					return fmt.Errorf("merchant ID cannot be empty")
				}

				return nil
			})),
		validation.Field(&w.PaymentIntentID,
			validation.Required.Error("payment_intent_id is required"),
			validation.By(func(value interface{}) error {
				id, ok := value.(uuid.UUID)
				if !ok {
					return fmt.Errorf("invalid payment intent ID format")
				}

				if id == uuid.Nil {
					return fmt.Errorf("payment intent ID cannot be empty")
				}

				return nil
			})),
		validation.Field(&w.Amount,
			validation.When(!w.Amount.IsZero(),
				validation.By(ValidateDecimalMin(
					decimal.NewFromFloat(1),
					fmt.Sprintf("amount must be greater than or equal to %v", 1),
				))),
			validation.When(w.AmountType == constant.AmountTypePercentage,
				validation.By(ValidateDecimalMax(
					decimal.NewFromInt(100),
					"percentage amount cannot exceed 100",
				))),
		),
		validation.Field(&w.AmountType,
			validation.When(!w.Amount.IsZero(),
				validation.In(constant.AmountTypeFlat, constant.AmountTypePercentage).Error(
					"amount type must be either FLAT or PERCENT")),
		),
		validation.Field(&w.ReferenceKey, validation.Required.Error("reference key is required")),
	)
}

type CreateQRPaymentToken struct {
	QrCodeID  uuid.UUID
	TokenHash string
	Jti       string
	ExpiresAt time.Time
}

type QrPaymentToken struct {
	ID        uuid.UUID
	QrCodeID  uuid.UUID
	TokenHash string
	Jti       string
	ExpiresAt time.Time
	UsedAt    time.Time
	IsUsed    bool
	CreatedAt time.Time
	UpdatedAt time.Time
}
