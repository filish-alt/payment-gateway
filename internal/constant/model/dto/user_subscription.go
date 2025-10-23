package dto

import (
	"errors"
	"fmt"
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
)

type UserSubscriptionResponse struct {
	UserSubscriptionDetail
	AllowedPaymentMethod []PaymentMethod           `json:"allowed_payment_method,omitempty"`
	AutomaticDiscount    DiscountApplicationDetail `json:"automatic_discount,omitempty"`
}
type GetUserSubscriptionByCustomerIDandProductIDParams struct {
	CustomerID uuid.UUID
	ProductID  uuid.UUID
	PriceID    uuid.UUID
}
type CheckDiscountUsageParams struct {
	DiscountID uuid.UUID `json:"discount_id"`
	CustomerID uuid.UUID `json:"customer_id"`
	PriceID    uuid.UUID `json:"price_id"`
}
type CheckWebDiscountUsageParams struct {
	ID         uuid.UUID `json:"id"`
	DiscountID uuid.UUID `json:"discount_id"`
	CustomerID uuid.UUID `json:"customer_id"`
}
type UserSubscriptionDetail struct {
	// Unique identifier for the user subscription detail.
	ID uuid.UUID `json:"id,omitempty"                  example:"550e8400-e29b-41d4-a716-446655440001"   format:"uuid"`
	// Merchant associated with the subscription.
	Merchant Merchant `json:"merchant,omitempty"`
	// Price details for the subscription.
	Price Price `json:"price,omitempty"`
	// Customer details for the subscription.
	Customer Customer `json:"customer,omitempty"`
	// Product details for the subscription.
	Product Product `json:"product,omitempty"`
	// Currency associated with the subscription.
	Currency Currency `json:"currency,omitempty"`
	// Third-party identifier for the subscription.
	ThirdPartyID string `json:"third_party_id,omitempty"      example:"123456789"`
	// Status of the subscription
	// * PENDING
	// * SUCCEEDED
	// * PASSDUE
	// * FAILED
	// * EXPIRED
	// * CANCELLING
	Status constant.Status `json:"status"                        example:"SUCCEEDED"`
	// Timestamp of the last payment.
	LastPaid time.Time `json:"last_paid"                     example:"2023-09-11T14:30:00Z"                   format:"date-time"`
	// Timestamp of the expected next payment.
	NextPaymentExpected time.Time `json:"next_payment_expected"         example:"2023-10-11T14:30:00Z"                   format:"date-time"`
	// Total cycles paid for the subscription.
	TotalCyclesPaid int64 `json:"total_cycles_paid"             example:"5"`
	// Remark or notes for the subscription.
	Remark string `json:"remark"                        example:"Subscription remarks"`
	// Whether the subscription was initiated by the processor.
	// * YES
	// * NO
	ProcessorInitiated constant.StatusBool `json:"processor_initiated"           example:"false"`
	// Start date of the trial period.
	TrialStart time.Time `json:"trial_start"                   example:"2023-09-01T00:00:00Z"                   format:"date-time"`
	// End date of the trial period.
	TrialEnd time.Time `json:"trial_end"                     example:"2023-09-15T00:00:00Z"                   format:"date-time"`
	// Start date of the current subscription period.
	CurrentPeriodStart time.Time `json:"current_period_start"          example:"2023-09-15T00:00:00Z"                   format:"date-time"`
	// End date of the current subscription period.
	CurrentPeriodEnd time.Time `json:"current_period_end"            example:"2023-10-15T00:00:00Z"                   format:"date-time"`
	// Timestamp when the subscription was cancelled.
	CancelledAt time.Time `json:"cancelled_at"                  example:"2023-09-20T14:30:00Z"                   format:"date-time"`
	// Whether to cancel the subscription at the end of the current period.
	// * YES - if yes the subscription is cancled right after the user cancels the subscription
	// * NO - if no the subscription is cancled after using the next payment expected date
	CancelAtPeriodEnd constant.StatusBool `json:"cancel_at_period_end"          example:"true"`
	// Timestamp when the subscription was created.
	CreatedAt time.Time `json:"created_at"                    example:"2023-09-11T14:30:00Z"                   format:"date-time"`
	// Return URL for the subscription.
	ReturnURL string `json:"return_url,omitempty"          example:"http://example.com/return"`
	// Callback URL for the subscription.
	CallBackURL string `json:"call_back_url,omitempty"       example:"http://example.com/callback"`
	// Additional extra information associated with the subscription.
	Extra map[string]interface{} `json:"extra,omitempty"`
	// Timestamp when the subscription was last updated.
	UpdatedAt time.Time `json:"updated_at"                    example:"2023-09-25T10:00:00Z"                   format:"date-time"`
	// Cancellation details from the user.
	CancellationDetail FeedBack `json:"cancellation_detail,omitempty"`
	// list of payment methods that are allowed to be used for this payment request.
	//this overides the default payment methods of the merchant
	PaymentMethodList []uuid.UUID `json:"payment_method_list,omitempty" example:"[550e8400-e29b-41d4-a716-446655440001]"`
}

// UserSubscription represents a user's subscription details.
type UserSubscription struct {
	// Unique identifier for the subscription.
	ID uuid.UUID `json:"id,omitempty"                  example:"550e8400-e29b-41d4-a716-446655440001"   format:"uuid"`
	// Customer details for the subscription.
	Customer Customer `json:"customer"`
	// Price details for the subscription.
	Price Price `json:"price"`
	// Third-party identifier for the subscription.
	ThirdPartyID string `json:"third_party_id,omitempty"      example:"123456789"`
	// Status of the subscription
	// * PENDING
	// * SUCCEEDED
	// * PASSDUE
	// * FAILED
	// * EXPIRED
	// * CANCELLING
	Status constant.Status `json:"status"                        example:"SUCCEEDED"`
	// Timestamp of the last payment.
	LastPaid time.Time `json:"last_paid"                     example:"2023-09-11T14:30:00Z"                   format:"date-time"`
	// Timestamp of the expected next payment.
	NextPaymentExpected time.Time `json:"next_payment_expected"         example:"2023-10-11T14:30:00Z"                   format:"date-time"`
	// Total cycles paid for the subscription.
	TotalCyclesPaid int64 `json:"total_cycles_paid"             example:"5"`
	// Remark or notes for the subscription.
	Remark string `json:"remark"                        example:"Subscription remarks"`
	// Whether the subscription was initiated by the processor.
	// * YES
	// * NO
	ProcessorInitiated constant.StatusBool `json:"processor_initiated"           example:"false"`
	// Start date of the trial period.
	TrialStart time.Time `json:"trial_start"                   example:"2023-09-01T00:00:00Z"                   format:"date-time"`
	// End date of the trial period.
	TrialEnd time.Time `json:"trial_end"                     example:"2023-09-15T00:00:00Z"                   format:"date-time"`
	// Start date of the current subscription period.
	CurrentPeriodStart time.Time `json:"current_period_start"          example:"2023-09-15T00:00:00Z"                   format:"date-time"`
	// End date of the current subscription period.
	CurrentPeriodEnd time.Time `json:"current_period_end"            example:"2023-10-15T00:00:00Z"                   format:"date-time"`
	// Timestamp when the subscription was cancelled.
	CancelledAt time.Time `json:"cancelled_at"                  example:"2023-09-20T14:30:00Z"                   format:"date-time"`
	// Whether to cancel the subscription at the end of the current period.
	// * YES - if yes the subscription is cancled right after the user cancels the subscription
	// * NO - if no the subscription is cancled after using the next payment expected date
	CancelAtPeriodEnd constant.StatusBool `json:"cancel_at_period_end"          example:"true"`
	// Timestamp when the subscription was created.
	CreatedAt time.Time `json:"created_at"                    example:"2023-09-11T14:30:00Z"                   format:"date-time"`
	// Return URL for the subscription.
	ReturnURL string `json:"return_url,omitempty"          example:"http://example.com/return"`
	// Callback URL for the subscription.
	CallBackURL string `json:"call_back_url,omitempty"       example:"http://example.com/callback"`
	// Additional extra information associated with the subscription.
	Extra map[string]interface{} `json:"extra,omitempty"`
	// Timestamp when the subscription was last updated.
	UpdatedAt time.Time `json:"updated_at"                    example:"2023-09-25T10:00:00Z"                   format:"date-time"`
	// Cancellation details from the user.
	CancellationDetail FeedBack `json:"cancellation_detail,omitempty"`
	// DiscountID is unique identifier for discounts
	DiscountID uuid.UUID
	// TopayURL is the URL for the checkout page
	TopayURL string `json:"topay_url,omitempty"`
	// list of payment methods that are allowed to be used for this payment request.
	//this overides the default payment methods of the merchant
	PaymentMethodList []uuid.UUID `json:"payment_method_list,omitempty" example:"[550e8400-e29b-41d4-a716-446655440001]"`
}
type UserSubscriptionList struct {
	UserSubscriptionDetail
	PaymentMethod PaymentMethod `json:"payment_method,omitempty"`
}
type GetUserSubscriptionByIDParams struct {
	ThirdPartyID string
	ID           uuid.UUID
}
type CancelUserSubscriptions struct {
	Remark             string          `json:"remark,omitempty"`
	IDType             constant.IDType `json:"id_type,omitempty"`
	FeedBack           string          `json:"feed_back,omitempty"`
	CancellationReason string          `json:"cancellation_reason,omitempty"`
}

func (c CancelUserSubscriptions) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Remark, validation.Required.Error("remark is required")),
		validation.Field(&c.IDType, validation.Required.Error("IDType is required"),
			validation.In(constant.IDTypeSubscriptionID, constant.IDTypeThirdPartyID).Error(
				fmt.Sprintf(
					"IDType should be either %v or %v",
					constant.IDTypeSubscriptionID, constant.IDTypeThirdPartyID,
				))),
	)
}

// CreateUserSubscription represents the parameters for creating a user subscription.
type CreateUserSubscription struct {
	// Customer details for the subscription.
	Customer Customer `json:"customer,omitempty"`
	// Unique identifier for the price associated with the subscription.
	PriceID uuid.UUID `json:"price_id,omitempty"            example:"550e8400-e29b-41d4-a716-446655440001"   format:"uuid"`
	// Third-party identifier for the subscription.
	ThirdPartyID string `json:"third_party_id,omitempty"      example:"123456789"`
	// Return URL for the subscription.
	ReturnURL string `json:"return_url,omitempty"          example:"http://example.com/return"`
	// Callback URL for the subscription.
	CallBackURL string `json:"call_back_url,omitempty"       example:"http://example.com/callback"`
	// Additional extra information associated with the subscription.
	Extra map[string]interface{} `json:"extra,omitempty"`
	// list of payment methods that are allowed to be used for this payment request.
	//this overrides the default payment methods of the merchant
	PaymentMethodList []uuid.UUID `json:"payment_method_list,omitempty" example:"[550e8400-e29b-41d4-a716-446655440001]"`
}

func (c CreateUserSubscription) Validate(pm []PaymentMethod) error {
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
		validation.Field(&c.PaymentMethodList, validation.By(func(value interface{}) error {
			v, ok := value.([]uuid.UUID)
			if !ok {
				return fmt.Errorf("invalid payment method list")
			}

			if v != nil {
				if !VerifyPaymentMethod(pm, v) {
					return fmt.Errorf("invalid payment method")
				}
			}

			return nil
		})),
	)
}

// CheckoutSubscription represents the parameters for checking out a subscription.
type CheckoutSubscription struct {
	// Unique identifier for the selected payment method.
	PaymentMethod string `json:"payment_method"          form:"payment_method" example:"550e8400-e29b-41d4-a716-446655440001"`
	// DiscountCode a code to apply discount
	DiscountCode string `json:"discount_code,omitempty" form:"discount_code"  example:"seifu@2fcapital"`
}

func (c CheckoutSubscription) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.PaymentMethod,
			validation.Required.Error("payment method id is required"),
		),
	)
}

/*
*****************************************************************
Mandate DTO
*****************************************************************
*/

type ExpiredMandate struct {
	Mandate
	UserSubscriptionStatus        constant.Status
	UserSubscriptionPaymentMethod struct {
		Status          constant.Status
		PaymentMethodID uuid.UUID
		ID              uuid.UUID
	}
	Customer struct {
		PhoneNumber string
		MerchantID  uuid.UUID
	}
}

type Mandate struct {
	ID                       uuid.UUID
	PaymentMethodID          uuid.UUID
	PayerRefID               uuid.UUID
	Status                   constant.Status
	PaymentProviderMandateID string
	CreatedAt                time.Time
	UpdatedAt                time.Time
}
type UpdateUserMandateParams struct {
	ID                       uuid.UUID
	Status                   constant.Status
	PaymentProviderMandateID string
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
	Status             constant.Status
}
type UpdateUserSubscriptionMethodsParams struct {
	Status          constant.Status
	ID              uuid.UUID
	FailedAttempts  *int32
	LastFailedAt    *time.Time
	NextRetryAt     *time.Time
	FailureReason   *string
	TotalCyclesPaid int64
}

type UserSubscriptionPaymentMethod struct {
	ID                 uuid.UUID       `json:"id,omitempty"`
	UserSubscriptionID uuid.UUID       `json:"user_subscription_id"`
	PaymentMethodID    uuid.UUID       `json:"payment_method_id"`
	Status             constant.Status `json:"status"`
	FailedAttempts     int32           `json:"failed_attempts"`
	LastFailedAt       time.Time       `json:"last_failed_at,omitempty"`
	NextRetryAt        time.Time       `json:"next_retry_at,omitempty"`
	FailureReason      string          `json:"failure_reason,omitempty"`
	TotalCyclesPaid    int64           `json:"total_cycles_paid"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
}
type GetUserSubscriptionsStatus struct {
	CustomerID uuid.UUID `json:"customer_id"`
	PriceID    uuid.UUID `json:"price_id"`
}

// CreateMobileSubscription represents the parameters for creating a user subscription from mobile.
type CreateInAppSubscription struct {
	// Unique identifier for the price associated with the subscription.
	PriceID uuid.UUID `json:"price_id,omitempty"    example:"550e8400-e29b-41d4-a716-446655440001" format:"uuid"`
	// Unique identifier for the merchant associated with the price
	MerchantID uuid.UUID `json:"merchant_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440003" format:"uuid"`
	// Return URL for the subscription.
	ReturnURL string `json:"return_url,omitempty"  example:"http://example.com/return"`
	// Additional extra information associated with the subscription.
	Extra map[string]interface{} `json:"extra,omitempty"`
}

func (c CreateInAppSubscription) Validate() error {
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
		validation.Field(&c.MerchantID,
			validation.Required.Error("merchant id is required"),
			validation.By(func(value interface{}) error {
				// Check if the value is a null UUID
				if v, ok := value.(uuid.UUID); !ok || v == uuid.Nil {
					return errors.New("merchant id cannot be a null")
				}

				return nil
			}),
		),
	)
}

// SubscriptionProcessResponse provides a consistent, production-ready response structure
// for all subscription checkout methods, ensuring clear frontend handling instructions
type SubscriptionProcessResponse struct {
	// SubscriptionID is the unique identifier for this subscription
	SubscriptionID uuid.UUID `json:"subscription_id"`

	// Type indicates how the frontend should handle this response
	Type constant.SubscriptionResponseType `json:"type"`

	// RedirectURL is populated when Type is "redirect" - frontend should redirect here
	RedirectURL *string `json:"redirect_url,omitempty"`

	// ConfirmationData contains subscription confirmation details when Type is "confirmation"
	ConfirmationData interface{} `json:"confirmation_data,omitempty"`

	// Message provides human-readable information for the frontend
	Message string `json:"message"`

	// ProviderData contains the raw provider response for debugging/logging
	// This should not be used by frontend for business logic
	ProviderData interface{} `json:"provider_data,omitempty"`

	// Success indicates if the operation was successful
	Success bool `json:"success"`
}
