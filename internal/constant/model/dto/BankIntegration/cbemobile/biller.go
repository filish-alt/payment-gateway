package cbemobile

import (
	"paymentgateway/internal/constant"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

type TokenRequest struct {
	GrantType    string `json:"grant_type" form:"grant_type"`
	ClientID     string `json:"client_id" form:"client_id"`
	ClientSecret string `json:"client_secret" form:"client_secret"`
	Scope        string `json:"scope" form:"scope"`
}

func (h TokenRequest) Validate() error {
	return validation.ValidateStruct(&h,
		validation.Field(&h.GrantType, validation.Required.Error("grant_type is required"),
			validation.In("client_credentials").Error("grant_type must be client_credentials")),
		validation.Field(&h.ClientID, validation.Required.Error("client_id is required"),
			validation.Length(1, 0)),
		validation.Field(&h.ClientSecret, validation.Required.Error("client_secret is required"),
			validation.Length(1, 0)),
		validation.Field(&h.Scope, validation.Required.Error("scope is required"),
			validation.In("Unified_Outgoing").Error("scope must be Unified_Outgoing")),
	)
}

type TokenResponse struct {
	TokenType   string `json:"token_type" form:"token_type"`
	AccessToken string `json:"access_token" form:"access_token"`
	Scope       string `json:"scope" form:"scope"`
	ExpiresIn   int    `json:"expires_in" form:"expires_in"`
	ConsentedOn int64  `json:"consented_on" form:"consented_on"`
}

//nolint:all
type KeyValuePair struct {
	Key   string `json:"Key"`
	Value string `json:"Value"`
}

//nolint:all
type CBEMobileQueryRequest struct {
	DestinationAPIName string         `json:"Destination_Api_Name"`
	EndToEndTxnID      string         `json:"End_To_End_Txn_Id"`
	BillID             string         `json:"Bill_Id"`
	Phone_No           string         `json:"Phone_No"`
	AdditionalFields   []KeyValuePair `json:"Additional_Fields"`
}

func (c *CBEMobileQueryRequest) GetValueByKey(
	key constant.CbeMobileAdditionalField) (string, bool) {
	for _, kv := range c.AdditionalFields {
		if kv.Key == string(key) {
			return kv.Value, true
		}
	}
	return "", false
}

func (c CBEMobileQueryRequest) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.DestinationAPIName, validation.Required.Error("Destination_Api_Name is required"),
			validation.In("THIRD PARTY_QUERY")),
		validation.Field(&c.EndToEndTxnID, validation.Required.Error("End_To_End_Txn_Id is required")),
		validation.Field(&c.BillID, validation.Required.Error("Bill_Id is required")),
		validation.Field(&c.Phone_No, validation.Required.Error("Phone_No is required")))
}

//nolint:all
type CBEMobileQueryResponse struct {
	DestinationAPIName  string         `json:"Destination_Api_Name"`
	EndToEndTxnID       string         `json:"End_To_End_Txn_Id"`
	BillId              string         `json:"Bill_Id"`
	PenaltyAmount       string         `json:"Penalty_Amount"`
	BillAmount          string         `json:"Bill_Amount"`
	TotalAmount         string         `json:"Total_Amount"`
	FirstName           string         `json:"First_Name"`
	LastName            string         `json:"Last_Name"`
	FullName            string         `json:"Full_Name"`
	PaymentReason       string         `json:"Payment_Reason"`
	TinNumber           string         `json:"Tin_Number"`
	CreditAcctNumber    string         `json:"Credit_Acct_Number"`
	Timestamp           string         `json:"Timestamp"`
	TransactionType     string         `json:"Transaction_Type"`
	Status              string         `json:"Status"`
	ResponseCode        string         `json:"Response_Code"`
	ResponseDescription string         `json:"Response_Description"`
	AdditionalFields    []KeyValuePair `json:"Additional_Fields"`
}

//nolint:all
type CBEMobilePaymentRequest struct {
	DestinationAPIName string         `json:"Destination_Api_Name"`
	EndToEndTxnID      string         `json:"End_To_End_Txn_Id"`
	CbeTxnRef          string         `json:"Cbe_Txn_Ref"`
	Timestamp          string         `json:"Timestamp"`
	BillID             string         `json:"Bill_Id"`
	FirstName          string         `json:"First_Name"`
	LastName           string         `json:"Last_Name"`
	FullName           string         `json:"Full_Name"`
	TinNumber          string         `json:"Tin_Number"`
	Amount             string         `json:"Amount"`
	Currency           string         `json:"Currency"`
	PhoneNo            string         `json:"Phone_No"`
	ChequeNo           string         `json:"Cheque_No"`
	BankCode           string         `json:"Bank_Code"`
	CreditAcctNumber   string         `json:"Credit_Acct_Number"`
	PaymentMethod      string         `json:"Payment_Method"`
	AdditionalFields   []KeyValuePair `json:"Additional_Fields"`
}

func (c *CBEMobilePaymentRequest) GetValueByKey(
	key constant.CbeMobileAdditionalField) (string, bool) {
	for _, kv := range c.AdditionalFields {
		if kv.Key == string(key) {
			return kv.Value, true
		}
	}
	return "", false
}

//nolint:all
type CBEMobilePaymentResponse struct {
	DestinationAPIName  string         `json:"Destination_Api_Name"`
	EndToEndTxnID       string         `json:"End_To_End_Txn_Id"`
	CbeTxnRef           string         `json:"Cbe_Txn_Ref"`
	DestinationTxnRef   string         `json:"Destination_txn_Ref"`
	Status              string         `json:"Status"`
	ResponseCode        string         `json:"Response_Code"`
	ResponseDescription string         `json:"Response_Description"`
	AdditionalFields    []KeyValuePair `json:"Additional_Fields"`
}

func (c CBEMobilePaymentRequest) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.DestinationAPIName, validation.Required.Error("Destination_Api_Name is required"),
			validation.In("THIRD PARTY_PAYMENT")),
		validation.Field(&c.EndToEndTxnID, validation.Required.Error("End_To_End_Txn_Id is required")),
		validation.Field(&c.Timestamp, validation.Required.Error("Timestamp is required")),
		validation.Field(&c.BillID, validation.Required.Error("Bill_Id is required")),
		validation.Field(&c.Amount, validation.Required.Error("Amount is required"),
			is.Float.Error("Amount must be a valid number")),
		// validation.Field(&c.PhoneNo, validation.Required.Error("Phone_No is required")),
	)
}
