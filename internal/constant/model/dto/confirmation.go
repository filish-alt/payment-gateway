package dto

import "paymentgateway/internal/constant"

type SubscriptionPaymentConfirmation struct {
	Payment                PaymentIntent
	PaymentMethodName      constant.PaymentProvider
	UniqueRefNo            string
	TransTime              string
	PaymentProviderAccount string
	// If the payment was successful then set to "Yes"
	// otherwise set to "NO"
	PaymentSucceeded constant.StatusBool
	ReasonFailed     string
}
