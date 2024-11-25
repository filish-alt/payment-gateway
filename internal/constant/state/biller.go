package state

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type Cbemobile struct {
	ExpireAt time.Duration `json:"expire_at"`
}

func (c Cbemobile) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.ExpireAt, validation.Required.Error("expire at is required")),
	)
}
