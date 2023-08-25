package dto

import (
	"time"

	"github.com/shopspring/decimal"
)

type Event struct {
	// Source represents the the source of web hook
	Source string `json:"source"`
	// Type represents a brief description what the event is for
	Type string `json:"type"`
	// ID represents event ID
	ID string `json:"id"`
	// Data Represents the actual payload
	Data EventPayload `json:"data"`
	// LiveMode indicate the event environment test/production
	Livemode bool `json:"livemode"`
}

type EventPayload struct {
	// Metadata holds additional info regarding the event
	Metadata Metadata `json:"metadata"`
	// Price holds the price config if the customer subscribed
	Price *Price `json:"price"`
	// Customer holds the customer info for the specific merchant
	Customer *Customer `json:"customer"`
	// Confirmation
	Confirmation Confirmation `json:"confirmation"`
	// CancellationDetails hold the user feed back for their cancellation
	CancellationDetails CancellationDetails `json:"cancellation_details"`
}

type Metadata struct {
}

type Confirmation struct {
	ThirdPartyRefID      string          `json:"third_party_ref_id"`
	PaymentIntentID      string          `json:"payment_intent_id"`
	UserSubscriptionID   string          `json:"user_subscription_id"`
	TransactionRefID     []string        `json:"transaction_ref_id"`
	Status               string          `json:"status"`
	ReceiptID            string          `json:"receipt_id"`
	Amount               decimal.Decimal `json:"amount"`
	Message              string          `json:"message"`
	BalanceTransactionID string          `json:"balance_transaction_id"`
	PaidAt               time.Time       `json:"paid_at"`
	CreatedAt            time.Time       `json:"created_at"`
	Channel              string          `json:"channel"`
	Currency             string          `json:"currency"`
	ReasonFailed         string          `json:"reason_failed"`
}

type CancellationDetails struct {
	// CancelAt represent the time we received a cancellation request
	CancelAt time.Time `json:"cancel_at"`
	// CancelAtPeriodEnd represents if the subscription will be cancelled immediately
	// or when the user subscription current end date is reached
	CancelAtPeriodEnd bool `json:"cancel_at_period_end"`
	// CancellationDetails represents the customer reason on why he cancelled the subscription
	CancellationDetails CancellationDetailsFromUser `json:"cancellation_details"`
}

type CancellationDetailsFromUser struct {
	Comment  string `json:"comment"`
	Feedback string `json:"feedback"`
	Reason   string `json:"reason"`
}
