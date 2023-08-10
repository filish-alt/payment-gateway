package enatbank

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/shopspring/decimal"
)

// type EnatBankConfig struct {
// 	MerchantCode             string
// 	SubscriptionPath         string `json:"subscription_path"`
// 	BaseURL                  string
// 	TransactionAuthorization string
// }

// func (c *EnatBankConfig) Validate() error {
// 	return validation.ValidateStruct(&c,
// 		validation.Field(&c.BaseURL, validation.Required),
// 		validation.Field(&c.MerchantCode, validation.Required),
// 		validation.Field(&c.TransactionAuthorization, validation.Required),
// 		validation.Field(&c.SubscriptionPath, validation.Required),
// 	)
// }

type SubscriptionRequest struct {
	PhoneNumber      string          `json:"phone_number"`
	SubscriptionID   string          `json:"subscription_id"`
	MerchantCode     string          `json:"merchant_code"`
	ConversationID   string          `json:"conversation_id"`
	Frequency        string          `json:"frequency"`
	Amount           decimal.Decimal `json:"amount"`
	Currency         string          `json:"currency"`
	RequestDateTime  string          `json:"requestdatetime"`
	Remark           string          `json:"remark"`
	ReturnURL        string          `json:"return_url"`
	ServiceCode      string          `json:"service_code"`
	NumberOfDays     string          `json:"noofdays"`
	SubscriptionType string          `json:"subscription_type"`
	EffectiveDate    time.Time       `json:"effective_date"`
	NumberOfCycles   int             `json:"numberofcycles"`
}

func (c *SubscriptionRequest) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Amount, validation.Required),
		validation.Field(&c.ConversationID, validation.Required),
		validation.Field(&c.Currency, validation.Required),
		validation.Field(&c.EffectiveDate, validation.Required),
		validation.Field(&c.Frequency, validation.Required),
		validation.Field(&c.NumberOfCycles, validation.Required),
		validation.Field(&c.NumberOfDays, validation.Required),
		validation.Field(&c.PhoneNumber, validation.Required),
		validation.Field(&c.RequestDateTime, validation.Required),
		validation.Field(&c.ReturnURL, validation.Required),
		validation.Field(&c.ServiceCode, validation.Required),
		validation.Field(&c.SubscriptionID, validation.Required),
		validation.Field(&c.SubscriptionType, validation.Required),
	)
}

type EnatBankSubscriptionRespone struct {
	URL              string `json:"url"`
	ErrorCode        int    `json:"error_code"`
	ErrorDescription string `json:"error_desc"`
}
