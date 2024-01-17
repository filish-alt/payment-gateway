package paymentproviderconfig

import (
	"database/sql"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/goccy/go-json"
	"github.com/google/uuid"
)

type CreatePaymentProvider struct {
	MerchantID      uuid.UUID
	PaymentMethodID uuid.UUID
	Config          []byte
}
type CreatePaymentProviderParam struct {
	Config interface{} `json:"config"`
}

func Validate(config []byte, name constant.PaymentProvider) error {
	fmt.Printf("config: %v", config)
	return validation.Validate(
		validation.Field(&config, validation.Required.Error("config value is required"),
			validation.By(func(value interface{}) error {
				switch name {
				case constant.Telebirr:
					values := telebirr.TLConfig{}
					err := json.Unmarshal(config, &values)
					if err != nil {
						return fmt.Errorf("invalid config value")
					}
					err = telebirr.ValidateTelebirrConfig(values)
					if err != nil {
						return err
					}
				case constant.EnatBank:
					values := state.EnatBankConfig{}
					err := json.Unmarshal(config, &values)
					if err != nil {
						return fmt.Errorf("invalid config value")
					}
					err = values.Validate()
					if err != nil {
						return err
					}
				case constant.Amharabank:
					values := telebirr.TLConfig{}
					err := json.Unmarshal(config, &values)
					if err != nil {
						return fmt.Errorf("invalid config value")
					}
					err = telebirr.ValidateTelebirrConfig(values)
					if err != nil {
						return err
					}
				case constant.EtSwitch:
					values := telebirr.TLConfig{}
					err := json.Unmarshal(config, &values)
					if err != nil {
						return fmt.Errorf("invalid config value")
					}
					err = telebirr.ValidateTelebirrConfig(values)
					if err != nil {
						return err
					}
				case constant.Zemen:
					values := telebirr.TLConfig{}
					err := json.Unmarshal(config, &values)
					if err != nil {
						return fmt.Errorf("invalid config value")
					}
					err = telebirr.ValidateTelebirrConfig(values)
					if err != nil {
						return err
					}
				case constant.MPesa:
					values := telebirr.TLConfig{}
					err := json.Unmarshal(config, &values)
					if err != nil {
						return fmt.Errorf("invalid config value")
					}
					err = telebirr.ValidateTelebirrConfig(values)
					if err != nil {
						return err
					}
				}
				return nil
			}),
		))
}

type CheckMerchantProviderConfig struct {
	MerchantID      uuid.UUID
	PaymentMethodID uuid.UUID
}
type PaymentProviderConfig struct {
	ID              uuid.UUID
	MerchantID      uuid.UUID
	PaymentMethodID uuid.UUID
	Config          map[string]any
	Status          constant.Status
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       sql.NullTime
}
