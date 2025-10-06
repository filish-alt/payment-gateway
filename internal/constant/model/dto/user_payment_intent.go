package dto

import (
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type InitUserPaymentIntent struct {
	Amount      decimal.Decimal        `json:"amount,omitempty"`
	CurrencyID  uuid.UUID              `json:"currency_id,omitempty"`
	Description string                 `json:"description,omitempty"`
	ReturnURL   string                 `json:"return_url,omitempty"`
	Extra       map[string]interface{} `json:"extra,omitempty"`
	MerchantID  string                 `json:"merchant_id,omitempty"`
}

// Validate performs basic validations similar to InitPaymentIntent, omitting customer checks
// because customer is derived from the authenticated user.
func (c InitUserPaymentIntent) Validate(pm []PaymentMethod) error {
	return validation.ValidateStruct(
		&c,
		validation.Field(&c.Amount, validation.Required.Error("Amount is required"),
			validation.By(ValidateDecimalMin(decimal.NewFromInt(1),
				fmt.Sprintf("value must be greater than or equal to %v", 1)))),
		validation.Field(&c.CurrencyID, validation.Required.Error("Currency id is required"),
			validation.By(func(value interface{}) error {
				currencyID, ok := value.(uuid.UUID)
				if !ok {
					return fmt.Errorf("currency id must be uuid")
				}

				if currencyID == uuid.Nil {
					return fmt.Errorf("currency id must be valid uuid")
				}

				return nil
			}),
		),
		validation.Field(&c.ReturnURL, validation.When(c.ReturnURL != "", is.URL.Error("invalid return url provided"))),
		validation.Field(&c.MerchantID, validation.Required.Error("Merchant id is required")),
	)
}
