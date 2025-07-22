package dto

import (
	"errors"
	"fmt"
	"paymentgateway/internal/constant"
	"regexp"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/google/uuid"

	"github.com/shopspring/decimal"
)

type PaymentIntentDetail struct {
	PaymentIntent         PaymentIntent             `json:"payment_intent"`
	AllowedPaymentMethods []PaymentMethod           `json:"allowed_payment_methods,omitempty"`
	AutomaticDiscount     DiscountApplicationDetail `json:"automatic_discount,omitempty"`
}
type PaymentIntent struct {
	ID                       uuid.UUID              `json:"id,omitempty"`
	ThirdPartyPaymentID      string                 `json:"third_party_payment_id,omitempty"`
	DiscountID               uuid.UUID              `json:"discount_id,omitempty"`
	UserSubscriptionMethodID uuid.UUID              `json:"user_subscription_method_id,omitempty"`
	PaymentType              constant.PaymentType   `json:"payment_type,omitempty"`
	Amount                   decimal.Decimal        `json:"amount,omitempty"`
	Status                   constant.Status        `json:"status,omitempty"`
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
	CreatedAt                time.Time              `json:"created_at,omitempty"`
	UpdatedAt                time.Time              `json:"updated_at,omitempty"`
	TopayURL                 string                 `json:"topay_url,omitempty"`
	Merchant                 Merchant               `json:"merchant"`
	Currency                 Currency               `json:"currency"`
	ConfigVersion            int32                  `json:"config_version,omitempty"`
	ProviderCut              decimal.Decimal        `json:"provider_cut,omitempty"`
	// list of payment methods that are allowed to be used for this payment request.
	//this overrides the default payment methods of the merchant
	PaymentMethodList []uuid.UUID        `json:"payment_method_list,omitempty" example:"[550e8400-e29b-41d4-a716-446655440001]"` //nolint:lll
	SplitPaymentRule  []SplitPaymentRule `json:"split_payment_rule,omitempty"`
	WalletID          uuid.UUID          `json:"wallet_id,omitempty"`
	Wallet            Wallet             `json:"wallet,omitempty"`
}

type CreateSplitPaymentRule struct {
	MerchantID uuid.UUID           `json:"merchant_id"`
	SplitRatio decimal.Decimal     `json:"split_ratio"`
	SplitType  constant.AmountType `json:"split_type"`
}

func (s CreateSplitPaymentRule) Validate() error {
	return validation.ValidateStruct(
		&s,
		validation.Field(&s.MerchantID, validation.Required.Error("merchant id is required")),
		validation.Field(&s.SplitRatio, validation.Required.Error("split ratio is required"),
			validation.By(ValidateDecimalMin(decimal.NewFromInt(1),
				fmt.Sprintf("value must be greater than or equal to %v", 1)))),
		validation.Field(
			&s.SplitType,
			validation.Required.Error("split type is required"),
			validation.In(constant.AmountTypeFlat, constant.AmountTypePercentage).
				Error("split type must be fixed or percentage"),
		),
	)
}

type SplitPaymentRule struct {
	ID         uuid.UUID           `json:"id,omitempty"`
	Merchant   Merchant            `json:"merchant"`
	MerchantID uuid.UUID           `json:"merchant_id"`
	SplitRatio decimal.Decimal     `json:"split_ratio"`
	SplitType  constant.AmountType `json:"split_type"`
	CreatedAt  time.Time           `json:"created_at,omitempty"`
	UpdatedAt  time.Time           `json:"updated_at,omitempty"`
	PaymentID  uuid.UUID           `json:"payment_id,omitempty"`
	Status     constant.Status     `json:"status,omitempty"`
}

type CreatePaymentIntent struct {
	ID                       uuid.UUID                `json:"id,omitempty"`
	DiscountID               uuid.UUID                `json:"discount_id,omitempty"`
	ThirdPartyPaymentID      string                   `json:"third_party_payment_id,omitempty"`
	UserSubscriptionMethodID uuid.UUID                `json:"user_subscription_method_id,omitempty"`
	PaymentType              constant.PaymentType     `json:"payment_type,omitempty"`
	Amount                   decimal.Decimal          `json:"amount,omitempty"`
	Status                   constant.Status          `json:"status,omitempty"`
	ReasonFailed             string                   `json:"reason_failed,omitempty"`
	CurrencyID               uuid.UUID                `json:"currency_id,omitempty"`
	CallBackURL              string                   `json:"call_back_url,omitempty"`
	ReturnURL                string                   `json:"return_url,omitempty"`
	BranchID                 uuid.UUID                `json:"branch_id,omitempty"`
	MerchantID               uuid.UUID                `json:"merchant_id,omitempty"`
	Description              string                   `json:"description,omitempty"`
	Extra                    map[string]interface{}   `json:"extra,omitempty"`
	CustomerID               uuid.UUID                `json:"customer_id,omitempty"`
	BillRefNO                string                   `json:"bill_ref_no,omitempty"`
	SplitBill                constant.StatusBool      `json:"split_bill,omitempty"`
	ConfigVersion            int32                    `json:"config_version,omitempty"`
	ProviderCut              decimal.Decimal          `json:"provider_cut,omitempty"`
	PaymentMethodList        []uuid.UUID              `json:"payment_method_list,omitempty"`
	SplitPaymentRules        []CreateSplitPaymentRule `json:"split_payment_rules,omitempty"`
	WalletID                 uuid.UUID                `json:"wallet_id"`
}

type InitPaymentIntent struct {
	// ThirdPartyPaymentID is the identifier from external payment processors
	ThirdPartyPaymentID string `json:"third_party_payment_id,omitempty"`
	// PaymentType indicates the type of payment being initiated
	// Possible values:
	// * ONETIME
	// * RECURRING
	PaymentType constant.PaymentType `json:"payment_type,omitempty"`
	// Amount is the total value of the payment
	Amount decimal.Decimal `json:"amount,omitempty"`
	// CurrencyID specifies the currency for the payment
	CurrencyID uuid.UUID `json:"currency_id,omitempty"`
	// CallBackURL is the endpoint to receive payment status notifications
	CallBackURL string `json:"call_back_url,omitempty"`
	// ReturnURL is where customers are redirected after payment completion
	ReturnURL string `json:"return_url,omitempty"`
	// BranchID identifies the specific branch/location for the transaction
	BranchID uuid.UUID `json:"branch_id,omitempty"`
	// Description provides details about the payment purpose
	Description string `json:"description,omitempty"`
	// Extra contains additional metadata for the payment
	Extra map[string]interface{} `json:"extra,omitempty"`
	// BillRefNO is a reference number for billing purposes
	BillRefNO string `json:"bill_ref_no,omitempty"`
	// SplitBill indicates whether the payment should be split among multiple parties
	// Possible values:
	// * YES
	// * NO
	SplitBill constant.StatusBool `json:"split_bill,omitempty"`
	// Customer contains payer information
	Customer Customer `json:"customer,omitempty"`
	// PaymentMethodList specifies allowed payment methods for this intent
	// Example: [CBE, TELEBIRR, AWASH]
	PaymentMethodList []uuid.UUID `json:"payment_method_list,omitempty"`
	// SplitPaymentRules defines how to distribute the payment amount when split
	SplitPaymentRules []CreateSplitPaymentRule `json:"split_payment_rules,omitempty"`
	// WalletID identifies the wallet to be used for the payment
	WalletID uuid.UUID `json:"wallet_id,omitempty"`
}

func (c InitPaymentIntent) Validate(pm []PaymentMethod) error {
	return validation.ValidateStruct(

		&c,
		validation.Field(&c.Amount, validation.Required.Error("Amount is required"),
			validation.By(ValidateDecimalMin(decimal.NewFromInt(1),
				fmt.Sprintf("value must be greater than or equal to %v", 1)))),
		validation.Field(&c.CurrencyID, validation.Required.Error("Currency id is required"),
			validation.Required.Error("currency id is required"),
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
		validation.Field(&c.SplitBill,
			validation.Required.Error("split bill is required"),
			validation.In(constant.StatusBoolYes, constant.StatusBoolNO).Error("split bill must be YES or NO"),
		),
		validation.Field(&c.Customer, validation.By(func(value interface{}) error {
			customer, ok := value.(Customer)
			if !ok {
				return fmt.Errorf("invalid customer details")
			}

			if customer.PhoneNumber == "" {
				return fmt.Errorf("phone number is required")
			}

			if emailErr := validation.Validate(customer.Email,
				validation.When(customer.Email != "",
					validation.Required.Error("invalid email provided"),
					is.EmailFormat.Error("invalid email provided"))); emailErr != nil {
				return emailErr
			}

			return ValidatePhone(customer.PhoneNumber)
		})),
		validation.Field(&c.Description, validation.When(c.Description != "",
			validation.Match(regexp.MustCompile("^[a-zA-Z0-9 ]+$")).
				Error("must contain only letters and numbers"),
		),
		),
		validation.Field(&c.ReturnURL, validation.When(c.ReturnURL != "", is.URL.Error("invalid return url provided"))),
		validation.Field(
			&c.CallBackURL,
			validation.When(c.CallBackURL != "", is.URL.Error("invalid callback url provided")),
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
		validation.Field(&c.SplitPaymentRules, validation.Each(validation.By(func(value interface{}) error {
			sc, ok := value.(CreateSplitPaymentRule)
			if !ok {
				return fmt.Errorf("invalid split payment config")
			}

			return sc.Validate()
		}))),
	)
}

type Deposit struct {
	// ID is the unique identifier for the deposit transaction.
	ID uuid.UUID `json:"id,omitempty"`
	// ThirdPartyPaymentID is the identifier from external payment processors.
	ThirdPartyPaymentID string `json:"third_party_payment_id,omitempty"`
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
	// ThirdPartyPaymentID is the unique identifier of the payment from an external provider.
	ThirdPartyPaymentID string `json:"third_party_payment_id,omitempty"`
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
}

func (c InitDeposit) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.UserID, validation.Required.Error("user id is required"),
			validation.Required.Error("user id is required"),
			validation.By(func(value interface{}) error {
				userID, ok := value.(uuid.UUID)
				if !ok {
					return fmt.Errorf("user id must be uuid")
				}

				if userID == uuid.Nil {
					return fmt.Errorf("user id must be valid uuid")
				}

				return nil
			},
			),
		),
		validation.Field(&c.Amount, validation.Required.Error("Amount is required"),
			validation.By(ValidateDecimalMin(decimal.NewFromInt(1),
				fmt.Sprintf("value must be greater than or equal to %v", 1)))),
		validation.Field(&c.CurrencyID, validation.Required.Error("Currency id is required"),
			validation.Required.Error("currency id is required"),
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
		validation.Field(&c.ReturnURL, validation.When(c.ReturnURL != "",
			is.URL.Error("invalid return url provided"))),
	)
}

type ConfirmPaymentIntent struct {
	// Unique identifier for the selected payment method.
	PaymentMethod uuid.UUID `json:"payment_method"           example:"550e8400-e29b-41d4-a716-446655440001" format:"uuid"`
	// Payment platform for the subscription checkout.
	// * SDK
	// * WEB
	PaymentPlatform PaymentPlatform `json:"payment_platform"         example:"WEB"`
	// DiscountCode a code to apply discount
	DiscountCode string `json:"discount_code,omitempty"  example:"seifu@2fcapital"`
	// Customer Bank Account Number
	AccountNumber string `json:"account_number,omitempty" example:"1000928987333"`
	// OTP
	OTP string `json:"otp,omitempty"            example:"123456"`
}

func (c ConfirmPaymentIntent) Validate(pm PaymentMethod) error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.PaymentMethod,
			validation.Required.Error("payment method is required"),
			validation.By(func(value interface{}) error {
				// Check if the value is a null UUID
				if v, ok := value.(uuid.UUID); !ok || v == uuid.Nil {
					return fmt.Errorf("payment method cannot be null")
				}

				return nil
			}),
		),
		validation.Field(&c.PaymentPlatform,
			validation.Required.Error("payment platform is required"),
			validation.In(PaymentPlatformWEB, PaymentPlatformSDK).Error("payment platform must be either WEB or SDK"),
		),
		validation.Field(&c.OTP,
			validation.When(pm.Name == constant.Zemen || pm.Name == constant.AmharaBank,
				validation.Required.Error("otp is required")),
		),
		validation.Field(&c.AccountNumber,
			validation.When(pm.Name == constant.Zemen || pm.Name == constant.AmharaBank,
				validation.Required.Error("account number is required")),
		),
	)
}

type ValidateDiscountRedemption struct {
	PhoneNumber  string          `json:"phone_number,omitempty"`
	Amount       decimal.Decimal `json:"amount,omitempty"`
	DiscountCode string          `json:"discount_code,omitempty"`
}

type TransactionSummaryRow struct {
	Period           time.Time       `json:"period"`
	TransactionCount int64           `json:"transaction_count"`
	TotalAmount      decimal.Decimal `json:"total_amount"`
}

type TransactionSummaryComparisonResponse struct {
	Period1 []TransactionSummaryRow `json:"period1"`
	Period2 []TransactionSummaryRow `json:"period2"`
}

type TransactionComparisonSummaryRequest struct {
	StartDate1  time.Time            `form:"start_date1" json:"start_date1"`
	EndDate1    time.Time            `form:"end_date1" json:"end_date1"`
	StartDate2  time.Time            `form:"start_date2" json:"start_date2"`
	EndDate2    time.Time            `form:"end_date2" json:"end_date2"`
	MerchantID  uuid.UUID            `form:"merchant_id" json:"merchant_id"`
	PaymentType constant.PaymentType `form:"payment_type" json:"payment_type"`
	ComparedBy  constant.Frequency   `form:"compared_by" json:"compared_by"`
}

func (t TransactionComparisonSummaryRequest) Validate() error {
	return validation.ValidateStruct(&t,
		validation.Field(&t.ComparedBy,
			validation.Required.Error("compared_by is required"),
			validation.In(
				constant.FrequencyDaily,
				constant.FrequencyWeekly,
				constant.FrequencyMonthly,
				constant.FrequencyYearly,
			).Error("frequency must be among DAY, WEEK, MONTH and YEAR"),
		),
		validation.Field(&t.StartDate1,
			validation.Required.Error("start_date_1 is required"),
			validation.By(func(value any) error {
				date, ok := value.(time.Time)
				if !ok || date.IsZero() {
					return fmt.Errorf("start_date_1 must be a valid date")
				}

				return nil
			}),
		),
		validation.Field(&t.EndDate1,
			validation.Required.Error("end_date_1 is required"),
			validation.By(func(_ any) error {
				if t.StartDate1.After(t.EndDate1) {
					return fmt.Errorf("start_date_1 cannot be after end_date_1")
				}

				if t.EndDate1.IsZero() {
					return fmt.Errorf("end_date_1 must be a valid date")
				}

				return nil
			}),
		),
		validation.Field(&t.StartDate2,
			validation.Required.Error("start_date_2 is required"),
			validation.By(func(value any) error {
				date, ok := value.(time.Time)
				if !ok || date.IsZero() {
					return fmt.Errorf("start_date_2 must be a valid date")
				}

				return nil
			}),
		),
		validation.Field(&t.EndDate2,
			validation.Required.Error("end_date_2 is required"),
			validation.By(func(_ any) error {
				if t.StartDate2.After(t.EndDate2) {
					return fmt.Errorf("start_date_2 cannot be after end_date_2")
				}

				if t.EndDate2.IsZero() {
					return fmt.Errorf("end_date_2 must be a valid date")
				}

				if !t.EndDate1.Before(t.StartDate2) && !t.EndDate2.Before(t.StartDate1) {
					return fmt.Errorf("periods should not overlap")
				}

				return nil
			}),
		),
	)
}

// PaymentMethodSummary represents a payment method's transaction summary
type PaymentMethodSummary struct {
	ID    string  `json:"id"`    // Payment method identifier (e.g., "card")
	Name  string  `json:"name"`  // Human-readable name (e.g., "Credit Card")
	Count int64   `json:"count"` // Number of transactions
	Pct   float64 `json:"pct"`   // Percentage of total transactions (0-100)
}

// PaymentTypeSummary represents aggregated payment analytics for a merchant
type PaymentTypeSummary struct {
	SubscriptionTotal decimal.Decimal        `json:"subscription_total"` // Total recurring payments in ETB
	OnetimeTotal      decimal.Decimal        `json:"onetime_total"`      // Total one-time payments in ETB
	BillerTotal       decimal.Decimal        `json:"biller_total"`       // Total biller payments in ETB
	SubscriptionPct   float64                `json:"subscription_pct"`   // Percentage of recurring payments (0-100)
	OnetimePct        float64                `json:"onetime_pct"`        // Percentage of one-time payments (0-100)
	BillerPct         float64                `json:"biller_pct"`         // Percentage of biller payments (0-100)
	PaymentMethods    []PaymentMethodSummary `json:"payment_methods"`    // Breakdown by payment method
}

// PaymentTypeSummaryByMerchantQuery defines the query parameters
type PaymentTypeSummaryByMerchantQuery struct {
	StartDate time.Time `form:"start_date,omitempty" json:"start_date,omitempty"`
	EndDate   time.Time `form:"end_date,omitempty" json:"end_date,omitempty"`
}

// PaymentTypeSummaryByMerchantResponse defines the API response
type PaymentTypeSummaryByMerchantResponse struct {
	StartDate time.Time          `json:"start_date,omitempty"`
	EndDate   time.Time          `json:"end_date,omitempty"`
	Summary   PaymentTypeSummary `json:"summary"`
}

// PaymentTypeSummaryByMerchantParams contains parameters for fetching payment summary
type PaymentTypeSummaryByMerchantParams struct {
	MerchantID uuid.UUID `json:"merchant_id,omitempty"`
	StartDate  time.Time `json:"start_date,omitempty"`
	EndDate    time.Time `json:"end_date,omitempty"`
}

// Validate ensures the payment summary request has valid time windows
func (r PaymentTypeSummaryByMerchantQuery) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.StartDate,
			validation.Required.Error("start date is required"),
			validation.By(func(value any) error {
				date, ok := value.(time.Time)

				if !ok || date.IsZero() {
					return errors.New("start date must be a valid date")
				}

				return nil
			}),
		),
		validation.Field(&r.EndDate,
			validation.Required.Error("end date is required"),
			validation.By(func(value interface{}) error {
				date, ok := value.(time.Time)
				if !ok || date.IsZero() {
					return errors.New("end date must be a valid date")
				}

				if !date.After(r.StartDate) {
					return errors.New("end date must be after start date")
				}

				return nil
			}),
		),
	)
}
