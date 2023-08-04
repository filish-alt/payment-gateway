package enatbank

import validation "github.com/go-ozzo/ozzo-validation"

type EnatBankConfig struct {
	MerchantCode             string
	SubscriptionPath         string `json:"subscription_path"`
	WebPath                  string `json:"web_path"`
	BaseURL                  string
	TransactionAuthorization string
}

func (c *EnatBankConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.BaseURL, validation.Required),
		validation.Field(&c.MerchantCode, validation.Required),
		validation.Field(&c.TransactionAuthorization, validation.Required),
		validation.Field(&c.SubscriptionPath, validation.Required),
	)
}
