package dto

import (
	"errors"
	"fmt"
	"paymentgateway/internal/constant"
	"time"

	"github.com/go-ozzo/ozzo-validation/is"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
)

type GetUserSubscriptionByCustomerIDandProductIDParams struct {
	CustomerID uuid.UUID
	ProductID  uuid.UUID
	PriceID    uuid.UUID
}
type PaymentType string

const (
	PaymentTypeSubscriptionID PaymentType = "subscription_id"
	PaymentTypeThirdPartyID   PaymentType = "third_party_id"
)

type UserSubscriptionDetail struct {
	ID                 uuid.UUID                   `json:"id,omitempty"`
	Merchant           *Merchant                   `json:"merchant,omitempty"`
	Price              *Price                      `json:"price,omitempty"`
	Customer           *Customer                   `json:"customer,omitempty"`
	Product            *Product                    `json:"product,omitempty"`
	Currency           *Currency                   `json:"currency,omitempty"`
	ThirdPartyID       string                      `json:"third_party_id,omitempty"`
	Status             constant.Status             `json:"status,omitempty"`
	Remark             string                      `json:"remark,omitempty"`
	CreatedAt          time.Time                   `json:"created_at,omitempty"`
	UpdatedAt          time.Time                   `json:"updated_at,omitempty"`
	CancelledAt        time.Time                   `json:"cancelled_at,omitempty"`
	CallBackURL        string                      `json:"call_back_url,omitempty"`
	ReturnURL          string                      `json:"return_url,omitempty"`
	Extra              map[string]any              `json:"extra,omitempty"`
	CancellationDetail CancellationDetailsFromUser `json:"cancellation_detail,omitempty"`
}
type UserSubscription struct {
	ID                  uuid.UUID                   `json:"id,omitempty"`
	Customer            *Customer                   `json:"customer"`
	Price               *Price                      `json:"price"`
	ThirdPartyID        string                      `json:"third_party_id,omitempty"`
	Status              constant.Status             `json:"status"`
	LastPaid            time.Time                   `json:"last_paid"`
	NextPaymentExpected time.Time                   `json:"next_payment_expected"`
	TotalCyclesPaid     int64                       `json:"total_cycles_paid"`
	Remark              string                      `json:"remark"`
	ProcessorInitiated  constant.StatusBool         `json:"processor_initiated"`
	TrialStart          time.Time                   `json:"trial_start"`
	TrialEnd            time.Time                   `json:"trial_end"`
	CurrentPeriodStart  time.Time                   `json:"current_period_start"`
	CurrentPeriodEnd    time.Time                   `json:"current_period_end"`
	CancelledAt         time.Time                   `json:"cancelled_at"`
	CancelAtPeriodEnd   constant.StatusBool         `json:"cancel_at_period_end"`
	CreatedAt           time.Time                   `json:"created_at"`
	ReturnURL           string                      `json:"return_url,omitempty"`
	CallBackURL         string                      `json:"call_back_url,omitempty"`
	Extra               map[string]any              `json:"extra,omitempty"`
	UpdatedAt           time.Time                   `json:"updated_at"`
	CancellationDetail  CancellationDetailsFromUser `json:"cancellation_detail,omitempty"`
}
type GetUserSubscriptionByIDParams struct {
	ThirdPartyID string
	ID           uuid.UUID
}
type CancelUserSubscriptions struct {
	Remark             string      `json:"remark"`
	PaymentType        PaymentType `json:"payment_type"`
	FeedBack           string      `json:"feed_back"`
	CancellationReason string      `json:"cancellation_reason"`
}

func (c CancelUserSubscriptions) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Remark, validation.Required.Error("ID is required")),
		validation.Field(&c.PaymentType, validation.Required.Error("PaymentType is required"),
			validation.In(PaymentTypeSubscriptionID, PaymentTypeThirdPartyID).Error(
				"PaymentType sholud be either third_party_id or subscription_id")),
	)
}

type CreateUserSubscription struct {
	Customer     Customer       `json:"customer,omitempty"`
	PriceID      uuid.UUID      `json:"price_id,omitempty"`
	ThirdPartyID string         `json:"third_party_id,omitempty"`
	ReturnURL    string         `json:"return_url,omitempty"`
	CallBackURL  string         `json:"call_back_url,omitempty"`
	Extra        map[string]any `json:"extra,omitempty"`
}

func (c CreateUserSubscription) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.PriceID,
			validation.Required.Error("price id is required"),
			validation.By(func(value interface{}) error {
				// Check if the value is a null UUID
				if v, ok := value.(uuid.UUID); !ok || v == uuid.Nil {
					return errors.New("price id cannot be a null")
				}
				return nil
			}),
		),
		validation.Field(&c.Customer,
			validation.Required.Error("customer is required"),
			validation.By(func(value interface{}) error {
				customer, ok := value.(Customer)
				if !ok {
					return fmt.Errorf("invalid customer detail")
				}

				return ValidatePhone(customer.PhoneNumber)
			}),
		),
		validation.Field(&c.ThirdPartyID,
			validation.Required.Error("third party is required"),
		),
	)
}

type PaymentPlatform string

const (
	PaymentPlatformSDK PaymentPlatform = "SDK"
	PaymentPlatformWEB PaymentPlatform = "WEB"
)

type CheckoutSubscription struct {
	PaymentMethod   uuid.UUID       `json:"payment_method"`
	PaymentPlatform PaymentPlatform `json:"payment_platform"`
}

func (c CheckoutSubscription) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.PaymentMethod,
			validation.Required.Error("payment method id is required"),
			validation.By(func(value interface{}) error {
				// Check if the value is a null UUID
				if v, ok := value.(uuid.UUID); !ok || v == uuid.Nil {
					return errors.New("payment method id cannot be a null")
				}
				return nil
			}),
		),
		validation.Field(&c.PaymentPlatform,
			validation.Required.Error("payment platform is required"),
			validation.In(PaymentPlatformWEB, PaymentPlatformSDK).Error("invalid payment platform provided"),
		),
	)
}

/*
*****************************************************************
Mandate DTO
*****************************************************************
*/
type Mandate struct {
	ID                       uuid.UUID
	PaymentMethodID          uuid.UUID
	PayerRefID               uuid.UUID
	Status                   constant.Status
	PaymentProviderMandateID string
	CreatedAt                time.Time
	UpdatedAt                time.Time
}
type UpdateUserMandateStatusParams struct {
	ID                       uuid.UUID
	Status                   constant.Status
	PaymentProviderMandateID string
}

func (c UpdateUserMandateStatusParams) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.ID, validation.Required.Error("mandateID is required"),
			is.UUID.Error("Should be valid UUID")),
		validation.Field(&c.Status, validation.Required.Error("Status is required")),
	)
}

/*
*****************************************************************
User Subscription Method DTO
*****************************************************************
*/
type GetusersubscriptionMethodsParams struct {
	UserSubscriptionID uuid.UUID
	Status             constant.Status
}
type CreateUserSubscriptionMethodsParams struct {
	UserSubscriptionID uuid.UUID
	PaymentMethodID    uuid.UUID
}
type UpdateUserSubscriptionMethodsParams struct {
	Status       constant.Status
	ReasonFailed string
	ID           uuid.UUID
}

type UserSubscriptionPaymentMethod struct {
	ID                 uuid.UUID       `json:"id,omitempty"`
	UserSubscriptionID uuid.UUID       `json:"user_subscription_id"`
	PaymentMethodID    uuid.UUID       `json:"payment_method_id"`
	Status             constant.Status `json:"status"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
}
