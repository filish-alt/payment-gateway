package persistencedb

import (
	"context"
	"database/sql"
	"fmt"
	"paymentgateway/internal/constant/model/response"
	"time"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type GetDiscountListRow struct {
	DiscountCodesID           uuid.UUID
	MerchantDiscountCode      string
	MerchantID                uuid.UUID
	MerchantDiscountStatus    Status
	MerchantDiscountCreatedAt time.Time
	MerchantDiscountUpdatedAt time.Time
	ID                        uuid.UUID
	PriceIds                  []uuid.UUID
	PaymentMethodIds          []uuid.UUID
	MaxBudget                 sql.NullInt64
	MaxRedemption             sql.NullInt64
	MaxRedemptionPerUser      int64
	EffectiveTo               time.Time
	EffectiveFrom             time.Time
	Duration                  DurationEnum
	NumberOfCycles            sql.NullInt64
	DiscountType              DiscountType
	Amount                    decimal.Decimal
	CurrencyID                uuid.UUID
	Status                    Status
	CreatedAt                 time.Time
	UpdatedAt                 time.Time
}
type DurationEnum string

const (
	DurationEnumFOREVER   DurationEnum = "FOREVER"
	DurationEnumONCE      DurationEnum = "ONCE"
	DurationEnumREPEATING DurationEnum = "REPEATING"
)

type Status string

const (
	StatusACTIVE   Status = "ACTIVE"
	StatusINACTIVE Status = "INACTIVE"
	StatusPENDING  Status = "PENDING"
)

type DiscountType string

const (
	DiscountTypePERCENT DiscountType = "PERCENT"
	DiscountTypeFLAT    DiscountType = "FLAT"
)

func (q *PersistenceDB) GetAllDiscounts(ctx context.Context,
	param pagewave.FilterParams, merchanID uuid.UUID) ([]GetDiscountListRow, *response.MetaData, error) {
	filter := pagewave.GetFilterSQLWithCustomWhere(fmt.Sprintf(
		"md.deleted_at IS NULL and d.deleted_at IS NULL and md.merchant_id='%v'",
		merchanID,
	), param)
	q.log.Info(ctx, fmt.Sprintf("filter query:%v", filter))
	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		`
			d.id,
			d.price_ids,
			d.payment_method_ids,
			d.max_budget,
			d.max_redemption,
			d.max_redemption_per_user,
			d.effective_to,
			d.effective_from,
			d.duration,
			d.number_of_cycles,
			d.discount_type,
			d.amount,
			d.currency_id,
			d.status,
			d.created_at,
			d.updated_at`,
	}, pagewave.Table{
		Name:  "discount_codes",
		Alias: "md",
	}, []pagewave.JOIN{
		{
			Table: pagewave.Table{
				Name:  "discounts",
				Alias: "d",
			},
			JoinType: "JOIN",
			On:       "md.id = d.discount_codes_id",
		},
	}, filter)
	rows, err := q.pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var items []GetDiscountListRow
	var count int
	for rows.Next() {
		var i GetDiscountListRow
		if err := rows.Scan(
			&i.ID,
			&i.PriceIds,
			&i.PaymentMethodIds,
			&i.MaxBudget,
			&i.MaxRedemption,
			&i.MaxRedemptionPerUser,
			&i.EffectiveTo,
			&i.EffectiveFrom,
			&i.Duration,
			&i.NumberOfCycles,
			&i.DiscountType,
			&i.Amount,
			&i.CurrencyID,
			&i.Status,
			&i.CreatedAt,
			&i.UpdatedAt,
			&count,
		); err != nil {
			return nil, nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return items, &response.MetaData{Total: count, FilterParams: param}, nil
}
func (q *PersistenceDB) GetAllDiscountCodes(ctx context.Context,
	param pagewave.FilterParams, merchanID uuid.UUID) ([]GetDiscountListRow, *response.MetaData, error) {
	filter := pagewave.GetFilterSQLWithCustomWhere(fmt.Sprintf(
		"md.deleted_at IS NULL and d.deleted_at IS NULL and md.merchant_id='%v'",
		merchanID,
	), param)
	q.log.Info(ctx, fmt.Sprintf("filter query:%v", filter))
	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		`
			md.id AS discount_codes_id,
			md.code AS merchant_discount_code,
			md.merchant_id As merchant_id,
			md.status AS merchant_discount_Status,
			md.created_at AS merchant_discount_created_at,
			md.updated_at AS merchant_discount_updated_at,
			d.id,
			d.price_ids,
			d.payment_method_ids,
			d.max_budget,
			d.max_redemption,
			d.max_redemption_per_user,
			d.effective_to,
			d.effective_from,
			d.duration,
			d.number_of_cycles,
			d.discount_type,
			d.amount,
			d.currency_id,
			d.status,
			d.created_at,
			d.updated_at`,
	}, pagewave.Table{
		Name:  "discount_codes",
		Alias: "md",
	}, []pagewave.JOIN{
		{
			Table: pagewave.Table{
				Name:  "discounts",
				Alias: "d",
			},
			JoinType: "JOIN",
			On:       "md.id = d.discount_codes_id",
		},
	}, filter)
	rows, err := q.pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var items []GetDiscountListRow
	var count int
	for rows.Next() {
		var i GetDiscountListRow
		if err := rows.Scan(
			&i.DiscountCodesID,
			&i.MerchantDiscountCode,
			&i.MerchantID,
			&i.MerchantDiscountStatus,
			&i.MerchantDiscountCreatedAt,
			&i.MerchantDiscountUpdatedAt,
			&i.ID,
			&i.PriceIds,
			&i.PaymentMethodIds,
			&i.MaxBudget,
			&i.MaxRedemption,
			&i.MaxRedemptionPerUser,
			&i.EffectiveTo,
			&i.EffectiveFrom,
			&i.Duration,
			&i.NumberOfCycles,
			&i.DiscountType,
			&i.Amount,
			&i.CurrencyID,
			&i.Status,
			&i.CreatedAt,
			&i.UpdatedAt,
			&count,
		); err != nil {
			return nil, nil, err
		}
		items = append(items, i)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return items, &response.MetaData{Total: count, FilterParams: param}, nil
}
