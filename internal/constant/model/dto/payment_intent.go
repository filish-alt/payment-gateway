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

type PaymentIntent struct {
	ID                       uuid.UUID              `json:"id,omitempty"`
	ThirdPartyPaymentID      string                 `json:"third_party_payment_id,omitempty"`
	UserSubscriptionMethodID uuid.UUID              `json:"user_subscription_method_id,omitempty"`
	PaymentType              string                 `json:"payment_type,omitempty"`
	Amount                   decimal.Decimal        `json:"amount,omitempty"`
	StatusCode               string                 `json:"status_code,omitempty"`
	ReasonFailed             string                 `json:"reason_failed,omitempty"`
	CurrencyID               uuid.UUID              `json:"currency_id,omitempty"`
	CallBackURL              string                 `json:"call_back_url,omitempty"`
	ReturnURL                string                 `json:"return_url,omitempty"`
	RecurringCycle           int                    `json:"recurring_cycle,omitempty"`
	BranchID                 uuid.UUID              `json:"branch_id,omitempty"`
	MerchantID               uuid.UUID              `json:"merchant_id,omitempty"`
	Description              string                 `json:"description,omitempty"`
	Extra                    map[string]interface{} `json:"extra,omitempty"`
	Customer                 *Customer              `json:"customer,omitempty"`
	BillRefNO                string                 `json:"bill_ref_no,omitempty"`
	SplitBill                constant.StatusBool    `json:"split_bill,omitempty"`
	AccountingTransactionID  uuid.UUID              `json:"accounting_transaction_id"`
	CreatedAt                time.Time              `json:"created_at,omitempty"`
	UpdatedAt                time.Time              `json:"updated_at,omitempty"`
}

type CreatePaymentIntent struct {
	ID                       uuid.UUID              `json:"id,omitempty"`
	ThirdPartyPaymentID      string                 `json:"third_party_payment_id,omitempty"`
	UserSubscriptionMethodID uuid.UUID              `json:"user_subscription_method_id,omitempty"`
	PaymentType              string                 `json:"payment_type,omitempty"`
	Amount                   decimal.Decimal        `json:"amount,omitempty"`
	StatusCode               string                 `json:"status_code,omitempty"`
	ReasonFailed             string                 `json:"reason_failed,omitempty"`
	CurrencyID               uuid.UUID              `json:"currency_id,omitempty"`
	CallBackURL              string                 `json:"call_back_url,omitempty"`
	ReturnURL                string                 `json:"return_url,omitempty"`
	BranchID                 uuid.UUID              `json:"branch_id,omitempty"`
	MerchantID               uuid.UUID              `json:"merchant_id,omitempty"`
	Description              string                 `json:"description,omitempty"`
	Extra                    map[string]interface{} `json:"extra,omitempty"`
	CustomerID               uuid.UUID              `json:"customer_id,omitempty"`
	BillRefNO                string                 `json:"bill_ref_no,omitempty"`
	SplitBill                constant.StatusBool    `json:"split_bill,omitempty"`
	AccountingTransactionID  uuid.UUID              `json:"accounting_transaction_id"`
}

type PaymentIntentDetail struct {
	PaymentIntent
	TransactionIDS []string `json:"transaction_ids"`
}

type InitPaymentIntent struct {
	ThirdPartyPaymentID string                 `json:"third_party_payment_id,omitempty"`
	PaymentType         string                 `json:"payment_type,omitempty"`
	Amount              decimal.Decimal        `json:"amount,omitempty"`
	CurrencyID          uuid.UUID              `json:"currency_id,omitempty"`
	CallBackURL         string                 `json:"call_back_url,omitempty"`
	ReturnURL           string                 `json:"return_url,omitempty"`
	BranchID            uuid.UUID              `json:"branch_id,omitempty"`
	MerchantID          uuid.UUID              `json:"merchant_id,omitempty"`
	Description         string                 `json:"description,omitempty"`
	Extra               map[string]interface{} `json:"extra,omitempty"`
	BillRefNO           string                 `json:"bill_ref_no,omitempty"`
	SplitBill           constant.StatusBool    `json:"split_bill,omitempty"`
	Customer            Customer               `json:"customer,omitempty"`
}

func (c InitPaymentIntent) Validate() error {
	paymentErr := validation.ValidateStruct(&c,
		validation.Field(&c.Amount, validation.Required.Error("Amount is required"),
			validation.By(func(value interface{}) error {
				amount, ok := value.(decimal.Decimal)
				if !ok {
					return fmt.Errorf("amount could be decimal type")
				}
				if amount.LessThanOrEqual(decimal.NewFromInt(0)) {
					return fmt.Errorf("minimum amount must be greater than zero")
				}
				return nil
			},
			)),
		validation.Field(&c.CurrencyID, validation.Required.Error("Currency id is required"),
			validation.Required.Error("currency id is required"),
			//validate currency id must be valid uuid
			validation.By(func(value interface{}) error {
				currencyID, ok := value.(uuid.UUID)
				if !ok {
					return fmt.Errorf("currency id must be uuid")
				}
				if currencyID == uuid.Nil {
					return fmt.Errorf("currency id must be valid uuid")
				}
				return nil
			},
			),
		),
		validation.Field(&c.BranchID,
			validation.By(func(value interface{}) error {
				_, ok := value.(uuid.UUID)
				if !ok {
					return fmt.Errorf("branch id must be uuid")
				}
				return nil
			},
			),
		),
		validation.Field(&c.SplitBill,
			validation.In(constant.StatusBoolYes, constant.StatusBoolNO).Error("split bill must be YES or NO"),
		),
	)

	customerErr := validation.ValidateStruct(&c.Customer,

		validation.Field(&c.Customer.PhoneNumber,
			validation.Required.Error("phone number is required"),
			validation.By(ValidatePhone),
		),
		validation.Field(&c.Customer.Email,
			is.Email.Error("invalid email provided"),
		),
	)
	return validation.Errors{
		"payment-intent": paymentErr,
		"customer":       customerErr,
	}.Filter()
}
