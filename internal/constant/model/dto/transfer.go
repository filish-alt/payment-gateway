package dto

import (
	"fmt"
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Transfer struct {
	CreateTransfer
	// ID is a Unique identifier for the transfer operation
	ID uuid.UUID `json:"id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001"`
	//CreatedAt is the Timestamp for when the account was created
	CreatedAt time.Time `json:"created_at,omitempty"`
	//UpdatedAt is the Timestamp for when the account was last updated
	UpdatedAt time.Time `json:"updated_at,omitempty"`
	// TransferSource is the source of the transfer
	// * INTERNAL - meaning the transfer is initiated from our system
	// * EXTERNAL - means the transfer is initiated from a external merchant server
	TransferSource constant.TransferSource `json:"transfer_source,omitempty"`
	// MerchantID is the merchant ID associated with the transfer
	MerchantID uuid.UUID `json:"merchant_id,omitempty"`
	// Status of the account
	// * PENDING
	// * ACTIVE
	// * INACTIVE
	Status constant.Status `json:"status,omitempty"`
	// TransactionID is unique identifier for the transaction
	TransactionID uuid.UUID `json:"transaction_id,omitempty"`
	// ReasonFailed is the reason for the failure of the transaction
	ReasonFailed string `json:"reason_failed,omitempty"`
	// ProviderTransID is the provider transaction ID associated with the payment provider
	ProviderTransID string `json:"provider_trans_id,omitempty"`
	// Remark is the description of the transaction
	Remark string `json:"remark,omitempty"`
}

type CreateTransfer struct {
	// RecipientName is the name of the recipient
	RecipientName string `json:"recipient_name,omitempty"`
	// RecipientAccount is the account number of the recipient
	RecipientAccount string `json:"recipient_account,omitempty"`
	// TransferAmount is the amount to transfer from the merchant account to the recipient
	TransferAmount decimal.Decimal `json:"transfer_amount,omitempty"`
	// PaymentReference is the payment reference to the recipient recipient
	PaymentReference string `json:"payment_reference,omitempty"`
	// BankIdentifier is the bank identifier of the recipient account
	BankIdentifier string `json:"bank_identifier,omitempty"`
	// ReturnURL for the subscription.
	ReturnURL string `json:"return_url,omitempty" example:"http://example.com/return"`
	// CallBackURL for the subscription.
	CallBackURL string `json:"call_back_url,omitempty" example:"http://example.com/callback"`
	// Extra is additional extra information associated with the price.
	Extra map[string]interface{} `json:"extra,omitempty"`
}

func (c CreateTransfer) Validate(paymentMethods []PaymentMethod) error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.RecipientName, validation.Required.Error("recipient_name is required")),
		validation.Field(&c.RecipientAccount, validation.Required.Error("recipient_account is required")),
		validation.Field(&c.TransferAmount,
			validation.Required.Error("transfer_amount is required"),
			validation.By(ValidateDecimalMin(decimal.NewFromInt(1),
				fmt.Sprintf("value must be greater than or equal to %v", 1))),
		),
		validation.Field(&c.PaymentReference, validation.Required.Error("payment_reference is required")),
		validation.Field(&c.BankIdentifier, validation.By(func(paymentMethods []PaymentMethod) validation.RuleFunc {
			return func(value interface{}) error {
				v, ok := value.(string)
				if !ok {
					return fmt.Errorf("invalid bank identifier")
				}

				id, err := uuid.Parse(v)
				if err != nil || id == uuid.Nil {
					return fmt.Errorf("invalid bank identifier")
				}

				exists := false

				for _, p := range paymentMethods {
					if id == p.ID {
						exists = true

						if p.PayoutSupport != constant.StatusBoolYes {
							return fmt.Errorf("payout is not supported with the chosen payment method")
						}
					}
				}

				if !exists {
					return fmt.Errorf("unsupported bank code")
				}

				return nil
			}
		}(paymentMethods))),
	)
}
