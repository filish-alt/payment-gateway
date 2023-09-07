package persistencedb

import (
	"context"
	"database/sql"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/response"
	"time"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Product struct {
	ID            uuid.UUID
	Name          sql.NullString
	BranchID      uuid.NullUUID
	MerchantID    uuid.UUID
	Description   sql.NullString
	Status        db.Status
	UpgradePolicy db.UpgradePolicy
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     sql.NullTime
	Prices        []Price
}
type Price struct {
	ID                uuid.UUID
	Name              string
	ProductID         uuid.UUID
	CurrencyID        uuid.UUID
	Description       string
	Amount            decimal.NullDecimal
	Expiration        time.Time
	Frequency         db.Frequency
	Status            db.Status
	Currency          db.Currency
	Product           db.Product
	RecurringCycle    sql.NullInt64
	FrequencyInterval sql.NullInt64
	GracePeriod       sql.NullString
	CreatedAt         time.Time
	UpdatedAt         time.Time
	DeletedAt         sql.NullTime
}

func (q *PersistenceDB) GetAllProducts(ctx context.Context,
	param pagewave.FilterParams) ([]Product, *response.MetaData, error) {

	filterParam := pagewave.GetFilterSQLWithCustomWhere("p.deleted_at IS NULL", param)
	filterParam.GroupBy = `p.id,total_count`

	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		"p.id",
		"p.name",
		"p.status",
		"p.description",
		"p.branch_id",
		"p.merchant_id",
		"p.created_at",
		"p.updated_at",
		`json_agg(json_build_object(
					'id', pr.id, 
					'name',pr.name,
					'product_id',pr.product_id,
					'currency_id',pr.currency_id,
					'description',pr.description,
					'amount',pr.amount,
					'expiration',pr.expiration,
					'frequency',pr.frequency,
					'frequency_interval',pr.frequency_interval,
					'status',pr.status,
					'recurring_cycle',pr.recurring_cycle,
					'created_at',pr.created_at,
					'updated_at',pr.updated_at,
					'currency',json_build_object(
						'id', cu.id, 
						'name', cu.name, 
						'code', cu.code, 
						'status', cu.status, 
						'created_at',cu.created_at,
						'updated_at',cu.updated_at)	
					)) AS prices`,
	}, pagewave.Table{
		Name:  "products",
		Alias: "p",
	}, []pagewave.JOIN{

		{
			Table: pagewave.Table{
				Name:  "prices",
				Alias: "pr",
			},
			JoinType: "LEFT JOIN",
			On:       "p.id = pr.product_id",
		},
		{
			Table: pagewave.Table{
				Name:  "currencies",
				Alias: "cu",
			},
			JoinType: "LEFT JOIN",
			On:       "cu.id = pr.currency_id",
		},
	}, filterParam)
	rows, err := q.pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	products := []Product{}
	var count int

	for rows.Next() {
		var i Product
		if err := rows.Scan(
			&i.ID,
			&i.Name,
			&i.Status,
			&i.Description,
			&i.BranchID,
			&i.MerchantID,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.Prices,
			&count,
		); err != nil {
			return nil, nil, err
		}

		products = append(products, i)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return products, &response.MetaData{Total: count, FilterParams: param}, nil
}
