package zemenbank

import "github.com/shopspring/decimal"

type Config struct {
	UserName             string
	Password             string
	ID                   string
	BaseURL              string
	ValidateCustomerPath string
	RequestPaymentPath   string
}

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
	CustomerInfo CustomerInfo `json:"customerInfo"`
}
type ZemenType struct {
	Type string `json:"type"`
}
type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
	ID       string `json:"Id"`
}
type CustomerInfo struct {
	AccountNumber string `json:"accountNumber"`
}

type RequestPayment struct {
	Type        ZemenType   `json:"type"`
	User        Credentials `json:"user"`
	PaymentInfo PaymentInfo `json:"paymentInfo"`
}
type PaymentInfo struct {
	AccountNumber string `json:"accountNumber"`
	Amount        string `json:"amount"`
	OTP           string `json:"OTP"`
	ReferenceID   string `json:"ReferenceID"`
}

type PaymentResponse struct {
	PaymentInfo PaymentResponseInfo `json:"paymentInfo"`
}

type PaymentResponseInfo struct {
	AccountNumber string `json:"accountNumber"`
	Refrcenumber  string `json:"refrcenumber"`
	Status        string `json:"status"`
	Trn           string `json:"trn"`
	ReferenceID   string `json:"ReferenceID"`
}

type ValidateCustomerResponse struct {
	Validatecustbyaccount *ValidateCustomerByAccount `json:"validatecustbyaccount"`
	Authenticate          *Authenticate              `json:"Authenticate"`
}

type ValidateCustomerByAccount struct {
	Name   string `json:"name"`
	Status string `json:"status"`
}

type Authenticate struct {
	Status string `json:"Status"`
	Name   string `json:"name"`
	Error  string `json:"Error"`
}
