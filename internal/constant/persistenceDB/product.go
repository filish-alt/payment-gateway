package persistencedb

import (
	"context"
	"database/sql"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"time"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"github.com/shopspring/decimal"
)

type Product struct {
	ID            uuid.UUID
	Name          sql.NullString
	BranchID      uuid.NullUUID
	MerchantID    uuid.UUID
	Merchant      dto.Merchant
	Description   sql.NullString
	Status        db.Status
	UpgradePolicy db.UpgradePolicy
	PictureURL    sql.NullString `json:"picture_url,omitempty"`
	Amount        decimal.NullDecimal
	Type          db.NullProductType
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     sql.NullTime
	Prices        []Price
}
type Price struct {
	ID                     uuid.UUID           `json:"id,omitempty"`
	Name                   string              `json:"name,omitempty"`
	ProductID              uuid.UUID           `json:"product_id,omitempty"`
	CurrencyID             uuid.UUID           `json:"currency_id,omitempty"`
	Description            string              `json:"description,omitempty"`
	Amount                 decimal.NullDecimal `json:"amount,omitempty"`
	Expiration             time.Time           `json:"expiration,omitempty"`
	Frequency              db.Frequency        `json:"frequency,omitempty"`
	Status                 db.Status           `json:"status,omitempty"`
	Currency               db.Currency         `json:"currency,omitempty"`
	Product                db.Product          `json:"product,omitempty"`
	RecurringCycle         sql.NullInt64       `json:"recurring_cycle,omitempty"`
	FrequencyInterval      sql.NullInt64       `json:"frequency_interval,omitempty"`
	GracePeriod            sql.NullString      `json:"grace_period,omitempty"`
	ImmediateCancelRequire db.StatusBool       `json:"immediate_cancel_require,omitempty"`
	SurchargeMerchant      db.NullStatusBool   `json:"surcharge_merchant,omitempty"`
	ServiceID              sql.NullString      `json:"service_id,omitempty"`
	Extra                  pgtype.JSON         `json:"extra,omitempty"`
	CreatedAt              time.Time           `json:"created_at,omitempty"`
	UpdatedAt              time.Time           `json:"updated_at,omitempty"`
	DeletedAt              sql.NullTime        `json:"deleted_at,omitempty"`
}

func (q *PersistenceDB) GetAllProducts(ctx context.Context,
	param pagewave.FilterParams) ([]Product, *response.MetaData, error) {
	//filter := pagewave.GetFilterSQLWithCustomWhere(query, param)
		filterParam := pagewave.GetFilterSQLWithCustomWhere("p.deleted_at IS NULL", param)
	filterParam.GroupBy = `p.id,m.id,total_count`

	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		"p.id",
		"p.name",
		"p.status",
		"p.description",
		"p.branch_id",
		"p.merchant_id",
		"p.picture_url",
		"p.amount",
		"p.type",
		"p.upgrade_policy",
		"p.created_at",
		"p.updated_at",
		`json_build_object(
			'id', m.id, 
			'name', m.name, 
			'phone_number', m.phone_number, 
			'email', m.email, 
			'status', m.status, 
			'address', m.address, 
			'merchant_name', m.merchant_name, 
			'license_document', m.license_document, 
			'license_number', m.license_number, 
			'tin_number', m.tin_number, 
			'logo', m.logo, 
			'recurring', m.recurring, 
			'detail', m.detail, 
			'return_url', m.return_url, 
			'callback_url', m.callback_url, 
			'merchant_code', m.merchant_code, 
			'created_at',m.created_at,
			'updated_at',m.updated_at) AS merchant,
		json_agg(json_build_object(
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
					'grace_period',pr.grace_period::string,
					'immediate_cancel_require',pr.immediate_cancel_require,
					'surcharge_merchant',pr.surcharge_merchant,
					'service_id',pr.service_id,
					'extra',pr.extra,
					'created_at',pr.created_at,
					'updated_at',pr.updated_at,
					'currency',json_build_object(
						'id', cu.id, 
						'name', cu.name, 
						'code', cu.code, 
						'status', cu.status, 
						'created_at',cu.created_at,
						'updated_at',cu.updated_at)
					)) FILTER (WHERE pr.id IS NOT NULL) AS prices`,
	}, pagewave.Table{
		Name:  "products",
		Alias: "p",
	}, []pagewave.JOIN{
		{
			Table: pagewave.Table{
				Name:  "merchants",
				Alias: "m",
			},
			JoinType: "JOIN",
			On:       "m.id = p.merchant_id",
		},
		{
			Table: pagewave.Table{
				Name:  "prices",
				Alias: "pr",
			},
			JoinType: "LEFT JOIN",
			On:       "p.id = pr.product_id AND pr.deleted_at IS NULL",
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

	rows, err := q.Pool.Query(ctx, sql)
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
			&i.PictureURL,
			&i.Amount,
			&i.Type,
			&i.UpgradePolicy,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.Merchant,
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

type Productrow struct {
	ID            uuid.UUID
	Name          string
	BranchID      uuid.UUID
	MerchantID    uuid.UUID
	Description   string
	Status        constant.Status
	UpgradePolicy db.UpgradePolicy
	PictureURL    sql.NullString `json:"picture_url,omitempty"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     time.Time
}
type Prices struct {
	ID                     uuid.UUID
	Name                   string
	ProductID              uuid.UUID
	CurrencyID             uuid.UUID
	Description            sql.NullString
	Amount                 decimal.NullDecimal
	Expiration             sql.NullTime
	Frequency              constant.Frequency
	FrequencyInterval      sql.NullInt64
	Status                 constant.Status
	RecurringCycle         sql.NullInt64
	GracePeriod            string
	ImmediateCancelRequire constant.StatusBool
	SurchargeMerchant      constant.StatusBool
	ServiceID              sql.NullString
	// Additional extra information associated with the price.
	Extra     pgtype.JSON `json:"extra,omitempty"`
	CreatedAt time.Time
	UpdatedAt time.Time
	Product   Productrow
	Currency  db.Currency
}

func (q *PersistenceDB) GetAllProductPrices(ctx context.Context,
	param pagewave.FilterParams, productID uuid.UUID) ([]Prices, *response.MetaData, error) {
	filter := pagewave.GetFilterSQLWithCustomWhere(fmt.Sprintf(
		"p.deleted_at IS NULL and pr.deleted_at IS NULL and pr.product_id='%v'",
		productID), param)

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
		"pr.immediate_cancel_require",
		"pr.surcharge_merchant",
		"pr.service_id",
		"pr.extra",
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
						'picture_url', p.picture_url,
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

	rows, err := q.Pool.Query(ctx, sql)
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
			&i.ImmediateCancelRequire,
			&i.SurchargeMerchant,
			&i.ServiceID,
			&i.Extra,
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
