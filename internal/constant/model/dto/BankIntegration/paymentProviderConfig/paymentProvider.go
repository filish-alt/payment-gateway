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
	return validation.Validate(
		validation.Field(&config, validation.Required.Error("config value is required"),
			validation.By(func(value interface{}) error {
				_, err := FindConfig(config, name)
				if err != nil {
					return err
				}
				return nil
			}),
		))
}
func FindConfig(config []byte,
	paymentMethodName constant.PaymentProvider) (interface{}, error) {
	switch paymentMethodName {
	case constant.Telebirr:
		values := telebirr.TLConfig{}
		err := json.Unmarshal(config, &values)
		if err != nil {
			return nil, fmt.Errorf("invalid config value")
		}
		err = telebirr.ValidateTelebirrConfig(values)
		if err != nil {
			return nil, err
		}
		return values, nil
	case constant.EnatBank:
		values := state.EnatBankConfig{}
		err := json.Unmarshal(config, &values)
		if err != nil {
			return nil, fmt.Errorf("invalid config value")
		}
		err = values.Validate()
		if err != nil {
			return nil, err
		}
		return values, nil
	case constant.Amharabank:
		values := state.AmharaBankConfig{}
		err := json.Unmarshal(config, &values)
		if err != nil {
			return nil, fmt.Errorf("invalid config value")
		}
		err = values.Validate()
		if err != nil {
			return nil, err
		}
		return values, nil
	case constant.EtSwitch:
		values := state.EtSwitchConfig{}
		err := json.Unmarshal(nil, &values)
		if err != nil {
			return nil, fmt.Errorf("invalid config value")
		}
		err = values.Validate()
		if err != nil {
			return nil, err
		}
		return values, nil
	case constant.Zemen:
		values := state.Zemen{}
		err := json.Unmarshal(config, &values)
		if err != nil {
			return nil, fmt.Errorf("invalid config value")
		}
		err = values.Validate()
		if err != nil {
			return nil, err
		}
		return values, nil
	case constant.MPesa:
		values := state.MPesaConfig{}
		err := json.Unmarshal(config, &values)
		if err != nil {
			return nil, fmt.Errorf("invalid config value")
		}
		err = values.Validate()
		if err != nil {
			return nil, err
		}
		return values, nil
	default:
		return nil, fmt.Errorf("payment method not supported")
	}
}

type CheckMerchantProviderConfig struct {
	MerchantID      uuid.UUID
	PaymentMethodID uuid.UUID
}
type PaymentProviderConfig struct {
	ID              uuid.UUID
	MerchantID      uuid.UUID
	PaymentMethodID uuid.UUID
	Config          interface{}
	Status          constant.Status
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       sql.NullTime
}
