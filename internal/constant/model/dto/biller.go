package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type TokenRequest struct {
	GrantType    string `json:"grant_type" form:"grant_type"`
	ClientID     string `json:"client_id" form:"client_id"`
	ClientSecret string `json:"client_secret" form:"client_secret"`
	Scope        string `json:"scope" form:"scope"`
}

func (h TokenRequest) Validate() error {
	return validation.ValidateStruct(&h,
		validation.Field(&h.GrantType, validation.Required, validation.In("client_credentials")),
		validation.Field(&h.ClientID, validation.Required, validation.Length(1, 0)),
		validation.Field(&h.ClientSecret, validation.Required, validation.Length(1, 0)),
		validation.Field(&h.Scope, validation.Required, validation.In("bill", "payment")),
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
type QueryRequest struct {
	DestinationAPIName string         `json:"Destination_Api_Name"`
	EndToEndTxnID      string         `json:"End_To_End_Txn_Id"`
	BillId             string         `json:"Bill_Id"`
	DestUserName       string         `json:"DEST_UserName"`
	DestPassword       string         `json:"DEST_Password"`
	AdditionalFields   []KeyValuePair `json:"Additional_Fields"`
}

//nolint:all
type QueryResponse struct {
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
type PaymentRequest struct {
	DestinationAPIName string         `json:"Destination_Api_Name"`
	EndToEndTxnID      string         `json:"End_To_End_Txn_Id"`
	CbeTxnRef          string         `json:"Cbe_Txn_Ref"`
	Timestamp          string         `json:"Timestamp"`
	BillId             string         `json:"Bill_Id"`
	FirstName          string         `json:"First_Name"`
	LastName           string         `json:"Last_Name"`
	FullName           string         `json:"Full_Name"`
	TinNumber          string         `json:"Tin_Number"`
	Status             string         `json:"Status"`
	Amount             string         `json:"Amount"`
	Currency           string         `json:"Currency"`
	PhoneNo            string         `json:"Phone_No"`
	ChequeNo           string         `json:"Cheque_No"`
	BankCode           string         `json:"Bank_Code"`
	CreditAcctNumber   string         `json:"Credit_Acct_Number"`
	PaymentMethod      string         `json:"Payment_Method"`
	DestUserName       string         `json:"DEST_UserName"`
	DestPassword       string         `json:"DEST_Password"`
	AdditionalFields   []KeyValuePair `json:"Additional_Fields"`
}

//nolint:all
type PaymentResponse struct {
	DestinationAPIName  string         `json:"Destination_Api_Name"`
	EndToEndTxnID       string         `json:"End_To_End_Txn_Id"`
	CbeTxnRef           string         `json:"Cbe_Txn_Ref"`
	DestinationTxnRef   string         `json:"Destination_txn_Ref"`
	Status              string         `json:"Status"`
	ResponseCode        string         `json:"Response_Code"`
	ResponseDescription string         `json:"Response_Description"`
	AdditionalFields    []KeyValuePair `json:"Additional_Fields"`
}
