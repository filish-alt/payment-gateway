package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Frequency string

const (
	FrequencyYearly  Status = "YEAR"
	FrequencyMonthly Status = "MONTH"
	FrequencyWeekly  Status = "WEEK"
	FrequencyDaily   Status = "DAY"
)

type Price struct {
	ID                   uuid.UUID       `json:"id"`
	Name                 string          `json:"name"`
	ProductAndServicesID uuid.UUID       `json:"product_and_services_id"`
	CurrencyID           uuid.UUID       `json:"currency_id"`
	Description          string          `json:"description"`
	Amount               decimal.Decimal `json:"amount"`
	Expiration           time.Time       `json:"expiration"`
	Status               Status          `json:"status"`
	Frequency            Frequency       `json:"frequency"`
	RecurringCycle       int64           `json:"recurring_cycle"`
	CreatedAt            time.Time       `json:"created_at"`
	UpdatedAt            time.Time       `json:"updated_at"`
	DeletedAt            time.Time       `json:"deleted_at"`
}
