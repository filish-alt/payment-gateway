package amharabank

import "github.com/shopspring/decimal"

type LoginResponse struct {
	ResponseCode int    `json:"response_code"`
	Status       string `json:"status"`
	Message      string `json:"message"`
	Token        string `json:"token"`
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type Config struct {
	BaseURL                 string
	AuthenticatePath        string
	MakeTransactionPath     string
	ValidateTransactionPath string
	UserName                string
	Password                string
}

type ValidateTransactionRequest struct {
	OrderID               string  `json:"orderID"`
	CustomerAccountNumber string  `json:"customerAccountNumber"`
	OrderAmount           float64 `json:"orderAmount"`
	CustomerPhoneNumber   string  `json:"customerPhoneNumber"`
	Token                 string  `json:"token"`
}

type ValidateTransactionResponse struct {
	ResponseCode int    `json:"response_code"`
	Status       string `json:"status"`
	Message      string `json:"message"`
}

type MakeTransactionRequest struct {
	OTP                   string  `json:"otp"`
	OrderID               string  `json:"orderID"`
	CustomerAccountNumber string  `json:"customerAccountNumber"`
	OrderAmount           float64 `json:"orderAmount"`
	CustomerPhoneNumber   string  `json:"customerPhoneNumber"`
	Token                 string  `json:"token"`
}

type MakeTransactionResponse struct {
	ResponseCode int                          `json:"response_code"`
	Status       string                       `json:"status"`
	Message      string                       `json:"message"`
	Data         *MakeTransactionResponseData `json:"data"`
}

type MakeTransactionResponseData struct {
	CustomerAccountNumber string `json:"customerAccountNumber"`
	OrderID               string `json:"orderID"`
	TransactionID         string `json:"transactionID"`
	TransactionDate       string `json:"transactionDate "`
	TransactionAmount     int    `json:"transactionAmount"`
}

type QueryBillRequest struct {
	CustomerID string `json:"customerId"`
}

type QueryBillResponse struct {
	ResponseCode int    `json:"response_code"`
	Status       string `json:"status"`
	CustomerID   string `json:"customerId,omitempty"`
	Name         string `json:"name,omitempty"`
	Phone        string `json:"phone,omitempty"`
	Message      string `json:"message,omitempty"`
}

type PayBillRequest struct {
	CustomerID     string          `json:"customerId"`
	Amount         decimal.Decimal `json:"amount"`
	DepositorName  string          `json:"depositorName"`
	DepositorPhone string          `json:"depositorPhone"`
	TransactionID  string          `json:"transactionID"`
	PaymentChannel string          `json:"paymentChannel"`
}

type PayBillResponse struct {
	ResponseCode  int    `json:"response_code"`
	Status        string `json:"status"`
	Message       string `json:"message"`
	PaymentStatus string `json:"paymentStatus"`
	CustomerID    string `json:"customerId"`
}
