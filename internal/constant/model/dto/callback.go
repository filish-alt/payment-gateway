package dto

import (
	"fmt"
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/google/uuid"
)

type CallBack struct {
	ID                 uuid.UUID                `json:"id"`
	MerchantID         uuid.UUID                `json:"merchant_id"`
	TransactionID      uuid.UUID                `json:"transaction_id"`
	PaymentType        constant.PaymentType     `json:"payment_type"`
	PaymentProvider    constant.PaymentProvider `json:"payment_provider"`
	Trials             int64                    `json:"trials"`
	Status             string                   `json:"status"`
	URL                string                   `json:"url"`
	Method             constant.Method          `json:"method"`
	CallBackAction     string                   `json:"call_back_action"`
	Source             string                   `json:"source"`
	PaymentIntentID    uuid.UUID                `json:"payment_intent_id"`
	UserSubscriptionID uuid.UUID                `json:"user_subscription_id"`
	Locked             constant.StatusBool      `json:"locked"`
	ReasonFailed       string                   `json:"reason_failed"`
	LastResponseCode   int64                    `json:"last_response_code"`
	NextRetryAt        time.Time                `json:"next_retry_at"`
	TriggerCount       int64                    `json:"trigger_count"`
	CreatedAt          time.Time                `json:"created_at"`
	UpdatedAt          time.Time                `json:"updated_at"`
}

type CallbackHistory struct {
	ID           uuid.UUID `json:"id"`
	CallbackID   uuid.UUID `json:"callback_id"`
	Callback     CallBack  `json:"callback"`
	Status       string    `json:"status"`
	ResponseCode int64     `json:"response_code"`
	RetryCount   int64     `json:"retry_count"`
	ReasonFailed string    `json:"reason_failed"`
	NextRetryAt  time.Time `json:"next_retry_at"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateCallbackParams struct {
	URL                string                   `json:"url"`
	Method             constant.Method          `json:"method"`
	PaymentType        constant.PaymentType     `json:"payment_type"`
	Status             constant.Status          `json:"status"`
	CallBackAction     string                   `json:"call_back_action"`
	Source             string                   `json:"source"`
	MerchantID         uuid.UUID                `json:"merchant_id"`
	PaymentIntentID    uuid.UUID                `json:"payment_intent_id"`
	UserSubscriptionID uuid.UUID                `json:"user_subscription_id"`
	PaymentProvider    constant.PaymentProvider `json:"payment_provider"`
	TransactionID      uuid.UUID                `json:"transaction_id"`
	Locked             constant.StatusBool      `json:"locked"`
}

func (c CreateCallbackParams) Validate(pi *PaymentIntent) error {
	// Validate PaymentIntent based on PaymentType
	if c.PaymentType == constant.PaymentTypeCancel {
		if pi != nil {
			return fmt.Errorf("payment intent must be nil for payment type CANCEL")
		}
	} else {
		if pi == nil {
			return fmt.Errorf("payment intent is required for payment type %s", c.PaymentType)
		}
	}

	return validation.ValidateStruct(&c,
		validation.Field(&c.URL,
			validation.Required.Error("callback url is required"),
			is.URL.Error("invalid callback url provided")),
		validation.Field(&c.Method,
			validation.Required.Error("callback method is required"),
			validation.In(
				constant.MethodPost,
				constant.MethodPut,
				constant.MethodPatch,
			).Error("callback method must be among POST,PUT and PATCH")),
		validation.Field(&c.PaymentType, validation.Required.Error("payment type is required"),
			validation.In(
				constant.PaymentTypeOneTime,
				constant.PaymentTypeRecurring,
				constant.PaymentTypeBiller,
				constant.PaymentTypeCancel,
			).Error("payment type must be among ONETIME,RECURRING,BILLER and CANCEL")),
		validation.Field(&c.CallBackAction, validation.Required.Error("callback action is required")),
		validation.Field(&c.Source, validation.Required.Error("callback source is required")),
		validation.Field(&c.MerchantID,
			validation.Required.Error("merchant id is required"),
			validation.By(func(value interface{}) error {
				v, ok := value.(uuid.UUID)
				if !ok {
					return fmt.Errorf("merchant id must be must be type of UUID")
				}

				if v == uuid.Nil {
					return fmt.Errorf("merchant id must be valid uuid")
				}

				return nil
			})),
		validation.Field(&c.PaymentIntentID,
			validation.When(c.PaymentType != constant.PaymentTypeCancel,
				validation.Required.Error("payment intent id is required"),
				validation.By(func(value interface{}) error {
					v, ok := value.(uuid.UUID)
					if !ok {
						return fmt.Errorf("payment intent id must be must be type of UUID")
					}

					if v == uuid.Nil {
						return fmt.Errorf("payment intent id must be valid uuid")
					}

					return nil
				}),
			),
			validation.When(c.PaymentType == constant.PaymentTypeCancel,
				validation.By(func(value interface{}) error {
					v, ok := value.(uuid.UUID)
					if !ok {
						return fmt.Errorf("payment intent id must be must be type of UUID")
					}

					if v != uuid.Nil {
						return fmt.Errorf("payment intent id must be nil")
					}

					return nil
				})),
		),
		validation.Field(&c.UserSubscriptionID,
			validation.When(
				c.PaymentType == constant.PaymentTypeCancel || c.PaymentType == constant.PaymentTypeRecurring,
				validation.Required.Error("user subscription id is required"),
				validation.By(func(value interface{}) error {
					v, ok := value.(uuid.UUID)
					if !ok {
						return fmt.Errorf("user subscription id must be type of UUID")
					}

					if v == uuid.Nil {
						return fmt.Errorf("user subscription id must be valid uuid")
					}

					return nil
				}),
			),
			validation.When(
				c.PaymentType == constant.PaymentTypeBiller || c.PaymentType == constant.PaymentTypeOneTime,
				validation.By(func(value interface{}) error {
					v, ok := value.(uuid.UUID)
					if !ok {
						return fmt.Errorf("user subscription id must be type of UUID")
					}

					if v != uuid.Nil {
						return fmt.Errorf("user subscription id must be nil")
					}

					return nil
				})),
		),
		validation.Field(&c.PaymentProvider, validation.When(
			c.PaymentType != constant.PaymentTypeCancel,
			validation.Required.Error("payment provider is required")),
		),
		validation.Field(&c.TransactionID,
			validation.By(func(value interface{}) error {
				if pi == nil {
					return nil
				}

				if pi.Status != constant.StatusSucceeded {
					return nil
				}

				v, ok := value.(uuid.UUID)
				if !ok {
					return fmt.Errorf("transaction id must be type of UUID")
				}

				if v == uuid.Nil {
					return fmt.Errorf("transaction id must be valid uuid")
				}

				return nil
			}),
			validation.When(
				c.PaymentType == constant.PaymentTypeCancel || (pi != nil && pi.Status == constant.StatusFailed),
				validation.By(func(value interface{}) error {
					v, ok := value.(uuid.UUID)
					if !ok {
						return fmt.Errorf("transaction id must be type of UUID")
					}

					if v != uuid.Nil {
						return fmt.Errorf("transaction id must be nil")
					}

					return nil
				})),
		),
		validation.Field(&c.Locked,
			validation.Required.Error("callback lock is required"),
			validation.In(
				constant.StatusBoolYes,
				constant.StatusBoolNO,
			)),
	)
}
