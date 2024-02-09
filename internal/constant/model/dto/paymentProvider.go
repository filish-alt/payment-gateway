package dto

import (
	"database/sql"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/state"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/goccy/go-json"
	"github.com/google/uuid"
)

type CreatePaymentProvider struct {
	MerchantID        uuid.UUID
	PaymentMethodID   uuid.UUID
	PaymentMethodName constant.PaymentProvider
	Config            []byte
}
type CreatePaymentProviderParam struct {
	Config interface{} `json:"config"`
}

func Validate(config []byte, name constant.PaymentProvider) error {
	return validation.Validate(
		&config, validation.Required.Error("config value is required"),
		validation.By(func(value interface{}) error {
			_, err := FindConfig(config, name)
			return err
		}),
	)
}

func FindConfig(config []byte, paymentMethodName constant.PaymentProvider) (interface{}, error) {
	provider, ok := map[constant.PaymentProvider]interface{}{
		constant.Telebirr:   &state.TLConfig{},
		constant.EnatBank:   &state.EnatBankConfig{},
		constant.Amharabank: &state.AmharaBankConfig{},
		constant.EtSwitch:   &state.EtSwitchConfig{},
		constant.Zemen:      &state.Zemen{},
		constant.MPesa:      &state.MPesaConfig{},
	}[paymentMethodName]
	if ok {
		return unmarshalAndValidate(config, provider)
	}

	return nil, fmt.Errorf("payment method not supported")
}

func unmarshalAndValidate(config []byte, target interface{}) (interface{}, error) {
	err := json.Unmarshal(config, target)
	if err != nil {
		return nil, fmt.Errorf("invalid config value: %v", err)
	}

	validator, ok := target.(interface{ Validate() error })
	if !ok {
		return nil, fmt.Errorf("config value does not implement Validate() method")
	}

	err = validator.Validate()
	if err != nil {
		return nil, err
	}

	return target, nil
}

type CheckMerchantProviderConfig struct {
	MerchantID        uuid.UUID
	PaymentMethodID   uuid.UUID
	PaymentMethodName constant.PaymentProvider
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
