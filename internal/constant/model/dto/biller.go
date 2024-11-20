package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

type TokenRequest struct {
	GrantType    string `json:"grant_type" form:"grant_type" binding:"required"`
	ClientID     string `json:"client_id" form:"client_id" binding:"required"`
	ClientSecret string `json:"client_secret" form:"client_secret" binding:"required"`
	Scope        string `json:"scope" form:"scope" binding:"required"`
}

func (h TokenRequest) Validate() error {
	return validation.ValidateStruct(&h,
		validation.Field(&h.GrantType, validation.Required, validation.In("client_credentials")),
		validation.Field(&h.ClientID, validation.Required, validation.Length(1, 0)),
		validation.Field(&h.ClientSecret, validation.Required, validation.Length(1, 0)),
		validation.Field(&h.Scope, validation.Required, validation.Length(1, 0)))
}

type TokenResponse struct {
	TokenType   string `json:"token_type" form:"token_type"`
	AccessToken string `json:"access_token" form:"access_token"`
	Scope       string `json:"scope" form:"scope"`
	ExpiresIn   int    `json:"expires_in" form:"expires_in"`
	ConsentedOn int64  `json:"consented_on" form:"consented_on"`
}

// Define the struct for headers
//
//nolint:all
type TokenHeaders struct {
	UnifiedAuthorization string `header:"Unified_Authorization"`
	GrantType            string `header:"grant_type"`
	ClientID             string `header:"client_id"`
	ClientSecret         string `header:"client_secret"`
	Scope                string `header:"scope"`
	BearerToken          string `header:"Bearer"`
}

// Validate method for QueryHeaders using Ozzo Validation
func (h TokenHeaders) Validate() error {
	return validation.ValidateStruct(&h,
		validation.Field(&h.UnifiedAuthorization, validation.Required, validation.Length(1, 0)),
		validation.Field(&h.GrantType, validation.Required, validation.In("client_credentials")),
		validation.Field(&h.ClientID, validation.Required, validation.Length(1, 0)),
		validation.Field(&h.ClientSecret, validation.Required, validation.Length(1, 0)),
		validation.Field(&h.Scope, validation.Required, validation.Length(1, 0)),
		validation.Field(&h.BearerToken, validation.Required)) // Example: Check if Bearer Token is UUID
}

// Define the struct for the request body
//
//nolint:all
type QueryRequest struct {
	DestinationApiName string            `json:"Destination_Api_Name" form:"Destination_Api_Name"`
	EndToEndTxnID      string            `json:"End_To_End_Txn_Id" form:"End_To_End_Txn_Id"`
	Timestamp          string            `json:"Timestamp" form:"Timestamp"`
	BillID             string            `json:"Bill_Id" form:"Bill_Id"`
	MSISDN             string            `json:"MSISDN" form:"MSISDN"`
	AdditionalFields   map[string]string `json:"Additional_Fields,omitempty" form:"Additional_Fields,omitempty"`
}

// Validate method for QueryRequest using Ozzo Validation
func (req QueryRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.DestinationApiName, validation.Required),
		validation.Field(&req.EndToEndTxnID, validation.Required),
		validation.Field(&req.Timestamp, validation.Required),
		validation.Field(&req.BillID, validation.Required),
		validation.Field(&req.MSISDN, validation.Required, is.Digit, validation.Length(10, 15)),
	)
}

//nolint:all
type QueryResponse struct {
	EndToEndTxnID       string `json:"End_To_End_Txn_Id" form:"End_To_End_Txn_Id"`
	BillAmount          string `json:"Bill_Amount" form:"Bill_Amount"`
	BillID              string `json:"Bill_Id" form:"Bill_Id"`
	FullName            string `json:"Full_Name" form:"Full_Name"`
	UtilityName         string `json:"Utility_Name" form:"Utility_Name"`
	InvoiceNo           string `json:"Invoice_No" form:"Invoice_No"`
	Status              string `json:"Status" form:"Status"`
	ResponseDescription string `json:"ResponseDescription" form:"ResponseDescription"`
	ResponseCode        string `json:"ResponseCode" form:"ResponseCode"`
}

//nolint:all
type PaymentRequest struct {
	DestinationApiName string            `json:"Destination_Api_Name" form:"Destination_Api_Name"`
	EndToEndTxnID      string            `json:"End_To_End_Txn_Id" form:"End_To_End_Txn_Id"`
	Timestamp          string            `json:"Timestamp" form:"Timestamp"`
	Amount             string            `json:"Amount" form:"Amount"`
	Currency           string            `json:"Currency" form:"Currency"`
	BillID             string            `json:"Bill_Id" form:"Bill_Id"`
	MSISDN             string            `json:"MSISDN" form:"MSISDN"`
	AdditionalFields   map[string]string `json:"Additional_Fields,omitempty" form:"Additional_Fields,omitempty"`
}

// Validate method for PaymentRequest using Ozzo Validation
func (req PaymentRequest) Validate() error {
	return validation.ValidateStruct(&req,
		validation.Field(&req.DestinationApiName, validation.Required),
		validation.Field(&req.EndToEndTxnID, validation.Required),
		validation.Field(&req.Timestamp, validation.Required),
		validation.Field(&req.Amount, validation.Required, is.Float),
		validation.Field(&req.Currency, validation.Required, validation.Length(3, 3)), // E.g., "USD"
		validation.Field(&req.BillID, validation.Required),
		validation.Field(&req.MSISDN, validation.Required, is.Digit, validation.Length(10, 15)),
	)
}

//nolint:all
type PaymentResponse struct {
	EndToEndTxnID       string `json:"End_To_End_Txn_Id" form:"End_To_End_Txn_Id"`
	BillAmount          int    `json:"Bill_Amount" form:"Bill_Amount"`
	BillID              string `json:"Bill_Id" form:"Bill_Id"`
	CustomerName        string `json:"CustomerName" form:"CustomerName"`
	UtilityName         string `json:"Utility_Name" form:"Utility_Name"`
	Status              string `json:"Status" form:"Status"`
	ResponseDescription string `json:"ResponseDescription" form:"ResponseDescription"`
	ResponseCode        string `json:"ResponseCode" form:"ResponseCode"`
}
