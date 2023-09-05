package persistencedb

import (
	"context"
	"database/sql"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/response"
	"time"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Productrow struct {
	ID            uuid.UUID
	Name          string
	BranchID      uuid.UUID
	MerchantID    uuid.UUID
	Description   string
	Status        constant.Status
	UpgradePolicy db.UpgradePolicy
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     time.Time
}
type Prices struct {
	ID                      uuid.UUID
	Name                    string
	ProductID               uuid.UUID
	CurrencyID              uuid.UUID
	Description             sql.NullString
	Amount                  decimal.NullDecimal
	Expiration              sql.NullTime
	Frequency               constant.Frequency
	FrequencyInterval       sql.NullInt64
	Status                  constant.Status
	RecurringCycle          sql.NullInt64
	GracePeriod             string
	ImmediateCancellRequire constant.StatusBool
	CreatedAt               time.Time
	UpdatedAt               time.Time
	Product                 Productrow
	Currency                db.Currency
}

func (q *PersistenceDB) GetAllProductPrices(ctx context.Context,
	param pagewave.FilterParams) ([]Prices, *response.MetaData, error) {
	filter := pagewave.GetFilterSQLWithCustomWhere("p.deleted_at IS NULL", param)
	filter.GroupBy = `pr.id,cu.id,p.id,total_count`
	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		"pr.id",
		"pr.name",
		"pr.product_id",
		"pr.currency_id",
		"pr.description",
		"pr.amount",
		"pr.expiration",
		"pr.frequency",
		"pr.frequency_interval",
		"pr.status",
		"pr.recurring_cycle",
		"pr.grace_period::string",
		"pr.immediate_cancell_require",
		"pr.created_at",
		"pr.updated_at",
		`json_build_object(
						'id', cu.id, 
						'name', cu.name, 
						'code', cu.code, 
						'status', cu.status, 
						'created_at',cu.created_at,
						'updated_at',cu.updated_at)AS currency,
		json_build_object(
						'id', p.id, 
						'name', p.name, 
						'branch_id', p.branch_id, 
						'description', p.description, 
						'status', p.status, 
						'created_at',p.created_at,
						'updated_at',p.updated_at) AS product`,
	}, pagewave.Table{
		Name:  "prices",
		Alias: "pr",
	}, []pagewave.JOIN{
		{
			Table: pagewave.Table{
				Name:  "products",
				Alias: "p",
			},
			JoinType: "JOIN",
			On:       "pr.product_id=p.id",
		},
		{
			Table: pagewave.Table{
				Name:  "currencies",
				Alias: "cu",
			},
			JoinType: "JOIN",
			On:       "pr.currency_id=cu.id",
		},
	}, filter)
	rows, err := q.pool.Query(ctx, sql)
	fmt.Println(sql)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	pricesList := []Prices{}
	var count int

	for rows.Next() {
		var i Prices
		if err := rows.Scan(
			&i.ID,
			&i.Name,
			&i.ProductID,
			&i.CurrencyID,
			&i.Description,
			&i.Amount,
			&i.Expiration,
			&i.Frequency,
			&i.FrequencyInterval,
			&i.Status,
			&i.RecurringCycle,
			&i.GracePeriod,
			&i.ImmediateCancellRequire,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.Currency,
			&i.Product,
			&count,
		); err != nil {
			return nil, nil, err
		}

		pricesList = append(pricesList, i)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return pricesList, &response.MetaData{Total: count, FilterParams: param}, nil
}
