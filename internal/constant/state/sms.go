package state

import validation "github.com/go-ozzo/ozzo-validation/v4"

type SMSCred struct {
	Username string `json:"username"`
	Password string `json:"password"`
	SMSHost  string `json:"sms_host"`
}

func (s SMSCred) Validate() error {
	return validation.ValidateStruct(&s,
		validation.Field(&s.Username, validation.Required.Error("username is required")),
		validation.Field(&s.Password, validation.Required.Error("password is required")),
		validation.Field(&s.SMSHost, validation.Required.Error("sms_host is required")),
	)
}
