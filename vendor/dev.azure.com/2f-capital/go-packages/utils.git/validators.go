package utils

import (
	"errors"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
)

func CheckForNullUUID(errorMessage string) validation.RuleFunc {
	return func(value interface{}) error {
		s, ok := value.(uuid.UUID)
		if !ok {
			return errors.New("faild to parse value to uuid")
		}
		nullUUID := uuid.NullUUID{}
		if s == nullUUID.UUID {
			return errors.New(errorMessage)
		}
		return nil
	}
}

func CheckForNullUUIDString(errorMessage string) validation.RuleFunc {
	return func(value interface{}) error {
		s, ok := value.(string)
		if !ok {
			return errors.New("faild to parse value to uuid string")
		}
		id, err := uuid.Parse(s)
		if err != nil {
			return errors.New("faild to parse value to uuid string")
		}
		nullUUID := uuid.NullUUID{}
		if id == nullUUID.UUID {
			return errors.New(errorMessage)
		}
		return nil
	}
}
