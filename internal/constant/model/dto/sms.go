package dto

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type Message struct {
	To      string `json:"to"`
	Body    string `json:"body"`
	SmsType string `json:"smsType"` //nolint:all
}

func (s Message) Validate() error {
	return validation.ValidateStruct(&s,
		validation.Field(&s.To, validation.Required.Error("to is required")),
		validation.Field(&s.Body, validation.Required.Error("body is required")),
		validation.Field(&s.SmsType, validation.Required.Error("sms type is required")),
	)
}
