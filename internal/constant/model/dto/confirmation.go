package dto

import (
	"paymentgateway/internal/constant"

	"github.com/google/uuid"
)

type SubscriptionPaymentConfirmation struct {
	Payment                 PaymentIntent
	PaymentMethodName       constant.PaymentProvider
	UniqueRefNo             string
	TransTime               string
	PaymentProviderAccount  string
	MerchantProviderAccount string
	// If the payment was successful then set to "Yes"
	// otherwise set to "NO"
	PaymentSucceeded constant.StatusBool
	ReasonFailed     string
}

type WebPaymentConfirmation struct {
	PaymentID               uuid.UUID
	PaymentMethodName       constant.PaymentProvider
	UniqueRefNo             string
	TransTime               string
	PaymentProviderAccount  string
	MerchantProviderAccount string
	PaymentSucceeded        constant.StatusBool
	ReasonFailed            string
}
