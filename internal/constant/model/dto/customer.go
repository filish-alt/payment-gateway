package dto

import (
	"fmt"
	"paymentgateway/internal/constant"
	"time"

	"github.com/dongri/phonenumber"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Customer represents a customer entity.
type Customer struct {
	// Unique identifier for the customer.
	ID uuid.UUID `json:"id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001" format:"uuid"`
	// Unique identifier for the merchant associated with the customer.
	MerchantID uuid.UUID `json:"merchant_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440002" format:"uuid"`
	// Full name of the customer.
	FullName string `json:"full_name,omitempty" example:"John Doe"`
	// Phone number of the customer.
	PhoneNumber string `json:"phone_number,omitempty" example:"+1234567890"`
	// Email address of the customer.
	Email string `json:"email,omitempty" example:"john.doe@example.com"`
	// Status of the customer.
	// * ACTIVE
	// * INACTIVE
	Status constant.Status `json:"status,omitempty" example:"active"`
	// Timestamp when the customer was created.
	CreatedAt time.Time `json:"created_at,omitempty" example:"2023-09-11T14:30:00Z" format:"date-time"`
	// Timestamp when the customer was last updated.
	UpdatedAt time.Time `json:"updated_at,omitempty" example:"2023-09-12T10:15:00Z" format:"date-time"`
}

func ValidatePhone(phone any) error {
	str := phonenumber.Parse(fmt.Sprintf("%v", phone), "ET")
	if str == "" {
		return fmt.Errorf("invalid phone number")
	}

	return nil
}

type CustomerList struct {
	// Unique identifier for the customer
	ID uuid.UUID `json:"id" example:"550e8400-e29b-41d4-a716-446655440000" format:"uuid"`
	// Full name of the customer
	FullName string `json:"full_name" example:"John Doe"`
	// Phone number of the customer
	PhoneNumber string `json:"phone_number" example:"+1234567890"`
	// Email address of the customer
	Email string `json:"email" example:"john.doe@example.com"`
	// Status of the customer (active, inactive)
	Status constant.Status `json:"status" example:"active"`
	// Timestamp when the customer was created
	CreatedAt time.Time `json:"created_at" example:"2023-09-11T14:30:00Z" format:"date-time"`
	// Timestamp when the customer was last updated
	UpdatedAt time.Time `json:"updated_at" example:"2023-09-11T15:45:00Z" format:"date-time"`
	// Merchant associated with the customer
	Merchant Merchant `json:"merchant"`
}

type CustomerConsent struct {
	OTP           string `json:"otp,omitempty"`
	AccountNumber string `json:"account_number,omitempty"`
}

type ValidateCustomerConsent struct {
	AccountNumber   string    `json:"account_number,omitempty"`
	PaymentMethodID uuid.UUID `json:"payment_method_id,omitempty"`
}

func (c ValidateCustomerConsent) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.AccountNumber,
			validation.Required.Error("account number is required"),
		),
		validation.Field(&c.PaymentMethodID,
			validation.Required.Error("payment method id is required"),
			validation.By(func(value interface{}) error {
				if v, ok := value.(uuid.UUID); !ok || v == uuid.Nil {
					return fmt.Errorf("payment method cannot be null")
				}

				return nil
			}),
		),
	)
}

// GetActiveSubscribersMetricsParams defines the input parameters for
// querying active subscriber metrics across two time windows.
type GetActiveSubscribersMetricsParams struct {
	// MerchantID is the unique identifier for the merchant.
	MerchantID uuid.UUID `json:"merchant_id"`

	// CurrWindowStart is the start of the current analysis window.
	CurrWindowStart time.Time `json:"curr_window_start"`

	// CurrWindowEnd is the end of the current analysis window.
	CurrWindowEnd time.Time `json:"curr_window_end"`

	// PrevWindowStart is the start of the previous comparison window.
	PrevWindowStart time.Time `json:"prev_window_start"`

	// PrevWindowEnd is the end of the previous comparison window.
	PrevWindowEnd time.Time `json:"prev_window_end"`
}

// GetActiveSubscribersMetrics defines the result of the active subscriber
// metrics query, including counts and differences.
type GetActiveSubscribersMetrics struct {
	// CountCurrent is the number of active subscribers in the current window.
	CountCurrent int64 `json:"count_current"`

	// CountPrevious is the number of active subscribers in the previous window.
	CountPrevious int64 `json:"count_previous"`

	// Diff is the absolute difference between current and previous counts.
	Diff int32 `json:"diff"`

	// PctDiff is the percentage difference.
	PctDiff float64 `json:"pct_diff,omitempty"`
}

// GetActiveSubscribersMetricsRequest is the payload for fetching
// active subscriber metrics over two arbitrary windows.
type GetActiveSubscribersMetricsRequest struct {
	// Interval must equal the number of whole days between each window's Start and End.
	Interval int `json:"interval" binding:"required"`

	// Current is the “current” comparison window.
	Current Window `json:"current"  binding:"required"`

	// Previous is the “previous” comparison window.
	Previous Window `json:"previous" binding:"required"`
}

// ActiveSubscribersMetricsQuery holds the five query params for the GET.
type ActiveSubscribersMetricsQuery struct {
	Interval        int       `form:"interval" binding:"required"`
	CurrWindowStart time.Time `form:"curr_window_start" time_format:"2006-01-02T15:04:05Z07:00" swaggertype:"string"`
	CurrWindowEnd   time.Time `form:"curr_window_end" time_format:"2006-01-02T15:04:05Z07:00" swaggertype:"string"`
	PrevWindowStart time.Time `form:"prev_window_start" time_format:"2006-01-02T15:04:05Z07:00" swaggertype:"string"`
	PrevWindowEnd   time.Time `form:"prev_window_end" time_format:"2006-01-02T15:04:05Z07:00" swaggertype:"string"`
}

// ToRequest converts the bound query into your existing request DTO.
func (q ActiveSubscribersMetricsQuery) ToRequest() GetActiveSubscribersMetricsRequest {
	return GetActiveSubscribersMetricsRequest{
		Interval: q.Interval,
		Current: Window{
			Start: q.CurrWindowStart,
			End:   q.CurrWindowEnd,
		},
		Previous: Window{
			Start: q.PrevWindowStart,
			End:   q.PrevWindowEnd,
		},
	}
}

// GetActiveSubscribersMetricsResponse is returned on success,
// echoing back the windows plus the metric counts & diffs.
type GetActiveSubscribersMetricsResponse struct {
	CountCurrent  int64   `json:"count_current"`
	CountPrevious int64   `json:"count_previous"`
	Diff          int64   `json:"diff"`
	PctDiff       float64 `json:"pct_diff,omitempty"`

	Interval int    `json:"interval"`
	Current  Window `json:"current"`
	Previous Window `json:"previous"`
}

// Validate checks the window invariants on the request.
func (r GetActiveSubscribersMetricsRequest) Validate() error {
	// Basic required-field checks
	if err := validation.ValidateStruct(&r,
		validation.Field(&r.Interval, validation.Required.Error("interval is required")),
		validation.Field(&r.Current, validation.Required),
		validation.Field(&r.Previous, validation.Required),
	); err != nil {
		return err
	}

	// Validate start before end for both windows
	if r.Current.Start.After(r.Current.End) || r.Current.Start.Equal(r.Current.End) {
		return fmt.Errorf("current window start must be before end")
	}

	if r.Previous.Start.After(r.Previous.End) || r.Previous.Start.Equal(r.Previous.End) {
		return fmt.Errorf("previous window start must be before end")
	}

	// Compute day diffs
	currDays := int(r.Current.End.Sub(r.Current.Start).Hours() / 24)
	prevDays := int(r.Previous.End.Sub(r.Previous.Start).Hours() / 24)

	if currDays <= 0 {
		return fmt.Errorf("current window must span at least 1 day")
	}

	if prevDays <= 0 {
		return fmt.Errorf("previous window must span at least 1 day")
	}
	// commented out to allow unequal spans (e.g. month comparisons)
	// if r.Interval != currDays || r.Interval != prevDays {
	// 	return fmt.Errorf("interval (%d) must equal days between windows (current=%d, previous=%d)",
	// 		r.Interval, currDays, prevDays)
	// }

	// Ensure previous ends on or before current starts
	if r.Previous.End.After(r.Current.Start) {
		return fmt.Errorf("previous window must end at or before current window start")
	}

	return nil
}

// GetIncomingCustomerMetricsParams defines the input parameters for
// querying incoming customer metrics across two time windows.
type GetIncomingCustomerMetricsParams struct {
	// MerchantID is the unique identifier for the merchant.
	MerchantID uuid.UUID `json:"merchant_id"`

	// CurrWindowStart is the start of the current analysis window.
	CurrWindowStart time.Time `json:"curr_window_start"`

	// CurrWindowEnd is the end of the current analysis window.
	CurrWindowEnd time.Time `json:"curr_window_end"`

	// PrevWindowStart is the start of the previous comparison window.
	PrevWindowStart time.Time `json:"prev_window_start"`

	// PrevWindowEnd is the end of the previous comparison window.
	PrevWindowEnd time.Time `json:"prev_window_end"`
}

// GetIncomingCustomerMetrics defines the result of the incoming customer
// metrics query, including counts and differences.
type GetIncomingCustomerMetrics struct {
	// CountCurrent is the number of incoming customers in the current window.
	CountCurrent int64 `json:"count_current"`

	// CountPrevious is the number of incoming customers in the previous window.
	CountPrevious int64 `json:"count_previous"`

	// Diff is the absolute difference between current and previous counts.
	Diff int32 `json:"diff"`

	// PctDiff is the percentage difference; can be nil if CountPrevious is zero.
	PctDiff float64 `json:"pct_diff,omitempty"`
}

// Window defines a half‐open time interval [Start, End).
type Window struct {
	// Start is the inclusive lower bound of the window.
	Start time.Time `json:"start" binding:"required"`
	// End is the exclusive upper bound of the window.
	End time.Time `json:"end"   binding:"required"`
}

// GetIncomingCustomerMetricsRequest is the payload for fetching
// incoming customer metrics over two arbitrary windows.
type GetIncomingCustomerMetricsRequest struct {
	// Interval must equal the number of whole days between each window's Start and End.
	Interval int `json:"interval" binding:"required"`

	// Current is the “current” comparison window.
	Current Window `json:"current"  binding:"required"`

	// Previous is the “previous” comparison window.
	Previous Window `json:"previous" binding:"required"`
}

// IncomingCustomerMetricsQuery holds the five query params for the GET.
type IncomingCustomerMetricsQuery struct {
	Interval        int       `form:"interval" binding:"required"`
	CurrWindowStart time.Time `form:"curr_window_start" time_format:"2006-01-02T15:04:05Z07:00" swaggertype:"string"`
	CurrWindowEnd   time.Time `form:"curr_window_end" time_format:"2006-01-02T15:04:05Z07:00" swaggertype:"string"`
	PrevWindowStart time.Time `form:"prev_window_start" time_format:"2006-01-02T15:04:05Z07:00" swaggertype:"string"`
	PrevWindowEnd   time.Time `form:"prev_window_end" time_format:"2006-01-02T15:04:05Z07:00" swaggertype:"string"`
}

// ToRequest converts the bound query into your existing request DTO.
func (q IncomingCustomerMetricsQuery) ToRequest() GetIncomingCustomerMetricsRequest {
	return GetIncomingCustomerMetricsRequest{
		Interval: q.Interval,
		Current: Window{
			Start: q.CurrWindowStart,
			End:   q.CurrWindowEnd,
		},
		Previous: Window{
			Start: q.PrevWindowStart,
			End:   q.PrevWindowEnd,
		},
	}
}

// GetIncomingCustomerMetricsResponse is returned on success,
// echoing back the windows plus the metric counts & diffs.
type GetIncomingCustomerMetricsResponse struct {
	CountCurrent  int64   `json:"count_current"`
	CountPrevious int64   `json:"count_previous"`
	Diff          int64   `json:"diff"`
	PctDiff       float64 `json:"pct_diff,omitempty"`

	Interval int    `json:"interval"`
	Current  Window `json:"current"`
	Previous Window `json:"previous"`
}

func (r GetIncomingCustomerMetricsRequest) Validate() error {
	// Basic required-field checks
	if err := validation.ValidateStruct(&r,
		validation.Field(&r.Interval, validation.Required.Error("interval is required")),
		validation.Field(&r.Current, validation.Required),
		validation.Field(&r.Previous, validation.Required),
	); err != nil {
		return err
	}

	// Validate start before end for both windows
	if r.Current.Start.After(r.Current.End) || r.Current.Start.Equal(r.Current.End) {
		return fmt.Errorf("current window start must be before end")
	}

	if r.Previous.Start.After(r.Previous.End) || r.Previous.Start.Equal(r.Previous.End) {
		return fmt.Errorf("previous window start must be before end")
	}

	// Compute day diffs
	currDays := int(r.Current.End.Sub(r.Current.Start).Hours() / 24)
	prevDays := int(r.Previous.End.Sub(r.Previous.Start).Hours() / 24)

	if currDays <= 0 {
		return fmt.Errorf("current window must span at least 1 day")
	}

	if prevDays <= 0 {
		return fmt.Errorf("previous window must span at least 1 day")
	}
	// commented it because to support month comparison example 1-28 days vs 1-31 days
	// if r.Interval != currDays || r.Interval != prevDays {
	// 	return fmt.Errorf("interval (%d) must equal days between start/end of both windows (got current=%d, previous=%d)",
	// 		r.Interval, currDays, prevDays)
	// }

	// Allow previous.End == current.Start
	if r.Previous.End.After(r.Current.Start) {
		return fmt.Errorf("previous window must end at or before current window start")
	}

	return nil
}

// TopSpendingCustomersQueryParams defines the query parameters
// for fetching the top spending customers.
//
// Fields:
//   - PaymentType: Filter by payment type (optional).
//   - Page: Page number for pagination (optional).
//   - PerPage: Number of items per page (optional).
//   - StartTime: Start of the date range filter (required).
//   - EndTime: End of the date range filter (required, must be after StartTime).
type TopSpendingCustomersQueryParams struct {
	PaymentType string    `form:"payment_type"` // Optional filter for payment type
	Page        int       `form:"page"`         // Optional page number for pagination
	PerPage     int       `form:"per_page"`     // Optional number of items per page
	StartTime   time.Time `form:"start_time"`   // Required: start of the time range
	EndTime     time.Time `form:"end_time"`     // Required: end of the time range
}

// Validate checks that the required query parameters are valid.
func (q TopSpendingCustomersQueryParams) Validate() error {
	return validation.ValidateStruct(&q,
		validation.Field(&q.StartTime,
			validation.Required.Error("start_time is required"),
		),
		validation.Field(&q.EndTime,
			validation.Required.Error("end_time is required"),
			validation.By(func(value interface{}) error {
				endTime, ok := value.(time.Time)
				if !ok {
					return fmt.Errorf("invalid end_time value")
				}

				if !endTime.After(q.StartTime) {
					return fmt.Errorf("end_time must be after start_time")
				}

				return nil
			}),
		),
	)
}

// GetTopSpendingCustomersRow represents a customer's spending summary for reporting
type GetTopSpendingCustomersRow struct {
	Customer
	// Sum of all successful payments in ETB
	TotalSpending decimal.Decimal `json:"total_spending"`
	// UTC timestamp of most recent successful payment
	LastPurchase time.Time `json:"last_purchase"`
}

// ////////
// PaymentTypeSummaryByMerchantParams contains parameters for fetching payment summary
type PaymentTypeSummaryByMerchantParams struct {
	MerchantID      uuid.UUID `json:"merchant_id"`
	CurrWindowStart time.Time `json:"curr_window_start"`
	CurrWindowEnd   time.Time `json:"curr_window_end"`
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

// PaymentTypeSummaryByMerchantRequest defines the request payload
type PaymentTypeSummaryByMerchantRequest struct {
	Current Window `json:"current" binding:"required"`
}

// PaymentTypeSummaryByMerchantQuery defines the query parameters
type PaymentTypeSummaryByMerchantQuery struct {
	CurrWindowStart time.Time `form:"curr_window_start" time_format:"2006-01-02T15:04:05Z07:00" binding:"required"`
	CurrWindowEnd   time.Time `form:"curr_window_end" time_format:"2006-01-02T15:04:05Z07:00" binding:"required"`
}

// Convert query to request
func (q PaymentTypeSummaryByMerchantQuery) ToRequest() PaymentTypeSummaryByMerchantRequest {
	return PaymentTypeSummaryByMerchantRequest{
		Current: Window{
			Start: q.CurrWindowStart,
			End:   q.CurrWindowEnd,
		},
	}
}

// PaymentTypeSummaryByMerchantResponse defines the API response
type PaymentTypeSummaryByMerchantResponse struct {
	CurrentWindow Window             `json:"current_window"`
	Summary       PaymentTypeSummary `json:"summary"`
}

// Validate ensures the payment summary request has valid time windows
func (r PaymentTypeSummaryByMerchantRequest) Validate() error {
	// Zero-value check for time fields (required validation)
	if r.Current.Start.IsZero() {
		return fmt.Errorf("current window start time is required")
	}
	if r.Current.End.IsZero() {
		return fmt.Errorf("current window end time is required")
	}

	// Validate time ordering
	if r.Current.Start.After(r.Current.End) {
		return fmt.Errorf("current window start must be before end")
	}
	if r.Current.Start.Equal(r.Current.End) {
		return fmt.Errorf("current window start and end cannot be equal")
	}

	return nil
}
