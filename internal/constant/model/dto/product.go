package dto

import (
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
)

type Product struct {
	ID            uuid.UUID              `json:"id,omitempty"`
	Name          string                 `json:"name,omitempty"`
	BranchID      uuid.UUID              `json:"branch_id,omitempty"`
	MerchantID    uuid.UUID              `json:"merchant_id,omitempty"`
	Prices        []Price                `json:"prices,omitempty"`
	UpgradePolicy constant.UpgradePolicy `json:"upgrade_policy,omitempty"`
	Description   string                 `json:"description,omitempty"`
	Status        constant.Status        `json:"status,omitempty"`
	CreatedAt     time.Time              `json:"created_at,omitempty"`
	UpdatedAt     time.Time              `json:"updated_at,omitempty"`
}

type CreateProduct struct {
	Name        string    `json:"name"`
	BranchID    uuid.UUID `json:"branch_id"`
	Description string    `json:"description"`
}

func (c CreateProduct) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Name,
			validation.Required.Error("product name is required"),
		),
	)
}

type UpdateProduct struct {
	ID            uuid.UUID              `json:"-"`
	MerchantID    uuid.UUID              `json:"-"`
	Name          string                 `json:"name,omitempty"`
	Description   string                 `json:"description,omitempty"`
	UpgradePolicy constant.UpgradePolicy `json:"upgrade_policy,omitempty"`
	Status        string                 `json:"status,omitempty"`
}

func (c UpdateProduct) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.UpgradePolicy,
			validation.In(
				constant.UpgradePolicyAdded,
				constant.UpgradePolicyCanceled,
				constant.UpgradePolicyOverwrite,
			).Error("invalid upgrade policy provided"),
		),
		validation.Field(&c.Status,
			validation.In(
				string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			).Error("invalid product status provided"),
		),
	)
}
