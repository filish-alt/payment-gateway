package state

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

/*
*************************************************
config models for Awash Bank Integration
*************************************************
*/

// AwashConfig represents the configuration for Awash bank integration
type AwashConfig struct {
	PaymentInitiateURL string `json:"payment_initiate_url"`
	PaymentStatusURL   string `json:"payment_status_url"`
	MerchantCode       string `json:"merchant_code"`
	MerchantTill       string `json:"merchant_till"`
	Password           string `json:"password"`
	TimeoutSeconds     int    `json:"timeout_seconds"`
	CallbackURL        string `json:"callback_url,omitempty"`
}

// Validate validates the AwashConfig
func (config AwashConfig) Validate() error {
	return validation.ValidateStruct(&config,
		validation.Field(&config.PaymentInitiateURL,
			validation.Required.Error("payment initiate URL is required"),
			is.URL.Error("payment initiate URL must be a valid URL")),
		validation.Field(&config.PaymentStatusURL,
			validation.Required.Error("payment status URL is required"),
			is.URL.Error("payment status URL must be a valid URL")),
		validation.Field(&config.MerchantCode,
			validation.Required.Error("merchant code is required")),
		validation.Field(&config.MerchantTill,
			validation.Required.Error("merchant till is required")),
		validation.Field(&config.Password,
			validation.Required.Error("password is required")),
		validation.Field(&config.TimeoutSeconds,
			validation.Required.Error("timeout seconds is required"),
			validation.Min(1).Error("timeout must be at least 1 second"),
			validation.Max(300).Error("timeout must not exceed 300 seconds")),
		validation.Field(&config.CallbackURL,
			validation.Required.Error("callback URL is required"),
			is.URL.Error("callback URL must be a valid URL")),
	)
}
