package dto

import (
	"paymentgateway/internal/constant"
	"time"

	"github.com/google/uuid"
)

type Currency struct {
	ID        uuid.UUID       `json:"id"`
	Name      string          `json:"name"`
	Code      string          `json:"code"`
	Status    constant.Status `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}
