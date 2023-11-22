package zemenbank

import "github.com/shopspring/decimal"

type PaymentConfirmation struct {
	ID            string `json:"id"`
	Amount        int    `json:"amount"`
	TransactionID string `json:"transaction_id"`
	Timestamp     int64  `json:"timestamp"`
	Signature     string `json:"signature"`
}

type Payment struct {
	Amount      decimal.Decimal `json:"amount"`
	Description string          `json:"description"`
	Merchant    string          `json:"merchant"`
	Timestamp   int64           `json:"timestamp"`
	Status      string          `json:"status"`
	BillRefNo   string          `json:"bill_ref_no"`
}

type ValidateCustomer struct {
	Type         ZemenType    `json:"type"`
	User         Credentials  `json:"user"`
	CustomerInfo CustomerInfo `json:"customerInfo"` //nolint:tagliatelle
}
type ZemenType struct {
	Type string `json:"type"`
}
type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
	ID       string `json:"Id"` //nolint:tagliatelle
}
type CustomerInfo struct {
	AccountNumber string `json:"accountNumber"` //nolint:tagliatelle
}

type RequestPayment struct {
	Type        ZemenType   `json:"type"`
	User        Credentials `json:"user"`
	PaymentInfo PaymentInfo `json:"paymentInfo"` //nolint:tagliatelle
}
type PaymentInfo struct {
	AccountNumber string          `json:"accountNumber"` //nolint:tagliatelle
	Amount        decimal.Decimal `json:"amount"`
	OTP           string          `json:"OTP"`         //nolint:tagliatelle
	ReferenceID   string          `json:"ReferenceID"` //nolint:tagliatelle
}

type PaymentResponse struct {
	PaymentInfo PaymentResponseInfo `json:"paymentInfo"` //nolint:tagliatelle
}

type PaymentResponseInfo struct {
	AccountNumber   string `json:"accountNumber"` //nolint:tagliatelle
	ReferenceNumber string `json:"refrcenumber"`  //nolint:tagliatelle
	Status          string `json:"status"`
	Trn             string `json:"trn"`
	ReferenceID     string `json:"ReferenceID"` //nolint:tagliatelle
}

type ValidateCustomerResponse struct {
	ValidateCustomerByAccount *ValidateCustomerByAccount `json:"validatecustbyaccount"` //nolint:tagliatelle
	Authenticate              *Authenticate              `json:"Authenticate"`          //nolint:tagliatelle
}

type ValidateCustomerByAccount struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type Authenticate struct {
	Status string `json:"Status"` //nolint:tagliatelle
	Name   string `json:"name"`
	Error  string `json:"Error"` //nolint:tagliatelle
}
