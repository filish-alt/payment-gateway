package dto

import (
	"paymentgateway/internal/constant"
	"time"

	"github.com/google/uuid"
)

type Branch struct {
	ID                 uuid.UUID           `json:"id"`
	MerchantID         uuid.UUID           `json:"merchant_id"`
	MerchantBranchCode string              `json:"merchant_branch_code"`
	Name               string              `json:"name"`
	Phone              string              `json:"phone"`
	Address            string              `json:"address"`
	Status             constant.Status     `json:"status"`
	Email              string              `json:"email"`
	Website            string              `json:"website"`
	IsDefault          constant.StatusBool `json:"is_default"`
	CreatedAt          time.Time           `json:"created_at"`
	UpdatedAt          time.Time           `json:"updated_at"`
	DeletedAt          time.Time           `json:"deleted_at"`
}
