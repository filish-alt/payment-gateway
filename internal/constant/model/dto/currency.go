package dto

import (
	"paymentgateway/internal/constant"
	"time"

	"github.com/google/uuid"
)

type Currency struct {
	ID        uuid.UUID       `json:"id,omitempty"`
	Name      string          `json:"name,omitempty"`
	Code      string          `json:"code,omitempty"`
	Status    constant.Status `json:"status,omitempty"`
	CreatedAt time.Time       `json:"created_at,omitempty"`
	UpdatedAt time.Time       `json:"updated_at,omitempty"`
}
