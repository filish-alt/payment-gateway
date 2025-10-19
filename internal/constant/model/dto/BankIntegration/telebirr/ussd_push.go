package telebirr

import (
	"encoding/xml"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/state"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/shopspring/decimal"
)

// USSDPushRequest represents the SOAP request for USSD Push API
type USSDPushRequest struct {
	XMLName xml.Name     `xml:"soapenv:Envelope"`
	SoapEnv string       `xml:"xmlns:soapenv,attr"`
	API     string       `xml:"xmlns:api,attr"`
	Req     string       `xml:"xmlns:req,attr"`
	Com     string       `xml:"xmlns:com,attr"`
	Header  struct{}     `xml:"soapenv:Header"`
	Body    USSDPushBody `xml:"soapenv:Body"`
}

type USSDPushBody struct {
	Request USSDPushAPIRequest `xml:"api:Request"`
}

type USSDPushAPIRequest struct {
	Header USSDPushHeader  `xml:"req:Header"`
	Body   USSDPushReqBody `xml:"req:Body"`
}

type USSDPushHeader struct {
	Version                  string         `xml:"req:Version"`
	CommandID                string         `xml:"req:CommandID"`
	OriginatorConversationID string         `xml:"req:OriginatorConversationID"`
	Caller                   USSDPushCaller `xml:"req:Caller"`
	KeyOwner                 string         `xml:"req:KeyOwner"`
	Timestamp                string         `xml:"req:Timestamp"`
}

type USSDPushCaller struct {
	CallerType   string `xml:"req:CallerType"`
	ThirdPartyID string `xml:"req:ThirdPartyID"`
	Password     string `xml:"req:Password"`
	ResultURL    string `xml:"req:ResultURL"`
}

type USSDPushReqBody struct {
	Identity           USSDPushIdentity           `xml:"req:Identity"`
	TransactionRequest USSDPushTransactionRequest `xml:"req:TransactionRequest"`
}

type USSDPushIdentity struct {
	Initiator     USSDPushInitiator `xml:"req:Initiator"`
	PrimaryParty  USSDPushParty     `xml:"req:PrimaryParty"`
	ReceiverParty USSDPushParty     `xml:"req:ReceiverParty"`
}

type USSDPushInitiator struct {
	IdentifierType     string `xml:"req:IdentifierType"`
	Identifier         string `xml:"req:Identifier"`
	SecurityCredential string `xml:"req:SecurityCredential"`
	ShortCode          string `xml:"req:ShortCode"`
}

type USSDPushParty struct {
	IdentifierType string `xml:"req:IdentifierType"`
	Identifier     string `xml:"req:Identifier"`
}

type USSDPushTransactionRequest struct {
	Parameters USSDPushParameters `xml:"req:Parameters"`
}

type USSDPushParameters struct {
	Amount   string `xml:"req:Amount"`
	Currency string `xml:"req:Currency"`
}

// USSDPushResponse represents the SOAP response for USSD Push API
type USSDPushResponse struct {
	XMLName xml.Name             `xml:"Envelope"`
	Body    USSDPushResponseBody `xml:"Body"`
}

type USSDPushResponseBody struct {
	Response USSDPushAPIResponse `xml:"Response"`
}

type USSDPushAPIResponse struct {
	XMLName xml.Name               `xml:"Response"`
	Header  USSDPushResponseHeader `xml:"Header"`
	Body    USSDPushResBody        `xml:"Body"`
}

type USSDPushResponseHeader struct {
	Version                  string `xml:"Version"`
	OriginatorConversationID string `xml:"OriginatorConversationID"`
	ConversationID           string `xml:"ConversationID"`
}

type USSDPushResBody struct {
	ResponseCode  string `xml:"ResponseCode"`
	ResponseDesc  string `xml:"ResponseDesc"`
	ServiceStatus string `xml:"ServiceStatus"`
}

// USSDPushResult represents the asynchronous result callback
type USSDPushResult struct {
	XMLName xml.Name           `xml:"Envelope"`
	SoapEnv string             `xml:"soapenv,attr"`
	Body    USSDPushResultBody `xml:"Body"`
}

type USSDPushResultBody struct {
	Result USSDPushAPIResult `xml:"Result"`
}

type USSDPushAPIResult struct {
	Header USSDPushResultHeader  `xml:"Header"`
	Body   USSDPushResultResBody `xml:"Body"`
}

type USSDPushResultHeader struct {
	Version                  string `xml:"Version"`
	OriginatorConversationID string `xml:"OriginatorConversationID"`
	ConversationID           string `xml:"ConversationID"`
}

type USSDPushResultResBody struct {
	ResultType        string                    `xml:"ResultType"`
	ResultCode        string                    `xml:"ResultCode"`
	ResultDesc        string                    `xml:"ResultDesc"`
	TransactionResult USSDPushTransactionResult `xml:"TransactionResult"`
	ReferenceData     string                    `xml:"ReferenceData"`
}

type USSDPushTransactionResult struct {
	TransactionID string `xml:"TransactionID"`
}

// CreateUSSDPushPaymentRequest represents the request to initiate USSD Push payment
type CreateUSSDPushPaymentRequest struct {
	CustomerPhone            string          `json:"customer_phone"`
	Amount                   decimal.Decimal `json:"amount"`
	Currency                 string          `json:"currency"`
	OriginatorConversationID string          `json:"originator_conversation_id"`
}

func (r CreateUSSDPushPaymentRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.CustomerPhone,
			validation.Required.Error("customer phone is required"),
			validation.Length(10, 15).Error("phone number must be between 10 and 15 characters")),
		validation.Field(&r.Amount,
			validation.Required.Error("amount is required")),
		validation.Field(&r.Currency,
			validation.Required.Error("currency is required"),
			validation.In("ETB").Error("currency must be ETB")),
		validation.Field(&r.OriginatorConversationID,
			validation.Required.Error("originator conversation id is required")),
	)
}

// BuildUSSDPushRequest creates the SOAP request from payment parameters
func (r CreateUSSDPushPaymentRequest) BuildUSSDPushRequest(tlconfig *state.TLConfig) *USSDPushRequest {
	timestamp := constant.DateString(time.Now())

	config := tlconfig.USSD

	return &USSDPushRequest{
		SoapEnv: "http://schemas.xmlsoap.org/soap/envelope/",
		API:     "http://cps.huawei.com/cpsinterface/api_requestmgr",
		Req:     "http://cps.huawei.com/cpsinterface/request",
		Com:     "http://cps.huawei.com/cpsinterface/common",
		Body: USSDPushBody{
			Request: USSDPushAPIRequest{
				Header: USSDPushHeader{
					Version:                  "1.0",
					CommandID:                fmt.Sprintf("InitTrans_%s", config.ServiceCode),
					OriginatorConversationID: r.OriginatorConversationID,
					Caller: USSDPushCaller{
						CallerType:   config.CallerType,
						ThirdPartyID: config.ThirdPartyID,
						Password:     config.Password,
						ResultURL:    config.ResultURL,
					},
					KeyOwner:  config.KeyOwner,
					Timestamp: timestamp,
				},
				Body: USSDPushReqBody{
					Identity: USSDPushIdentity{
						Initiator: USSDPushInitiator{
							IdentifierType:     "12",
							Identifier:         config.Initiator,
							SecurityCredential: config.SecurityCredential,
							ShortCode:          config.ShortCode,
						},
						PrimaryParty: USSDPushParty{
							IdentifierType: "1",
							Identifier:     r.CustomerPhone,
						},
						ReceiverParty: USSDPushParty{
							IdentifierType: "4",
							Identifier:     config.ShortCode,
						},
					},
					TransactionRequest: USSDPushTransactionRequest{
						Parameters: USSDPushParameters{
							Amount:   r.Amount.String(),
							Currency: r.Currency,
						},
					},
				},
			},
		},
	}
}

// USSDPushPaymentResponse represents the response from USSD Push payment initiation
type USSDPushPaymentResponse struct {
	Success        bool   `json:"success"`
	ConversationID string `json:"conversation_id,omitempty"`
	ResponseCode   string `json:"response_code"`
	ResponseDesc   string `json:"response_desc"`
	ServiceStatus  string `json:"service_status,omitempty"`
	ErrorMessage   string `json:"error_message,omitempty"`
}

// IsSuccessful checks if the USSD Push request was successful
func (r *USSDPushPaymentResponse) IsSuccessful() bool {
	return r.Success && r.ResponseCode == "0" && r.ServiceStatus == "0"
}

// USSDPushCallbackRequest represents the callback notification from Telebirr
type USSDPushCallbackRequest struct {
	OriginatorConversationID string `json:"originator_conversation_id"`
	ConversationID           string `json:"conversation_id"`
	ResultType               string `json:"result_type"`
	ResultCode               string `json:"result_code"`
	ResultDesc               string `json:"result_desc"`
	TransactionID            string `json:"transaction_id"`
}

// IsPaymentSuccessful checks if the payment was completed successfully
func (r *USSDPushCallbackRequest) IsPaymentSuccessful() bool {
	return r.ResultCode == "0"
}

func (r USSDPushCallbackRequest) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.OriginatorConversationID,
			validation.Required.Error("originator conversation id is required")),
		validation.Field(&r.ConversationID,
			validation.Required.Error("conversation id is required")),
		validation.Field(&r.ResultCode,
			validation.Required.Error("result code is required")),
		validation.Field(&r.ResultDesc,
			validation.Required.Error("result desc is required")),
	)
}

// USSDPushCallbackAck represents the SOAP acknowledgment response for USSD Push callback
type USSDPushCallbackAck struct {
	XMLName xml.Name                   `xml:"soapenv:Envelope"`
	SoapEnv string                     `xml:"xmlns:soapenv,attr"`
	API     string                     `xml:"xmlns:api,attr"`
	Header  struct{}                   `xml:"soapenv:Header"`
	Body    USSDPushCallbackAckBody    `xml:"soapenv:Body"`
}

type USSDPushCallbackAckBody struct {
	Response string `xml:"api:Response"`
}

// BuildCallbackAckResponse creates a callback acknowledgment response
func BuildCallbackAckResponse(responseCode string) *USSDPushCallbackAck {
	return &USSDPushCallbackAck{
		SoapEnv: "http://schemas.xmlsoap.org/soap/envelope/",
		API:     "http://cps.huawei.com/cpsinterface/api_resultmgr",
		Body: USSDPushCallbackAckBody{
			Response: responseCode,
		},
	}
}

// BuildSuccessCallbackAck creates a successful callback acknowledgment (responseCode = "0")
func BuildSuccessCallbackAck() *USSDPushCallbackAck {
	return BuildCallbackAckResponse("0")
}

// BuildFailureCallbackAck creates a failure callback acknowledgment (responseCode = "1")
func BuildFailureCallbackAck() *USSDPushCallbackAck {
	return BuildCallbackAckResponse("1")
}
