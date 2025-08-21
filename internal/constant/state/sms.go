package state

import validation "github.com/go-ozzo/ozzo-validation/v4"

type SMSCred struct {
	Token string `json:"token"`
	URL   string `json:"url"`
}

func (s SMSCred) Validate() error {
	return validation.ValidateStruct(&s,
		validation.Field(&s.Token, validation.Required.Error("token is required")),
		validation.Field(&s.URL, validation.Required.Error("url is required")),
	)
}

type SMSMessage struct {
	Message     string `json:"message"`
	UserURL     string `json:"user_url"`
	MerchantURL string `json:"merchant_url"`
}

func (sm SMSMessage) Validate() error {
	return validation.ValidateStruct(&sm,
		validation.Field(&sm.Message, validation.Required.Error("message is required")),
		validation.Field(&sm.MerchantURL, validation.Required.Error("url is required")),
		validation.Field(&sm.UserURL, validation.Required.Error("url is required")),
	)
}
