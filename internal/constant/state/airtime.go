package state

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/shopspring/decimal"
)

type AirtimeConfig struct {
	ServiceID        string          `json:"service_id"`
	SpID             string          `json:"sp_id"`
	SpPassword       string          `json:"sp_password"`
	MSISDN           string          `json:"customer_phone_number"`
	Currency         string          `json:"currency"`
	Amount           decimal.Decimal `json:"amount"`
	ChargeCode       string          `json:"charge_code"`
	AcknowledgmentID string          `json:"acknowledgment_id"`
	SDPChargeURL     string          `json:"sdp_charge_url"`
}

func (s AirtimeConfig) Validate() error {
	return validation.ValidateStruct(&s,
		validation.Field(&s.ServiceID, validation.Required.Error("service_id is required")),
		validation.Field(&s.SpID, validation.Required.Error("sp_id is required")),
		validation.Field(&s.SpPassword, validation.Required.Error("sp_password is required")),
		validation.Field(&s.MSISDN, validation.Required.Error("client_secret is required")),
		validation.Field(&s.Currency, validation.Required.Error("rs_id is required")),
		validation.Field(&s.Amount, validation.Required.Error("rs_secret is required")),
		validation.Field(&s.ChargeCode, validation.Required.Error("user_by_phone_url is required")),
		validation.Field(&s.AcknowledgmentID, validation.Required.Error("user_by_id_url is required")),
		validation.Field(&s.SDPChargeURL, validation.Required.Error("users_by_phone_url is required")),
	)
}
