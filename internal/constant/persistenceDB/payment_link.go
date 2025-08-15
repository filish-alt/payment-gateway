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
	Amount            decimal.NullDecimal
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
}

// GetPaymentLinksByMerchant fetches payment links for a specific merchant with pagination and filtering
func (q *PersistenceDB) GetPaymentLinksByMerchant(ctx context.Context,
	merchantID uuid.UUID, param pagewave.FilterParams) ([]GetPaymentLinkListRow, *response.MetaData, error) {
	
	baseWhere := "pl.deleted_at IS NULL AND pl.merchant_id = '" + merchantID.String() + "'"
	
	filterParam := pagewave.GetFilterSQLWithCustomWhere(baseWhere, param)
	
	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		`
    pl.id,
    pl.merchant_id,
    pl.wallet_id,
    pl.title,
    pl.link_url,
    pl.status,
    pl.expires_at,
    pl.description,
    pl.amount,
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
        'updated_at', w.updated_at
    ) AS wallet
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
	}, filterParam)

	rows, err := q.pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}

	defer rows.Close()

	var count int
	var items []GetPaymentLinkListRow
fmt.Println("SQL ********************************",sql)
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
			&i.Amount,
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
