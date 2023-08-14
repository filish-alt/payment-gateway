package enatbank

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/gofrs/uuid"
	"github.com/shopspring/decimal"
	"paymentgateway/platform/utils"
)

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
		validation.Field(&c.Amount, validation.Required.Error("Amount is required")),
		validation.Field(&c.ConversationID, validation.Required.Error("ConversationID is required")),
		validation.Field(&c.Currency, validation.Required.Error("Currency is required")),
		validation.Field(&c.EffectiveDate, validation.Required.Error("EffectiveDate is required")),
		validation.Field(&c.Frequency, validation.Required.Error("Frequency is required")),
		validation.Field(&c.NumberOfCycles, validation.Required.Error("NumberOfCycles is required")),
		validation.Field(&c.NumberOfDays, validation.Required.Error("Number of Days is required")),
		validation.Field(&c.PhoneNumber, validation.Required.Error("phoneNumber is required"), validation.By(utils.ValidatePhoneNumber)),
		validation.Field(&c.RequestDateTime, validation.Required.Error("requestDateTime is required")),
		validation.Field(&c.ReturnURL, validation.Required.Error("ReturnUrl is required")),
		validation.Field(&c.ServiceCode, validation.Required.Error("ServiceCode is required")),
		validation.Field(&c.SubscriptionID, validation.Required.Error("SubscriptionID is Required")),
		validation.Field(&c.SubscriptionType, validation.Required.Error("SubscriptionType is required")),
	)
}

type EnatBankSubscriptionRespone struct {
	URL              string `json:"url"`
	ErrorCode        int    `json:"error_code"`
	ErrorDescription string `json:"error_desc"`
}

// store BillRefNo
type SubscriptionConfirmationResponse struct {
	SubscriptionRequest
	BillRefNo        string `json:"b_refno"`
	VRefNo           string `json:"v_refno"`
	ErrorCode        string `json:"error_code"`
	ErrorDescription string `json:"error_description"`
}
type EnatBankSubscriptionConfirmationForSystem struct {
	AcknowledgementID uuid.UUID `json:"acknowledgement_id"`
}
