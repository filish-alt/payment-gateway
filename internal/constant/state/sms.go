package state

import validation "github.com/go-ozzo/ozzo-validation/v4"

type SMSCred struct {
	Token string `json:"token"`
	URL   string `json:"sms_host"`
}

func (s SMSCred) Validate() error {
	return validation.ValidateStruct(&s,
		validation.Field(&s.Token, validation.Required.Error("token is required")),
		validation.Field(&s.URL, validation.Required.Error("sms_host is required")),
	)
}
