package dto

import (
	"errors"
	"fmt"
	"paymentgateway/internal/constant"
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
	PaymentLinkID     uuid.UUID          `json:"payment_link_id,omitempty"`
	Channel           constant.Channel   `json:"channel,omitempty"`
	// P2P specific fields
	PayerUserID       string    `json:"payer_user_id,omitempty"`       // SSO ID of person receiving money (for P2P)
	ParticipantUserID string    `json:"participant_user_id,omitempty"` // SSO ID of person paying (for P2P)
	BillShareID       uuid.UUID `json:"bill_share_id,omitempty"`       // Reference to bill share if applicable
	ParticipantID     uuid.UUID `json:"participant_id,omitempty"`      // Reference to participant record if applicable
	// Transaction fields (consolidated from transactions table)
	ProviderTransID  string    `json:"provider_trans_id,omitempty"`  // Provider's transaction identifier
	PaymentMethodID  uuid.UUID `json:"payment_method_id,omitempty"`  // Actual payment method used (vs. allowed methods)
	TransTime        string    `json:"trans_time,omitempty"`         // Transaction timestamp
	AccTransactionID uuid.UUID `json:"acc_transaction_id,omitempty"` // Accounting transaction reference
	// Payment Request relationship
	// Reference to payment request if this intent originated from a P2P request
	PaymentRequestID uuid.UUID `json:"payment_request_id,omitempty"`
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
			validation.By(ValidateDecimalMin(decimal.NewFromFloat(0.1),
				fmt.Sprintf("value must be greater than or equal to %v", 0.1)))),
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
	WalletID                 uuid.UUID                `json:"wallet_id,omitempty"`
	Channel                  constant.Channel         `json:"channel,omitempty"`
	PaymentLinkID            uuid.UUID                `json:"payment_link_id,omitempty"`
	// P2P specific fields
	PayerUserID       string    `json:"payer_user_id,omitempty"`       // SSO ID of person receiving money (for P2P)
	ParticipantUserID string    `json:"participant_user_id,omitempty"` // SSO ID of person paying (for P2P)
	BillShareID       uuid.UUID `json:"bill_share_id,omitempty"`       // Reference to bill share if applicable
	ParticipantID     uuid.UUID `json:"participant_id,omitempty"`      // Reference to participant record if applicable
	// Transaction fields (consolidated from transactions table)
	ProviderTransID  string    `json:"provider_trans_id,omitempty"`  // Provider's transaction identifier
	PaymentMethodID  uuid.UUID `json:"payment_method_id,omitempty"`  // Actual payment method used
	TransTime        string    `json:"trans_time,omitempty"`         // Transaction timestamp
	AccTransactionID uuid.UUID `json:"acc_transaction_id,omitempty"` // Accounting transaction reference
	// Payment Request relationship
	// Reference to payment request if this intent originated from a P2P request
	PaymentRequestID uuid.UUID `json:"payment_request_id,omitempty"`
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
	// Customer contains payer information
	Customer Customer `json:"customer,omitempty"`
	// PaymentMethodList specifies allowed payment methods for this intent
	// Example: [CBE, TELEBIRR, AWASH]
	PaymentMethodList []uuid.UUID `json:"payment_method_list,omitempty"`
	// SplitPaymentRules defines how to distribute the payment amount when split
	SplitPaymentRules []CreateSplitPaymentRule `json:"split_payment_rules,omitempty"`
	// WalletID identifies the wallet to be used for the payment
	WalletID uuid.UUID        `json:"wallet_id,omitempty"`
	Channel  constant.Channel `json:"channel"`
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

type ConfirmPaymentIntent struct {
	PaymentMethod string `json:"payment_method" form:"payment_method" example:"550e8400-e29b-41d4-a716-446655440001"`
	// DiscountCode a code to apply discount
	DiscountCode string `json:"discount_code,omitempty" form:"discount_code" example:"seifu@2fcapital"`

	// Customer Bank Account Number
	AccountNumber string `json:"account_number,omitempty" example:"1000928987333"`
	// OTP
	OTP string `json:"otp,omitempty"            example:"123456"`
}

func (c ConfirmPaymentIntent) Validate(pm PaymentMethod) error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.PaymentMethod,
			validation.Required.Error("payment method is required"),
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

// SubscriptionWithPlan represents a user subscription with detailed plan information
// Used specifically for transaction listing to show subscription and plan details
type SubscriptionWithPlan struct {
	// Unique identifier for the subscription
	ID uuid.UUID `json:"id,omitempty"`
	// Unique identifier for the customer
	CustomerID uuid.UUID `json:"customer_id,omitempty"`
	// Unique identifier for the price
	PriceID uuid.UUID `json:"price_id,omitempty"`
	// Status of the subscription
	Status constant.Status `json:"status,omitempty"`
	// Timestamp of the last payment
	LastPaid time.Time `json:"last_paid,omitempty"`
	// Timestamp of the expected next payment
	NextPaymentExpected time.Time `json:"next_payment_expected,omitempty"`
	// Total cycles paid for the subscription
	TotalCyclesPaid int64 `json:"total_cycles_paid,omitempty"`
	// Start date of the current subscription period
	CurrentPeriodStart time.Time `json:"current_period_start,omitempty"`
	// End date of the current subscription period
	CurrentPeriodEnd time.Time `json:"current_period_end,omitempty"`
	// Start date of the trial period
	TrialStart time.Time `json:"trial_start,omitempty"`
	// End date of the trial period
	TrialEnd time.Time `json:"trial_end,omitempty"`
	// Third-party identifier for the subscription
	ThirdPartyID string `json:"third_party_id,omitempty"`
	// Timestamp when the subscription was created
	CreatedAt time.Time `json:"created_at,omitempty"`
	// Timestamp when the subscription was last updated
	UpdatedAt time.Time `json:"updated_at,omitempty"`
	// Plan details containing product and price information
	Plan *PlanWithPrice `json:"plan,omitempty"`
}

// PlanWithPrice represents a product plan with its pricing details
type PlanWithPrice struct {
	// Unique identifier for the product
	ID uuid.UUID `json:"id,omitempty"`
	// Name of the product
	Name string `json:"name,omitempty"`
	// Description of the product
	Description string `json:"description,omitempty"`
	// Unique identifier for the merchant
	MerchantID uuid.UUID `json:"merchant_id,omitempty"`
	// Picture URL of the product
	PictureURL string `json:"picture_url,omitempty"`
	// Amount of the product (for one-time products)
	Amount decimal.Decimal `json:"amount,omitempty"`
	// Type of the product (ONETIME or RECURRING)
	Type constant.ProductType `json:"type,omitempty"`
	// Status of the product
	Status constant.Status `json:"status,omitempty"`
	// Timestamp when the product was created
	CreatedAt time.Time `json:"created_at,omitempty"`
	// Timestamp when the product was last updated
	UpdatedAt time.Time `json:"updated_at,omitempty"`
	// Price configuration for recurring products
	Price *PriceDetails `json:"price,omitempty"`
}

// PriceDetails represents pricing information for a plan
type PriceDetails struct {
	// Unique identifier for the price
	ID uuid.UUID `json:"id,omitempty"`
	// Name of the price configuration
	Name string `json:"name,omitempty"`
	// Amount for the price configuration
	Amount decimal.Decimal `json:"amount,omitempty"`
	// Unique identifier for the currency
	CurrencyID uuid.UUID `json:"currency_id,omitempty"`
	// Frequency of the billing cycle
	Frequency constant.Frequency `json:"frequency,omitempty"`
	// Frequency interval for billing
	FrequencyInterval int64 `json:"frequency_interval,omitempty"`
	// Recurring cycle count
	RecurringCycle int64 `json:"recurring_cycle,omitempty"`
	// Description of the price configuration
	Description string `json:"description,omitempty"`
	// Status of the price configuration
	Status constant.Status `json:"status,omitempty"`
	// Timestamp when the price was created
	CreatedAt time.Time `json:"created_at,omitempty"`
	// Timestamp when the price was last updated
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

// PaymentIntentWithDetails represents a comprehensive payment intent with all related entities
type PaymentIntentWithDetails struct {
	PaymentIntent PaymentIntent `json:"payment_intent,omitempty"`
	// Related entities based on payment type
	PaymentMethod   *PaymentMethod        `json:"payment_method,omitempty"`   // Payment method details with logo
	Subscription    *SubscriptionWithPlan `json:"subscription,omitempty"`     // For recurring payments with plan details
	BillShare       *BillShare            `json:"bill_share,omitempty"`       // For P2P bill sharing
	PaymentLink     *PaymentLink          `json:"payment_link,omitempty"`     // For payment link usage
	PayerUser       *UserInfo             `json:"payer_user,omitempty"`       // Payer user details (for P2P/topup)
	ParticipantUser *UserInfo             `json:"participant_user,omitempty"` // Participant user details (for P2P)
}

// CreateP2PPaymentIntent represents a peer-to-peer payment intent for bill sharing

type CreateP2PPaymentIntent struct {
	ID                  uuid.UUID              `json:"id,omitempty"`
	ThirdPartyPaymentID string                 `json:"third_party_payment_id,omitempty"`
	PaymentType         constant.PaymentType   `json:"payment_type,omitempty"`
	Amount              decimal.Decimal        `json:"amount,omitempty"`
	Status              constant.Status        `json:"status,omitempty"`
	ReasonFailed        string                 `json:"reason_failed,omitempty"`
	CurrencyID          uuid.UUID              `json:"currency_id,omitempty"`
	CallBackURL         string                 `json:"call_back_url,omitempty"`
	ReturnURL           string                 `json:"return_url,omitempty"`
	Description         string                 `json:"description,omitempty"`
	Extra               map[string]interface{} `json:"extra,omitempty"`
	BillRefNO           string                 `json:"bill_ref_no,omitempty"`
	ConfigVersion       int32                  `json:"config_version,omitempty"`
	ProviderCut         decimal.Decimal        `json:"provider_cut,omitempty"`
	PaymentMethodList   []uuid.UUID            `json:"payment_method_list,omitempty"`
	// P2P specific fields
	PayerUserID       string    `json:"payer_user_id"`            // SSO ID of the person receiving the money
	ParticipantUserID string    `json:"participant_user_id"`      // SSO ID of the person paying
	ParticipantPhone  string    `json:"participant_phone"`        // Phone number of the participant
	BillShareID       uuid.UUID `json:"bill_share_id,omitempty"`  // Reference to the bill share
	ParticipantID     uuid.UUID `json:"participant_id,omitempty"` // Reference to the participant record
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

type SplitGraphEntry struct {
	Period      time.Time       `json:"period"`
	MainEarning decimal.Decimal `json:"main_earning"`
}

type SplitComparisonSummary struct {
	CurrentEarning  decimal.Decimal `json:"current_earning"`
	PreviousEarning decimal.Decimal `json:"previous_earning"`
	Diff            int32           `json:"diff"`
	PercentGrowth   decimal.Decimal `json:"percent_growth"`
}

type ActiveSubMerchant struct {
	MerchantID   uuid.UUID `json:"merchant_id"`
	Name         string    `json:"name"`
	Email        string    `json:"email"`
	PhoneNumber  string    `json:"phone_number"`
	MerchantName string    `json:"merchant_name"`
}

type SplitDashboardResponse struct {
	GraphEntries            []SplitGraphEntry      `json:"graph_entries"`
	Summary                 SplitComparisonSummary `json:"summary"`
	ActiveSubMerchantsCount int64                  `json:"active_sub_merchants_count"`
	ActiveSubMerchants      []ActiveSubMerchant    `json:"active_sub_merchants"`
}

type SplitDashboardQuery struct {
	PeriodType        constant.Frequency `form:"period"`
	CurrentStartDate  time.Time          `form:"current_start"`
	CurrentEndDate    time.Time          `form:"current_end"`
	PreviousStartDate time.Time          `form:"previous_start"`
	PreviousEndDate   time.Time          `form:"previous_end"`
}

func (s *SplitDashboardQuery) Validate() error {
	return validation.ValidateStruct(s,

		validation.Field(&s.PeriodType,
			validation.Required.Error("period type is required"),
			validation.In(constant.FrequencyDaily, constant.FrequencyMonthly, constant.FrequencyYearly).
				Error("period type must be one of: daily,weekly, monthly, yearly"),
		),

		validation.Field(&s.CurrentStartDate,
			validation.Required.Error("current_start is required"),
		),
		validation.Field(&s.CurrentStartDate,
			validation.Required.Error("current end date is required"),
			validation.By(func(_ any) error {
				if s.CurrentStartDate.After(s.CurrentEndDate) {
					return fmt.Errorf("current start_date_ cannot be after current end_date")
				}

				return nil
			}),
		),

		validation.Field(&s.PreviousStartDate,
			validation.Required.Error("previous start date is required"),
		),
		validation.Field(&s.PreviousEndDate,
			validation.Required.Error("previous end date is required"),
			validation.By(func(_ any) error {
				if s.PreviousStartDate.After(s.PreviousEndDate) {
					return fmt.Errorf("previous start date cannot be after previous end date")
				}

				return nil
			}),
		),
	)
}

// PaymentProcessResponse provides a consistent, production-ready response structure
// for all payment confirmation methods, ensuring clear frontend handling instructions
type PaymentProcessResponse struct {
	// PaymentID is the unique identifier for this payment intent
	PaymentID uuid.UUID `json:"payment_id"`
	// Type indicates how the frontend should handle this response
	Type constant.PaymentResponseType `json:"type"`
	// RedirectURL is populated when Type is "redirect" - frontend should redirect here
	RedirectURL *string `json:"redirect_url,omitempty"`
	// ConfirmationData contains payment confirmation details when Type is "confirmation"
	ConfirmationData interface{} `json:"confirmation_data,omitempty"`
	// Message provides human-readable information for the frontend
	Message string `json:"message"`
	// ProviderData contains the raw provider response for debugging/logging
	// This should not be used by frontend for business logic
	ProviderData interface{} `json:"provider_data,omitempty"`
	// Success indicates if the operation was successful
	Success bool `json:"success"`
}
