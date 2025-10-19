package enatbank

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type WebPay struct {
	MerchantCode    string          `json:"merchant_code"`
	TransactionID   uuid.UUID       `json:"transaction_id" gorm:"default:gen_random_uuid()"`
	OrderID         string          `json:"order_id"`
	PhoneNumber     string          `json:"phone_number"`
	ConversationID  string          `json:"conversation_id"`
	Amount          decimal.Decimal `json:"amount"`
	FacilitationFee decimal.Decimal `json:"facilitation_fee,omitempty"`
	Currency        string          `json:"currency,omitempty"`
	TransDateTime   string          `json:"transdatetime"` //nolint:tagliatelle
	TransactionType string          `json:"transaction_type,omitempty"`
	ReturnURL       string          `json:"return_url"`
	Remark          string          `json:"remark"`
	Status          string          `json:"status"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

func (w WebPay) Validate() error {
	return validation.ValidateStruct(&w,
		validation.Field(&w.MerchantCode, validation.Required, is.UUID.Error("ID Must be type of a valid UUID")),
		validation.Field(&w.TransactionID, validation.Required),
		validation.Field(&w.OrderID, validation.Required),
		validation.Field(&w.PhoneNumber, validation.Required),
		validation.Field(&w.ConversationID, validation.Required),
		validation.Field(&w.Amount, validation.Required),
		validation.Field(&w.FacilitationFee, validation.Required),

		validation.Field(&w.Currency, validation.Required),
		validation.Field(&w.TransDateTime, validation.Required),
		validation.Field(&w.TransactionType, validation.Required),
		validation.Field(&w.ReturnURL, validation.Required),
		validation.Field(&w.Status, validation.Required),
	)
}

type WebPayResponse struct {
	URL              string `json:"url"`
	ErrorCode        int    `json:"error_code"`
	ErrorDescription string `json:"error_description"`
}

type WebPayConfirmation struct {
	MobileNumber     string          `json:"mobile_number"`
	OrderID          string          `json:"order_id"`
	ConversationID   string          `json:"conversation_id"`
	Amount           decimal.Decimal `json:"amount"`
	TransDateTime    string          `json:"trans_date_time"`
	ErrorCode        string          `json:"error_code"`
	ErrorDescription string          `json:"error_description"`
}

type WebPayConfirmationResponse struct {
	AcknowledgementID uuid.UUID `json:"acknowledgement_id"`
}
