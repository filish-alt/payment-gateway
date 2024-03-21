package dto

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
)

type SMS struct {
	To          string `json:"to"`
	Text        string `json:"text"`
	DLRURL      string `json:"dlr_url"`
	Description string `json:"-"`
}

func (s SMS) Validate() error {
	return validation.ValidateStruct(&s,
		validation.Field(&s.To, validation.Required.Error("to is required")),
		validation.Field(&s.Text, validation.Required.Error("text is required")),
		validation.Field(&s.DLRURL, validation.Required.Error("dlr_url is required")),
	)
}

type SMSBlacklistNumber struct {
	ID          uuid.UUID `json:"id" gorm:"default:gen_random_uuid()"`
	Phone       string    `json:"phone"`
	Description string    `json:"description"`
	ExpiredAt   time.Time `json:"expired_at"`
}
