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
	TransactionAuthorization string `json:"transaction_authorization,omitempty"`
}

func (c EnatBankConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.BaseURL, validation.Required),
		validation.Field(&c.MerchantCode, validation.Required),
		validation.Field(&c.TransactionAuthorization, validation.Required),
		validation.Field(&c.SubscriptionPath, validation.Required),
	)
}
