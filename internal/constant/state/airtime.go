package state

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type AirtimeConfig struct {
	RecurringCut int64  `json:"recurring_cut"`
	SpID         string `json:"sp_id"`
	SpPassword   string `json:"sp_password"`
	ChargeCode   string `json:"charge_code"`
	SDPChargeURL string `json:"sdp_charge_url"`
}

func (s AirtimeConfig) Validate() error {
	return validation.ValidateStruct(&s,
		validation.Field(&s.SpID, validation.Required.Error("sp_id is required")),
		validation.Field(&s.SpPassword, validation.Required.Error("sp_password is required")),
		validation.Field(&s.SDPChargeURL, validation.Required.Error("users_by_phone_url is required")),
	)
}
