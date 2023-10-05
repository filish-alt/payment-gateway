package dto

import (
	"paymentgateway/internal/constant"
	"time"

	"github.com/google/uuid"
)

type Users struct {
	ID        uuid.UUID
	SsoID     string
	Status    constant.Status
	CreatedAt time.Time
	UpdatedAt time.Time
}
