package state

import validation "github.com/go-ozzo/ozzo-validation/v4"

type MPesaConfig struct {
	Username                  string `json:"username,omitempty"`
	Password                  string `json:"password,omitempty"`
	BusinessShortCode         string `json:"business_short_code,omitempty"`
	Passkey                   string `json:"passkey,omitempty"`
	OnlineCheckoutCallbackURL string `json:"online_checkout_callback_url,omitempty"`
	OnlineCheckoutInitiateURL string `json:"online_checkout_initiate_url,omitempty"`
	TransactionDesc           string `json:"transaction_desc,omitempty"`
	TransactionType           string `json:"transaction_type,omitempty"`
}

func (m MPesaConfig) Validate() error {
	return validation.ValidateStruct(&m,
		validation.Field(&m.Username, validation.Required.Error("Username is required")),
		validation.Field(&m.Password, validation.Required.Error("Password is required")),
		validation.Field(&m.BusinessShortCode, validation.Required.Error("Business short code is required")),
		validation.Field(&m.Passkey, validation.Required.Error("Pass key is required")),
		validation.Field(&m.OnlineCheckoutCallbackURL, validation.Required.Error("online checkout callback url is required")),
		validation.Field(&m.OnlineCheckoutInitiateURL, validation.Required.Error("online checkout initiate url is required")),
		validation.Field(&m.TransactionDesc, validation.Required.Error("transaction description is required")),
		validation.Field(&m.TransactionType, validation.Required.Error("transaction type is required")),
	)
}
