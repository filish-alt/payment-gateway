package state

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// type Domain string
type AuthDomains struct {
	Merchant Domain
	System   Domain
	User     Domain
}
type Domain struct {
	Name string
	ID   string
}

func (a AuthDomains) Validate() error {
	return validation.Validate([]string{
		a.Merchant.ID, a.System.ID, a.User.ID,
	}, validation.Each(validation.Required))
}

type AmharaBankConfig struct {
	BaseURL                 string
	AuthenticatePath        string
	MakeTransactionPath     string
	ValidateTransactionPath string
	UserName                string
	Password                string
}

func (a AmharaBankConfig) Validate() error {
	return validation.Validate([]string{
		a.BaseURL, a.AuthenticatePath, a.MakeTransactionPath,
		a.ValidateTransactionPath, a.UserName, a.Password,
	}, validation.Each(validation.Required))
}
