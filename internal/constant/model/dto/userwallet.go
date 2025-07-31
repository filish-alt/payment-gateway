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

type Deposit struct {
	// ID is the unique identifier for the deposit transaction.
	ID uuid.UUID `json:"id,omitempty"`
	// ProviderID is the identifier from external payment processors.
	ProviderID string `json:"provider_id,omitempty"`
	// PaymentMethodID is the identifier for the payment method used in the deposit.
	PaymentMethodID uuid.UUID `json:"payment_method_id,omitempty"`
	// UserID is the SSO identifier of the user who initiated the deposit.
	UserID string `json:"user_id,omitempty"`
	// Amount is the total value of the deposit in decimal format.
	Amount decimal.Decimal `json:"amount,omitempty"`
	// CurrencyID is the UUID representing the currency in which the deposit is made.
	CurrencyID uuid.UUID `json:"currency_id,omitempty"`
	// Status indicates the current state of the deposit transaction.
	Status constant.Status `json:"status,omitempty"`
	// PaymentReason indicates the reason for the deposit (e.g., WALLET_TOPUP).
	PaymentReason constant.PaymentReason `json:"payment_reason,omitempty"`
	// ReasonFailed is an optional description of why the deposit failed, if applicable.
	ReasonFailed string `json:"reason_failed,omitempty"`
	// Extra contains any additional metadata or custom data related to the deposit.
	Extra map[string]interface{} `json:"extra,omitempty"`
	// ReturnURL is the URL to redirect the user after completing the deposit.
	ReturnURL string `json:"return_url,omitempty"`
	// TopayURL is the URL for the user to complete the payment.
	TopayURL string `json:"topay_url,omitempty"`
	// Currency contains details about the currency used for the deposit.
	Currency Currency `json:"currency,omitempty"`
	// CreatedAt is the timestamp when the deposit was created.
	CreatedAt time.Time `json:"created_at,omitempty"`
	// UpdatedAt is the timestamp when the deposit was last updated.
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// InitDeposit contains the input parameters for creating a top-up payment intent.
type InitDeposit struct {
	// UserID is the SSO identifier of the user initiating the top-up.
	UserID string `json:"-"`
	// Status indicates the current state of the deposit transaction.
	Status constant.Status `json:"-"`
	// PaymentMethodID is the identifier for the payment method used in the deposit.
	PaymentMethodID uuid.UUID `json:"payment_method_id,omitempty"`
	// Amount is the monetary value of the top-up in decimal format.
	Amount decimal.Decimal `json:"amount,omitempty"`
	// CurrencyID is the UUID representing the currency in which the top-up is made.
	CurrencyID uuid.UUID `json:"currency_id,omitempty"`
	// PaymentReason indicates the reason for the payment (e.g., WALLET_TOPUP).
	PaymentReason string `json:"-"`
	// Extra contains any additional metadata or custom data related to the payment.
	Extra map[string]interface{} `json:"extra,omitempty"`
	// ReturnURL is the URL to redirect the user after completing the payment.
	ReturnURL string `json:"return_url,omitempty"`
	// paymentMethod to deposit from
	PaymentMethod uuid.UUID `json:"payment_method,omitempty"`
	// ReasonFailed is an optional description of why the deposit failed, if applicable.
	ReasonFailed string `json:"-"`
}
type UpdateTopupPaymentIntent struct {
	// ID is the unique identifier for the top-up payment intent.
	ID uuid.UUID `json:"id"`
	// Status indicates the current state of the top-up payment intent.
	Status constant.Status `json:"status"`
	// ReasonFailed is an optional description of why the top-up payment intent failed, if applicable
	Amount        decimal.Decimal `json:"amount,omitempty"`
	PaymentReason constant.PaymentReason
	// ProviderID is the identifier from external payment processors.
	ProviderID string `json:"provider_id,omitempty"`
	// Extra contains any additional metadata or custom data related to the top-up payment intent.
	Extra map[string]interface{} `json:"extra,omitempty"`
	// ReasonFailed is an optional description of why the top-up payment intent failed, if applicable
	ReasonFailed string `json:"reason_failed,omitempty"`
}

func (c InitDeposit) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Amount, validation.Required.Error("Amount is required"),
			validation.By(ValidateDecimalMin(decimal.NewFromInt(1),
				fmt.Sprintf("value must be greater than or equal to %v", 1)))),
		validation.Field(&c.CurrencyID, validation.Required.Error("Currency id is required"),
			validation.By(func(value interface{}) error {
				currencyID, ok := value.(uuid.UUID)
				if !ok || currencyID == uuid.Nil {
					return fmt.Errorf("currency id must be a valid non-empty UUID")
				}

				return nil
			},
			),
		),
		validation.Field(&c.ReturnURL, validation.When(c.ReturnURL != "",
			is.URL.Error("invalid return url provided"))),
		validation.Field(&c.PaymentMethod, validation.Required.Error("payment method id is required"),
			validation.By(func(value interface{}) error {
				paymentMethodID, ok := value.(uuid.UUID)
				if !ok || paymentMethodID == uuid.Nil {
					return fmt.Errorf("payment method id must be a valid non-empty UUID")
				}

				return nil
			},
			),
		),
	)
}
