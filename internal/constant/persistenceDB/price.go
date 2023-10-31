package persistencedb

import (
	"context"
	"database/sql"
	"paymentgateway/internal/constant/model/db"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"github.com/shopspring/decimal"
)

const updatePriceConfig = `
UPDATE prices SET
"name" = COALESCE($3, prices.name),
"currency_id" = COALESCE($4, prices.currency_id),
"description" = COALESCE($5, prices.description),
"amount" = COALESCE($6, prices.amount),
"expiration" = COALESCE($7, prices.expiration),
"frequency" = COALESCE($8, prices.frequency),
"extra" = COALESCE($9, prices.extra),
"recurring_cycle" = (CASE
    WHEN $10 > 0 THEN $10
    ELSE prices.recurring_cycle
  END),
"immediate_cancell_require" = COALESCE($11, prices.immediate_cancell_require),
"frequency_interval" = (CASE
    WHEN $12 > 0 THEN $12
    ELSE prices.frequency_interval
  END),
"grace_period" = (CASE
    WHEN $13 > 0 THEN $13::interval
    ELSE prices.grace_period
  END),
"updated_at"=now()
From products, merchants
WHERE prices.id = $1 AND prices.deleted_at IS NULL
And products.id = prices.product_id AND products.deleted_at IS NULL
And merchants.id = $2 AND merchants.deleted_at IS NULL
RETURNING
    prices.id,
    prices.name,
    prices.product_id,
    prices.currency_id,
    prices.description,
    prices.amount,
    prices.expiration,
    prices.frequency,
    prices.extra,
    prices.recurring_cycle,
    prices.immediate_cancell_require,
    prices.created_at,
	prices.updated_at,
	prices.frequency_interval,
    prices.grace_period::string,
    prices.status
`

type UpdatePriceConfigParams struct {
	ID                      uuid.UUID
	MerchantID              uuid.UUID
	Name                    sql.NullString
	CurrencyID              uuid.NullUUID
	Description             sql.NullString
	Amount                  decimal.NullDecimal
	Expiration              sql.NullTime
	Frequency               db.NullFrequency
	Extra                   pgtype.JSON
	RecurringCycle          sql.NullInt64
	ImmediateCancellRequire db.NullStatusBool
	GracePeriod             sql.NullString
	FrequencyInterval       sql.NullInt64
}

type UpdatePriceConfigRow struct {
	ID                      uuid.UUID
	Name                    string
	ProductID               uuid.UUID
	CurrencyID              uuid.UUID
	Description             sql.NullString
	Amount                  decimal.NullDecimal
	Expiration              sql.NullTime
	Frequency               db.Frequency
	Extra                   pgtype.JSON
	RecurringCycle          sql.NullInt64
	ImmediateCancellRequire db.StatusBool
	CreatedAt               time.Time
	UpdatedAt               time.Time
	FrequencyInterval       sql.NullInt64
	GracePeriod             sql.NullString
	Status                  db.Status
}

func (q *PersistenceDB) UpdatePriceConfig(ctx context.Context,
	arg UpdatePriceConfigParams) (*UpdatePriceConfigRow, error) {
	row := q.pool.QueryRow(ctx, updatePriceConfig,
		arg.ID,
		arg.MerchantID,
		arg.Name,
		arg.CurrencyID,
		arg.Description,
		arg.Amount,
		arg.Expiration,
		arg.Frequency,
		arg.Extra,
		arg.RecurringCycle,
		arg.ImmediateCancellRequire,
		arg.GracePeriod,
		arg.FrequencyInterval,
	)
	var i UpdatePriceConfigRow
	err := row.Scan(
		&i.ID,
		&i.Name,
		&i.ProductID,
		&i.CurrencyID,
		&i.Description,
		&i.Amount,
		&i.Expiration,
		&i.Frequency,
		&i.Extra,
		&i.RecurringCycle,
		&i.ImmediateCancellRequire,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.FrequencyInterval,
		&i.GracePeriod,
		&i.Status,
	)
	return &i, err
}
