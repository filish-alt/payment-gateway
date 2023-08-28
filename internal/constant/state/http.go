package state

import validation "github.com/go-ozzo/ozzo-validation/v4"

type HTTPTransport struct {
	MaxIdleConnsPerHost int
	MaxIdleConns        int
	MaxConnsPerHost     int
}

func (a HTTPTransport) Validate() error {
	return validation.Validate([]int{
		a.MaxConnsPerHost, a.MaxIdleConns, a.MaxIdleConnsPerHost,
	}, validation.Each(validation.Required))
}
