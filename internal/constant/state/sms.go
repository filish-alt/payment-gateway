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
