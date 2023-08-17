package dto

import (
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Frequency string

const (
	FrequencyYearly  Frequency = "YEAR"
	FrequencyMonthly Frequency = "MONTH"
	FrequencyWeekly  Frequency = "WEEK"
	FrequencyDaily   Frequency = "DAY"
)

type Price struct {
	ID             uuid.UUID       `json:"id"`
	Name           string          `json:"name"`
	ProductID      uuid.UUID       `json:"product_id"`
	Product        Product         `json:"-"`
	Branch         Branch          `json:"-"`
	Merchant       Merchant        `json:"-"`
	Currency       Currency        `json:"-"`
	CurrencyID     uuid.UUID       `json:"currency_id"`
	Description    string          `json:"description"`
	Amount         decimal.Decimal `json:"amount"`
	Expiration     time.Time       `json:"expiration"`
	Status         Status          `json:"status"`
	Frequency      Frequency       `json:"frequency"`
	RecurringCycle int64           `json:"recurring_cycle"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}
