package state

import validation "github.com/go-ozzo/ozzo-validation/v4"

type Zemen struct {
	Biller
	ID                   string
	BaseURL              string
	ValidateCustomerPath string
	RequestPaymentPath   string
}

type Biller struct {
	Username string
	Password string
	Secret   string
}

func (z Zemen) Validate() error {
	biller := validation.ValidateStruct(&z.Biller,
		validation.Field(&z.Biller.Username, validation.Required.Error("username is required")),
		validation.Field(&z.Biller.Password, validation.Required.Error("password is required")),
		validation.Field(&z.Biller.Secret, validation.Required.Error("secret is required")),
	)
	zemen := validation.ValidateStruct(&z,
		validation.Field(&z.ID, validation.Required.Error("id is required")),
		validation.Field(&z.BaseURL, validation.Required.Error("base url is required")),
		validation.Field(&z.ValidateCustomerPath, validation.Required.Error("validate customer path is required")),
		validation.Field(&z.RequestPaymentPath, validation.Required.Error("request payment path is required")),
	)

	return validation.Errors{
		"biller": biller,
		"zemen":  zemen,
	}.Filter()
}
