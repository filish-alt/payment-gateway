package state

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// type Domain string
type AuthDomains struct {
	Merchant Domain
	System   Domain
	User     Domain
}
type Domain struct {
	Name string
	ID   string
}

func (a AuthDomains) Validate() error {
	return validation.Validate([]string{
		a.Merchant.ID, a.System.ID, a.User.ID,
	}, validation.Each(validation.Required))
}

type EnatBankConfig struct {
	MerchantCode             string `json:"merchant_code,omitempty"`
	SubscriptionPath         string `json:"subscription_path,omitempty"`
	BaseURL                  string `json:"base_url,omitempty"`
	ReturnURL                string `json:"return_url,omitempty"`
	ServiceCode              string `json:"service_code,omitempty"`
	TransactionAuthorization string `json:"transaction_authorization,omitempty"`
	CashoutAuthorization     string `json:"cashout_authorization,omitempty"`
	PaymentRequestURL        string `json:"payment_request_url,omitempty"`
	SignKey                  string `json:"sign_key,omitempty"`
}

func (c EnatBankConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.BaseURL, validation.Required),
		validation.Field(&c.ReturnURL, validation.Required),
		validation.Field(&c.ServiceCode, validation.Required),
		validation.Field(&c.MerchantCode, validation.Required),
		validation.Field(&c.TransactionAuthorization, validation.Required),
		validation.Field(&c.SubscriptionPath, validation.Required),
		validation.Field(&c.PaymentRequestURL, validation.Required),
	)
}

type AccountingParams struct {
	// Asset 1000
	TelebirrCashInAccount  string
	TelebirrCashOutAccount string
	EnatBankCashInAccount  string
	EnatBankCashOutAccount string
	CBEBirrCashInAccount   string
	CBEMobileCashInAccount string

	// Liability 2000
	MerchantsAccountParentID string

	// Equity 3000
	RetainedBalance string

	//Revenue 4000
	ServiceCharge string

	// Expense 5000
	OperationalCost string
	Reimbursement   string
	Gift            string
}

func (a AccountingParams) Validate() error {
	return validation.Validate([]string{
		a.TelebirrCashInAccount,
		a.TelebirrCashOutAccount,
		a.EnatBankCashInAccount,
		a.EnatBankCashOutAccount,
		a.CBEBirrCashInAccount,
		a.CBEMobileCashInAccount,
		a.MerchantsAccountParentID,

		a.RetainedBalance,

		a.ServiceCharge,
		a.OperationalCost,
		a.Reimbursement,
		a.Gift,
	}, validation.Each(validation.Required))
}

type AmharaBankConfig struct {
	BaseURL                 string
	AuthenticatePath        string
	MakeTransactionPath     string
	ValidateTransactionPath string
	UserName                string
	Password                string
}

func (a AmharaBankConfig) Validate() error {
	return validation.Validate([]string{
		a.BaseURL, a.AuthenticatePath, a.MakeTransactionPath,
		a.ValidateTransactionPath, a.UserName, a.Password,
	}, validation.Each(validation.Required))
}

type AmharaBankConfig struct {
	BaseURL                 string
	AuthenticatePath        string
	MakeTransactionPath     string
	ValidateTransactionPath string
	UserName                string
	Password                string
}

func (a AmharaBankConfig) Validate() error {
	return validation.Validate([]string{
		a.BaseURL, a.AuthenticatePath, a.MakeTransactionPath,
		a.ValidateTransactionPath, a.UserName, a.Password,
	}, validation.Each(validation.Required))
}
