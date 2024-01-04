package dto

import "paymentgateway/internal/constant"

type PaymentVerificationRespnse struct {
	ID          string               `json:"id,omitempty"`
	PaymentType constant.PaymentType `json:"payment_type"`
	Status      constant.Status      `json:"status,omitempty"`
}
