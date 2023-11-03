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

type ValidateTransactionRequest struct {
	OrderID               string  `json:"order_id"`
	CustomerAccountNumber string  `json:"customer_account_number"`
	OrderAmount           float64 `json:"order_amount"`
	CustomerPhoneNumber   string  `json:"customer_phone_number"`
	Token                 string  `json:"token"`
}

type ValidateTransactionResponse struct {
	ResponseCode int    `json:"response_code"`
	Status       string `json:"status"`
	Message      string `json:"message"`
}

type MakeTransactionRequest struct {
	OTP                   string  `json:"otp"`
	OrderID               string  `json:"order_id"`
	CustomerAccountNumber string  `json:"customer_account_number"`
	OrderAmount           float64 `json:"order_amount"`
	CustomerPhoneNumber   string  `json:"customer_phone_number"`
	Token                 string  `json:"token"`
}

type MakeTransactionResponse struct {
	ResponseCode int                          `json:"response_code"`
	Status       string                       `json:"status"`
	Message      string                       `json:"message"`
	Data         *MakeTransactionResponseData `json:"data"`
}

type MakeTransactionResponseData struct {
	CustomerAccountNumber string `json:"customer_account_number"`
	OrderID               string `json:"order_id"`
	TransactionID         string `json:"transaction_id"`
	TransactionDate       string `json:"transaction_date"`
	TransactionAmount     int    `json:"transaction_amount"`
}

type QueryBillRequest struct {
	CustomerID string `json:"customer_id"`
}

type QueryBillResponse struct {
	ResponseCode int    `json:"response_code"`
	Status       string `json:"status"`
	CustomerID   string `json:"customer_id,omitempty"`
	Name         string `json:"name,omitempty"`
	Phone        string `json:"phone,omitempty"`
	Message      string `json:"message,omitempty"`
}

type PayBillRequest struct {
	CustomerID     string          `json:"customer_id"`
	Amount         decimal.Decimal `json:"amount"`
	DepositorName  string          `json:"depositor_name"`
	DepositorPhone string          `json:"depositor_phone"`
	TransactionID  string          `json:"transaction_id"`
	PaymentChannel string          `json:"payment_channel"`
}

type PayBillResponse struct {
	ResponseCode  int    `json:"response_code"`
	Status        string `json:"status"`
	Message       string `json:"message"`
	PaymentStatus string `json:"payment_status"`
	CustomerID    string `json:"customer_id"`
}
