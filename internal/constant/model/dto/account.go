package dto

import (
	"paymentgateway/internal/constant"
	"time"

	"github.com/shopspring/decimal"
)

type AccountDetail struct {
	ID             string                 `db:"id,omitempty"`
	ParentID       string                 `json:"parent_id,omitempty"`
	Name           string                 `json:"name,omitempty"`
	AccountHolder  string                 `json:"account_holder,omitempty"`
	NormalBalance  string                 `json:"normal_balance,omitempty"`
	Status         constant.AccountStatus `json:"status,omitempty"`
	Type           constant.AccountType   `json:"type,omitempty"`
	Balance        decimal.Decimal        `json:"balance,omitempty"`
	OpeningBalance decimal.Decimal        `json:"opening_balance,omitempty"`
	CanGoNegative  bool                   `json:"can_go_negative,omitempty"`
	IsInternal     bool                   `json:"is_internal,omitempty"`

	CreatedAt time.Time `json:"created_at,omitempty"`
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}
