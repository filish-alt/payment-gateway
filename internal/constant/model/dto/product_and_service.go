package dto

import (
	"time"

	"github.com/google/uuid"
)

type ProductAndService struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	BranchID    uuid.UUID  `json:"branch_id"`
	BusinessID  uuid.UUID  `json:"business_id"`
	Description string     `json:"description"`
	Status      StatusBool `json:"status"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   time.Time  `json:"deleted_at"`
}
