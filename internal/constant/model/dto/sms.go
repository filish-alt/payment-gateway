package dto

import (
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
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

type BlacklistNumber struct {
	ID          uuid.UUID `json:"id" gorm:"default:gen_random_uuid()"`
	Phone       string    `json:"phone"`
	Description string    `json:"description"`
	ExpiredAt   time.Time `json:"expired_at"`
}
