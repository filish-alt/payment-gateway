package state

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type QRCodeConfig struct {
	Logo            string        `json:"logo,omitempty"`
	ProcessURL      string        `json:"process_url,omitempty"`
	Secret          string        `json:"secret,omitempty"`
	PaymentURL      string        `json:"payment_url,omitempty"`
	TokenExpireTime time.Duration `json:"token_expire_time,omitempty"`
}

func (q QRCodeConfig) Validate() error {
	return validation.ValidateStruct(&q,
		validation.Field(&q.Logo, validation.Required.Error("QRCode logo is required")),
		validation.Field(&q.ProcessURL, validation.Required.Error("QRCode ProcessURL is required")),
		validation.Field(&q.Secret, validation.Required.Error("QRCode Secret code is required")),
		validation.Field(&q.PaymentURL, validation.Required.Error("QRCode PaymentURL  is required")),
		validation.Field(&q.TokenExpireTime, validation.Required.Error("QRCode TokenExpireTime is required")))
}
