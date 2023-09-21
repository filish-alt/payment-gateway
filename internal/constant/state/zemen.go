package state

import validation "github.com/go-ozzo/ozzo-validation/v4"

type Zemen struct {
	Biller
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

	return validation.Errors{
		"biller": biller,
	}.Filter()
}
