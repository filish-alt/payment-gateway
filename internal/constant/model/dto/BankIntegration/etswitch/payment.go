package etswitch

import (
	"paymentgateway/internal/constant"

	"github.com/shopspring/decimal"
)

type PaymentRequest struct {
	OrderNumber string
	Amount      decimal.Decimal
	Currency    string
	ReturnURL   string
	Description string
	PaymentType constant.PaymentType
}

type Response struct {
	ErrorCode    int    `json:"errorCode"`              //nolint:tagliatelle
	OrderID      string `json:"orderId"`                //nolint:tagliatelle
	FormURL      string `json:"formUrl"`                //nolint:tagliatelle
	ErrorMessage string `json:"errorMessage,omitempty"` //nolint:tagliatelle
	RecurrenceID string `json:"recurrenceId"`           //nolint:tagliatelle
}

type GetStatusRequest struct {
	MDOrderID string
}

type GetStatusResponse struct {
	Expiration              string          `json:"expiration"`
	CardholderName          string          `json:"cardholderName"` //nolint:tagliatelle
	DepositAmount           decimal.Decimal `json:"depositAmount"`  //nolint:tagliatelle
	Currency                string          `json:"currency"`
	AuthorizationResponseID string          `json:"authorizationResponseId"` //nolint:tagliatelle
	ErrorCode               string          `json:"ErrorCode"`               //nolint:tagliatelle
	ErrorMessage            string          `json:"ErrorMessage"`            //nolint:tagliatelle
	OrderStatus             int             `json:"OrderStatus"`             //nolint:tagliatelle
	OrderNumber             string          `json:"OrderNumber"`             //nolint:tagliatelle
	Pan                     string          `json:"Pan"`                     //nolint:tagliatelle
	Amount                  decimal.Decimal `json:"Amount"`                  //nolint:tagliatelle
	IP                      string          `json:"Ip"`                      //nolint:tagliatelle
	Description             string          `json:"Description"`             //nolint:tagliatelle
}

type RecurreResponse struct {
	ErrorCode    int    `json:"errorCode"`              //nolint:tagliatelle
	Error        string `json:"error"`                  //nolint:tagliatelle
	ErrorMessage string `json:"errorMessage,omitempty"` //nolint:tagliatelle
}

type Report struct {
	ErrorCode    int           `json:"errorCode"`              //nolint:tagliatelle
	ErrorMessage string        `json:"errorMessage,omitempty"` //nolint:tagliatelle
	Report       []Transaction `json:"report"`                 //nolint:tagliatelle
}

type Transaction struct {
	RecurrenceID  int    `json:"recurrenceId"`  //nolint:tagliatelle
	TransactionID int    `json:"transactionId"` //nolint:tagliatelle
	MdOrder       string `json:"mdOrder"`       //nolint:tagliatelle
	Status        string `json:"status"`        //nolint:tagliatelle
	Date          string `json:"date"`
}

type CancelResponse struct {
	ErrorCode    int    `json:"errorCode"`              //nolint:tagliatelle
	ErrorMessage string `json:"errorMessage,omitempty"` //nolint:tagliatelle
	RecurrenceID int    `json:"recurrenceId"`           //nolint:tagliatelle
}
