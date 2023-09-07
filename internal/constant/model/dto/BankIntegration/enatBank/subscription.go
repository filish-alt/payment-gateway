package enatbank

import (
	"fmt"
	"time"

	"github.com/dongri/phonenumber"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	validation2 "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type SubscriptionRequest struct {
	PhoneNumber       string          `json:"phone_number"`
	SubscriptionID    string          `json:"subscription_id"`
	ConversationID    string          `json:"conversation_id"`
	Frequency         string          `json:"frequency"`
	Amount            decimal.Decimal `json:"amount"`
	Currency          string          `json:"currency"`
	RequestDateTime   string          `json:"requestdatetime"` //nolint:tagliatelle // amhara bank needs camelCase
	Remark            string          `json:"remark"`
	SubscriptionType  string          `json:"subscription_type"`
	EffectiveDate     time.Time       `json:"effective_date"`
	FrequencyInterval int64           `json:"frequency_interval"`
	NumberOfCycles    int             `json:"numberofcycles"` //nolint:tagliatelle // amhara bank needs camelCase
	Discount          decimal.Decimal `json:"discount"`
}

func (m SubscriptionRequest) Validate() error {
	return validation.ValidateStruct(&m,
		validation.Field(&m.SubscriptionID,
			validation.Required.Error("subscription id is required"),
		),
	)
}

type SubscriptionRequestPayload struct {
	PhoneNumber      string          `json:"phone_number"`
	SubscriptionID   string          `json:"subscription_id"`
	MerchantCode     string          `json:"merchant_code"`
	ConversationID   string          `json:"conversation_id"`
	Frequency        string          `json:"frequency"`
	Amount           decimal.Decimal `json:"amount"`
	Currency         string          `json:"currency"`
	RequestDateTime  string          `json:"requestdatetime"` //nolint:tagliatelle // amhara bank needs camelCase
	Remark           string          `json:"remark"`
	ReturnURL        string          `json:"return_url"`
	ServiceCode      string          `json:"service_code"`
	NumberOfDays     string          `json:"noofdays"` //nolint:tagliatelle // amhara bank needs camelCase
	SubscriptionType string          `json:"subscription_type"`
	Discount         decimal.Decimal `json:"discount"`
	EffectiveDate    time.Time       `json:"effective_date"`
	NumberOfCycles   int             `json:"numberofcycles"` //nolint:tagliatelle // amhara bank needs camelCase
}

func isvalidPhoneNumber(number string, countrycode string) bool {
	phoneNum := phonenumber.Parse(number, countrycode)
	return phoneNum != ""
}
func ValidatePhoneNumber(value interface{}) error {
	phoneNumberStr, ok := value.(string)
	if !ok {
		return fmt.Errorf("value must be string format:%v", "Invalid phone number")
	}
	if !isvalidPhoneNumber(phoneNumberStr, "ET") {
		return validation2.NewError("401", "Invalid phone number")
	}
	return nil
}
func (c SubscriptionRequestPayload) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Amount, validation.Required.Error("Amount is required")),
		validation.Field(&c.ConversationID, validation.Required.Error("ConversationID is required")),
		validation.Field(&c.Currency, validation.Required.Error("Currency is required")),
		validation.Field(&c.EffectiveDate, validation.Required.Error("EffectiveDate is required")),
		validation.Field(&c.Frequency, validation.Required.Error("Frequency is required")),
		validation.Field(&c.NumberOfCycles, validation.Required.Error("NumberOfCycles is required")),
		validation.Field(&c.NumberOfDays, validation.Required.Error("Number of Days is required")),
		validation.Field(&c.PhoneNumber, validation.Required.Error("phoneNumber is required"),
			validation.By(ValidatePhoneNumber)),
		validation.Field(&c.RequestDateTime, validation.Required.Error("requestDateTime is required")),
		validation.Field(&c.ReturnURL, validation.Required.Error("ReturnUrl is required")),
		validation.Field(&c.ServiceCode, validation.Required.Error("ServiceCode is required")),
		validation.Field(&c.SubscriptionID, validation.Required.Error("SubscriptionID is Required")),
		validation.Field(&c.SubscriptionType, validation.Required.Error("SubscriptionType is required")),
	)
}

type EBSubscriptionRespone struct {
	URL              string `json:"url"`
	ErrorCode        int    `json:"error_code"`
	ErrorDescription string `json:"error_description"`
}

// store BillRefNo
type SubscriptionConfirmationResponse struct {
	SubscriptionRequest
	BillRefNo        string `json:"bill_ref_no"`
	VRefNo           string `json:"v_ref_no"`
	ErrorCode        string `json:"error_code"`
	ErrorDescription string `json:"error_description"`
}

func (m SubscriptionConfirmationResponse) Validate() error {
	return validation.ValidateStruct(&m,
		validation.Field(&m.ErrorCode,
			validation.Required.Error("error_code is required"),
		),
	)
}

type EBSubscriptionConfirmationForSystem struct {
	AcknowledgementID uuid.UUID `json:"acknowledgement_id"`
}
type EBcancelSubscriptionRequest struct {
	MerchantCode      string    `json:"merchant_code"`
	PhoneNumber       string    `json:"phone_number"`
	SubscriptionID    string    `json:"subscription_id"`
	ConversationID    string    `json:"conversation_id"`
	TerminationRemark string    `json:"termination_remark"`
	TerminationDate   time.Time `json:"termination_date"`
}

func (c *EBcancelSubscriptionRequest) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.MerchantCode, validation.Required.Error("merchantCode is required")),
		validation.Field(&c.ConversationID, validation.Required.Error("ConversationID is required")),
		validation.Field(&c.TerminationRemark, validation.Required.Error("TerminationRemark is required")),
		validation.Field(&c.TerminationDate, validation.Required.Error("TerminationDate is required")),
		validation.Field(&c.PhoneNumber, validation.Required.Error("phoneNumber is required"),
			validation.By(ValidatePhoneNumber)),
		validation.Field(&c.SubscriptionID, validation.Required.Error("SubscriptionID is Required")),
	)
}

type SubscriptionStopResponse struct {
	SubscriptionID    string `json:"subscription_id"`
	TerminationMethod string `json:"termination_method"`
	ErrorCode         int    `json:"error_code"`
	ErrorDesc         string `json:"error_desc"`
}
