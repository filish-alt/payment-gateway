package state

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type CallBackConfig struct {
	MaxDelay     time.Duration `json:"max_delay"`
	BaseDelay    time.Duration `json:"base_delay"`
	TriggerLimit int64         `json:"trigger_limit"`
}

func (c CallBackConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.BaseDelay, validation.Required.Error("base delay is required")),
		validation.Field(&c.MaxDelay, validation.Required.Error("max delay is required")),
		validation.Field(&c.TriggerLimit, validation.Required.Error("trigger limit is required")),
	)
}
