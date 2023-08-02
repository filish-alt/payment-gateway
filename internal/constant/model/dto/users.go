package dto

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type Users struct {
	ID        uuid.UUID
	SsoID     uuid.UUID
	Phone     string
	Email     string
	CreatedAt time.Time
	UpdatedAt sql.NullTime
	DeletedAt sql.NullTime
	Status    string
}
type CreateuserRequest struct {
	SsoID uuid.UUID
	Phone string
	Email string
}
