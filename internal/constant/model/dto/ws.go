package dto

import "paymentgateway/internal/constant"

type PaymentVerification struct {
	ID          string               `json:"id,omitempty"`
	PaymentType constant.PaymentType `json:"payment_type"`
}
type PaymentVerificationRespnse struct {
	PaymentVerification
	Status constant.Status `json:"status,omitempty"`
}
