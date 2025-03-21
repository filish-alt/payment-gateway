package dto

import (
	"paymentgateway/internal/constant"
	"time"

	"github.com/google/uuid"
)

// Branch represents the details of a branch.
type Branch struct {
	// Unique identifier for the branch.
	ID uuid.UUID `json:"id"`
	// Identifier of the associated merchant.
	MerchantID uuid.UUID `json:"merchant_id"`
	// Code of the merchant branch.
	MerchantBranchCode string `json:"merchant_branch_code"`
	// Name of the branch.
	Name string `json:"name"`
	// Phone number of the branch.
	Phone string `json:"phone"`
	// Address of the branch.
	Address string `json:"address"`
	// Status of the branch.
	// * PENDING
	// * ACTIVE
	// * INACTIVE
	Status constant.Status `json:"status"`
	// Email address of the branch.
	Email string `json:"email"`
	// Website of the branch.
	Website string `json:"website"`
	// Indicates if the branch is the default branch.
	// * YES
	// * NO
	IsDefault constant.StatusBool `json:"is_default"`
	// Timestamp when the branch was created.
	CreatedAt time.Time `json:"created_at"`
	// Timestamp when the branch was last updated.
	UpdatedAt time.Time `json:"updated_at"`
	// Timestamp when the branch was deleted.
	DeletedAt time.Time `json:"deleted_at"`
}
