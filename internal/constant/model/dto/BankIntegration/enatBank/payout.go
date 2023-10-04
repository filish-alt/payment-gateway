package enatbank

import (
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CashOutRequest struct {
	RequestID     uuid.UUID       `json:"RequestId"`     //nolint:tagliatelle // providers json tag
	TransactionID uuid.UUID       `json:"TrnId"`         //nolint:tagliatelle // providers json tag
	SourceAccount string          `json:"SourceAccount"` //nolint:tagliatelle // providers json tag
	Amount        decimal.Decimal `json:"TrnAmount"`     //nolint:tagliatelle // providers json tag
	CreditLists   []CreditList    `json:"CreditList"`    //nolint:tagliatelle // providers json tag
}

type CreditList struct {
	Account   string          `json:"Account"`   //nolint:tagliatelle // providers json tag
	Narration string          `json:"Narration"` //nolint:tagliatelle // providers json tag
	Amount    decimal.Decimal `json:"Amount"`    //nolint:tagliatelle // providers json tag
}

type PayOut struct {
	ID            uuid.UUID
	ReceiverParty string
	TransactionID uuid.UUID
	Amount        decimal.Decimal
	Narration     string
}

type CashoutRequestResponse struct {
	RequestID string `json:"RequestId"` //nolint:tagliatelle // providers json tag
	RespCode  string `json:"RespCode"`  //nolint:tagliatelle // providers json tag
	RespDesc  string `json:"RespDesc"`  //nolint:tagliatelle // providers json tag
	CBSID     string `json:"CBSID"`     //nolint:tagliatelle // providers json tag
}
