package persistencedb

import (
	"context"
	"database/sql"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/response"
	"time"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type GetDiscountListRow struct {
	ID                     uuid.UUID
	PaymentMethodIDs       []uuid.UUID
	MaxBudget              sql.NullInt64
	MaxRedemption          sql.NullInt64
	MaxRedemptionPerUser   int64
	EffectiveTo            time.Time
	EffectiveFrom          time.Time
	Duration               constant.Duration
	NumberOfCycles         sql.NullInt64
	DiscountType           constant.AmountType
	Amount                 decimal.Decimal
	CurrencyID             uuid.UUID
	Status                 constant.Status
	CreatedAt              time.Time
	PaymentType            constant.PaymentType
	UpdatedAt              time.Time
	PlantDiscountID        uuid.NullUUID
	PlanDiscountDiscountID uuid.NullUUID
	PlanDiscountPriceID    uuid.NullUUID
	PlandDiscountAmount    decimal.NullDecimal
	PlanDiscountCreatedAt  sql.NullTime
	PlanDiscountUpdatedAt  sql.NullTime
}
type GetDiscountCodesListRow struct {
	DiscountCodesID           uuid.UUID
	MerchantDiscountCode      string
	MerchantID                uuid.UUID
	MerchantDiscountStatus    constant.Status
	MerchantDiscountCreatedAt time.Time
	MerchantDiscountUpdatedAt time.Time
}

func (q *PersistenceDB) GetAllDiscounts(
	ctx context.Context,
	param pagewave.FilterParams,
	discountCode string) ([]GetDiscountListRow, *response.MetaData, error) {

	filter := pagewave.GetFilterSQLWithCustomWhere(
		fmt.Sprintf("md.deleted_at IS NULL and d.deleted_at IS NULL and md.code='%v'", discountCode),
		param)

	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		`
			d.id,
			d.payment_type,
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
			d.updated_at,
			pd.id,
			pd.discount_id,
			pd.price_id,
			pd.amount,
			pd.created_at,
			pd.updated_at`,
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
		{
			Table: pagewave.Table{
				Name:  "plan_discounts",
				Alias: "pd",
			},
			JoinType: "LEFT JOIN",
			On:       "d.id = pd.discount_id",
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
			&i.PaymentType,
			&i.PaymentMethodIDs,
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
			&i.PlantDiscountID,
			&i.PlanDiscountDiscountID,
			&i.PlanDiscountPriceID,
			&i.PlandDiscountAmount,
			&i.PlanDiscountCreatedAt,
			&i.PlanDiscountUpdatedAt,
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
	param pagewave.FilterParams) ([]GetDiscountCodesListRow, *response.MetaData, error) {

	filter := pagewave.GetFilterSQLWithCustomWhere("md.deleted_at IS NULL", param)
	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		`
			md.id AS discount_codes_id,
			md.code AS merchant_discount_code,
			md.merchant_id As merchant_id,
			md.status AS merchant_discount_Status,
			md.created_at AS merchant_discount_created_at,
			md.updated_at AS merchant_discount_updated_at`,
	}, pagewave.Table{
		Name:  "discount_codes",
		Alias: "md",
	}, nil, filter)
	rows, err := q.pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var items []GetDiscountCodesListRow
	var count int
	for rows.Next() {
		var i GetDiscountCodesListRow
		if err := rows.Scan(
			&i.DiscountCodesID,
			&i.MerchantDiscountCode,
			&i.MerchantID,
			&i.MerchantDiscountStatus,
			&i.MerchantDiscountCreatedAt,
			&i.MerchantDiscountUpdatedAt,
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
