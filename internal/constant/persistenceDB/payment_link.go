package persistencedb

import (
	"context"
	"database/sql"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/response"
	"time"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"github.com/shopspring/decimal"
)

// GetPaymentLinkListRow represents the response row for payment link queries
type GetPaymentLinkListRow struct {
	ID                uuid.UUID
	MerchantID        uuid.UUID
	WalletID          uuid.NullUUID
	Title             string
	LinkUrl           string
	Status            constant.Status
	ExpiresAt         sql.NullTime
	Description       sql.NullString
	CurrencyID        uuid.UUID
	CustomerPhone     sql.NullString
	CustomerName      sql.NullString
	CustomerEmail     sql.NullString
	PaymentMethodList []uuid.UUID
	IsProductBased    constant.StatusBool
	CreatedAt         sql.NullTime
	UpdatedAt         time.Time
	DeletedAt         sql.NullTime
	TotalAmount       decimal.NullDecimal
	MaxUsage          sql.NullInt64
	Code              string
	Merchant          pgtype.JSONB
	Currency          pgtype.JSONB
	Wallet            pgtype.JSONB
	Products          pgtype.JSONB
}

// GetPaymentLinksByMerchant fetches payment links for a specific merchant with pagination and filtering
func (q *PersistenceDB) GetPaymentLinksByMerchant(ctx context.Context,
	merchantID uuid.UUID, param pagewave.FilterParams) ([]GetPaymentLinkListRow, *response.MetaData, error) {
	baseWhere := "pl.deleted_at IS NULL AND pl.merchant_id = '" + merchantID.String() + "'"

	filterParam := pagewave.GetFilterSQLWithCustomWhere(baseWhere, param)

	filterParam.GroupBy = "pl.id, m.id, c.id, w.id,total_count"

	// First, create a CTE to pre-aggregate prices to avoid nested json_agg
	pricesCTE := `
WITH product_prices AS (
    SELECT 
        p.id as product_id,
        json_agg(
            json_build_object(
                'id', pr.id,
                'name', pr.name,
                'description', pr.description,
                'amount', pr.amount,
                'expiration', pr.expiration,
                'frequency', pr.frequency,
                'frequency_interval', pr.frequency_interval,
                'status', pr.status,
                'recurring_cycle', pr.recurring_cycle,
                'grace_period', pr.grace_period,
                'immediate_cancel_require', pr.immediate_cancel_require,
                'surcharge_merchant', pr.surcharge_merchant,
                'service_id', pr.service_id,
                'extra', pr.extra,
                'created_at', pr.created_at,
                'updated_at', pr.updated_at,
                'currency', json_build_object(
                    'id', prc.id,
                    'name', prc.name,
                    'code', prc.code,
                    'status', prc.status,
                    'created_at', prc.created_at,
                    'updated_at', prc.updated_at
                )
            )
        ) FILTER (WHERE pr.id IS NOT NULL) as prices
    FROM products p
    LEFT JOIN prices pr ON p.id = pr.product_id AND pr.deleted_at IS NULL
    LEFT JOIN currencies prc ON pr.currency_id = prc.id
    GROUP BY p.id
)
`

	sql := pricesCTE + pagewave.GetSelectColumnsQueryWithJoins([]string{
		`
    pl.id,
    pl.merchant_id,
    pl.wallet_id,
    pl.title,
    pl.link_url,
    pl.status,
    pl.expires_at,
    pl.description,
    pl.currency_id,
    pl.customer_phone,
    pl.customer_name,
    pl.customer_email,
    pl.payment_method_list,
    pl.is_product_based,
    pl.created_at,
    pl.updated_at,
    pl.deleted_at,
    pl.total_amount,
    pl.max_usage,
    pl.code,
    json_build_object(
        'id', m.id,
        'name', m.name,
        'email', m.email,
        'phone_number', m.phone_number,
        'merchant_name', m.merchant_name,
        'merchant_code', m.merchant_code,
        'callback_url', m.callback_url,
        'return_url', m.return_url,
        'status', m.status,
        'logo', m.logo,
        'created_at', m.created_at
    ) AS merchant,
    json_build_object(
        'id', c.id,
        'name', c.name,
        'code', c.code,
        'status', c.status,
        'created_at', c.created_at
    ) AS currency,
    json_build_object(
        'id', w.id,
        'merchant_id', w.merchant_id,
        'type', w.type,
        'wallet_id', w.wallet_id,
        'name', w.name,
        'description', w.description,
        'created_at', w.created_at,
        'updated_at', w.updated_at,
		'status', w.status
    ) AS wallet,
    COALESCE(
        json_agg(
            json_build_object(
                'product_id', p.id,
                'name', p.name,
                'description', p.description,
                'amount', p.amount,
                'picture_url', p.picture_url,
                'status', p.status,
                'type', p.type,
                'upgrade_policy', p.upgrade_policy,
                'branch_id', p.branch_id,
                'created_at', p.created_at,
                'updated_at', p.updated_at,
                'merchant_quantity', plp.merchant_quantity,
                'allow_customer_qty', plp.allow_customer_quantity,
                'min_quantity', plp.min_quantity,
                'max_quantity', plp.max_quantity,
                'prices', COALESCE(pp.prices, '[]')
            )
        ) FILTER (WHERE p.id IS NOT NULL), '[]'
    ) AS products
`,
	}, pagewave.Table{
		Name:  "payment_links",
		Alias: "pl",
	}, []pagewave.JOIN{
		{
			Table: pagewave.Table{
				Name:  "merchants",
				Alias: "m",
			},
			JoinType: "JOIN",
			On:       "pl.merchant_id=m.id",
		},
		{
			Table: pagewave.Table{
				Name:  "currencies",
				Alias: "c",
			},
			JoinType: "JOIN",
			On:       "pl.currency_id=c.id",
		},
		{
			Table: pagewave.Table{
				Name:  "wallets",
				Alias: "w",
			},
			JoinType: "LEFT JOIN",
			On:       "pl.wallet_id=w.id",
		},
		{
			Table: pagewave.Table{
				Name:  "payment_link_products",
				Alias: "plp",
			},
			JoinType: "LEFT JOIN",
			On:       "pl.id=plp.payment_link_id AND plp.deleted_at IS NULL",
		},
		{
			Table: pagewave.Table{
				Name:  "products",
				Alias: "p",
			},
			JoinType: "LEFT JOIN",
			On:       "plp.product_id=p.id AND p.deleted_at IS NULL",
		},
		{
			Table: pagewave.Table{
				Name:  "product_prices",
				Alias: "pp",
			},
			JoinType: "LEFT JOIN",
			On:       "p.id=pp.product_id",
		},
	}, filterParam)

	rows, err := q.Pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}

	defer rows.Close()

	var items []GetPaymentLinkListRow

	var count int

	for rows.Next() {
		var i GetPaymentLinkListRow
		if err := rows.Scan(
			&i.ID,
			&i.MerchantID,
			&i.WalletID,
			&i.Title,
			&i.LinkUrl,
			&i.Status,
			&i.ExpiresAt,
			&i.Description,
			&i.CurrencyID,
			&i.CustomerPhone,
			&i.CustomerName,
			&i.CustomerEmail,
			&i.PaymentMethodList,
			&i.IsProductBased,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.DeletedAt,
			&i.TotalAmount,
			&i.MaxUsage,
			&i.Code,
			&i.Merchant,
			&i.Currency,
			&i.Wallet,
			&i.Products,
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
