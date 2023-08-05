package enatbank

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/is"
	"github.com/gofrs/uuid"
	"github.com/shopspring/decimal"
)

type EnatBankPay struct {
	MerchantCode    string          `json:"merchant_code"`
	TransactionID   uuid.UUID       `json:"transaction_id" gorm:"default:gen_random_uuid()"`
	OrderID         uuid.UUID       `json:"order_id"`
	MobileNumber    string          `json:"phone_number"`
	ConversationID  string          `json:"conversation_id"`
	Amount          decimal.Decimal `json:"amount"`
	FacilitationFee decimal.Decimal `json:"facilitation_fee,omitempty"`
	Currency        string          `json:"currency,omitempty"`
	TransDateTime   string          `json:"transdatetime"`
	TransactionType string          `json:"transaction_type,omitempty"`
	ReturnURL       string          `json:"return_url"`
	Remark          string          `json:"remark"`
	TransStatus     string          `json:"status"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

func (c EnatBankPay) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.MerchantCode, validation.Required, is.UUID.Error("ID Must be type of a valid UUID")),
		validation.Field(&c.TransactionID, validation.Required),
		validation.Field(&c.OrderID, validation.Required),
		validation.Field(&c.MobileNumber, validation.Required),
		validation.Field(&c.ConversationID, validation.Required),
		validation.Field(&c.Amount, validation.Required),
		validation.Field(&c.FacilitationFee, validation.Required),

		validation.Field(&c.Currency, validation.Required),
		validation.Field(&c.TransDateTime, validation.Required),
		validation.Field(&c.TransactionType, validation.Required),
		validation.Field(&c.ReturnURL, validation.Required),
		validation.Field(&c.TransStatus, validation.Required),
	)
}

type EnatBankPayResponse struct {
	URL              string `json:"url"`
	ErrorCode        int    `json:"error_code"`
	ErrorDescription string `json:"error_description"`
}
type EnatBankPayConfirmation struct {
	MobileNumber     string          `json:"mobile_number"`
	OrderId          string          `json:"order_id"`
	ConversationId   string          `json:"conversation_id"`
	Amount           decimal.Decimal `json:"amount"`
	TransDateTime    string          `json:"trans_date_time"`
	ErrorCode        string          `json:"error_code"`
	ErrorDescription string          `json:"error_description"`
}
