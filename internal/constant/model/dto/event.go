package dto

import (
	"paymentgateway/internal/constant"
	"time"

	"github.com/shopspring/decimal"
)

type StatusResult struct {
	Source string
	Type   string
}

type Event struct {
	// Source represents the the source of web hook
	Source string `json:"source"`
	// Type represents a brief description what the event is for
	Type string `json:"type"`
	// PaymentType indicates the type of payment, which can be "RECURRING", "ONETIME", or "BILLER"
	PaymentType string `json:"payment_type"`
	// MerchantName represents the name of the merchant receiving the callback notification
	MerchantName string `json:"merchant_name"`
	// ID represents call back ID
	ID string `json:"id"`
	//CreatedAt represents when the call back was created
	CreatedAt time.Time `json:"created_at"`
	// Data Represents the actual payload
	Data EventPayload `json:"data"`
	// LiveMode indicate the event environment test/production
	Livemode bool `json:"livemode"`
}

type EventPayload struct {
	// Metadata holds additional info regarding the event
	Metadata Metadata `json:"metadata"`
	// Price holds the price config if the customer subscribed
	Price *Price `json:"price,omitempty"`
	// Customer holds the customer info for the specific merchant
	Customer *Customer `json:"customer"`
	// Confirmation
	Confirmation *Confirmation `json:"confirmation,omitempty"`
	// CancellationDetails hold the user feed back for their cancellation
	CancellationDetails *CancellationDetails `json:"cancellation_details,omitempty"`
	// Discount holds the discount info for the specific payment
	Discount *Discount `json:"discount,omitempty"`
}

type Metadata struct {
}

type Confirmation struct {
	ThirdPartyRefID    string                 `json:"third_party_ref_id,omitempty"`
	PaymentIntentID    string                 `json:"payment_intent_id,omitempty"`
	UserSubscriptionID string                 `json:"user_subscription_id,omitempty"`
	PaymentMethods     []string               `json:"payment_methods,omitempty"`
	TransactionRefID   []string               `json:"transaction_ref_id,omitempty"`
	SplitBill          constant.StatusBool    `json:"split_bill,omitempty"`
	ReceiptID          string                 `json:"receipt_id"`
	Status             string                 `json:"status"`
	Amount             decimal.Decimal        `json:"amount"`
	PaidAt             time.Time              `json:"paid_at"`
	CreatedAt          time.Time              `json:"created_at"`
	Channel            string                 `json:"channel"`
	Currency           Currency               `json:"currency"`
	ReasonFailed       string                 `json:"reason_failed,omitempty"`
	Extra              map[string]interface{} `json:"extra,omitempty"`
}

type CancellationDetails struct {
	// CancelAt represent the time we received a cancellation request
	CancelAt time.Time `json:"cancel_at"`
	// CancelAtPeriodEnd represents if the subscription will be cancelled immediately
	// or when the user subscription current end date is reached
	CancelAtPeriodEnd string `json:"cancel_at_period_end"`
	// CancellationDetails represents the customer reason on why he cancelled the subscription
	CancellationDetails FeedBack `json:"cancellation_details"`
}

// FeedBack represents the cancellation details provided by the user.
type FeedBack struct {
	// Feedback regarding the cancellation.
	Feedback string `json:"feedback" example:"Cancellation feedback from the user"`
	// Reason for the cancellation.
	Reason string `json:"reason" example:"Product no longer needed"`
}
