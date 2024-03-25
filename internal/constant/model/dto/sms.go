package dto

import (
	"paymentgateway/internal/constant"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type Message struct {
	To          string       `json:"to"`
	Text        string       `json:"text"`
	DLRURL      string       `json:"dlrurl"`
	Description constant.SMS `json:"-"`
}

func (s Message) Validate() error {
	return validation.ValidateStruct(&s,
		validation.Field(&s.To, validation.Required.Error("to is required")),
		validation.Field(&s.Text, validation.Required.Error("text is required")),
	)
}
