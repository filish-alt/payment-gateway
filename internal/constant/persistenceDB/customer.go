package persistencedb

import (
	"context"
	"database/sql"
	"fmt"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"strings"
	"time"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Customer struct {
	ID          uuid.UUID
	Merchant    dto.Merchant
	FullName    sql.NullString
	PhoneNumber string
	Email       sql.NullString
	Status      db.Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// GetTopSpendingCustomersRow represents a customer's spending summary for reporting
type GetTopSpendingCustomersRow struct {
	Customer
	// Sum of all successful payments in ETB
	TotalSpending decimal.Decimal `json:"total_spending"`
	// UTC timestamp of most recent successful payment
	LastPurchase time.Time `json:"last_purchase"`
}

func (q *PersistenceDB) GetAllCustomers(ctx context.Context,
	param pagewave.FilterParams) ([]Customer, *response.MetaData, error) {
	filterParam := pagewave.GetFilterSQLWithCustomWhere("c.deleted_at IS NULL",
		param)

	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		"c.id",
		"c.full_name",
		"c.email",
		"c.phone_number",
		"c.status",
		"c.created_at",
		"c.updated_at",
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
			'secret', m.secret, 
			'logo', m.logo, 
			'recurring', m.recurring, 
			'detail', m.detail, 
			'return_url', m.return_url, 
			'callback_url', m.callback_url, 
			'created_at',m.created_at,
			'updated_at',m.updated_at) AS merchant`,
	}, pagewave.Table{
		Name:  "customers",
		Alias: "c",
	}, []pagewave.JOIN{

		{
			Table: pagewave.Table{
				Name:  "merchants",
				Alias: "m",
			},
			JoinType: "JOIN",
			On:       "m.id = c.merchant_id",
		},
	}, filterParam)

	rows, err := q.pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}

	defer rows.Close()

	customers := []Customer{}

	var count int

	for rows.Next() {
		var i Customer
		if err := rows.Scan(
			&i.ID,
			&i.FullName,
			&i.Email,
			&i.PhoneNumber,
			&i.Status,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.Merchant,
			&count,
		); err != nil {
			return nil, nil, err
		}

		customers = append(customers, i)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return customers, &response.MetaData{Total: count, FilterParams: param}, nil
}

func (q *PersistenceDB) GetTopSpendingCustomers(
	ctx context.Context,
	merchantID uuid.UUID,
	param dto.TopSpendingCustomersQueryParams,
) ([]GetTopSpendingCustomersRow, *response.MetaData, error) {
	whereClauses := []string{}
	args := []any{merchantID} // $1

	// Time window
	whereClauses = append(whereClauses, fmt.Sprintf("(pi.created_at >= $%d AND pi.created_at < $%d)",
		len(args)+1, len(args)+2))

	args = append(args, param.StartTime, param.EndTime) // $2, $3

	// Payment type filter if provided
	if param.PaymentType != "" {
		whereClauses = append(whereClauses, fmt.Sprintf("pi.payment_type = $%d", len(args)+1))
		args = append(args, param.PaymentType) // next param
	}

	// Final WHERE clause for payment_aggregates
	paymentWhere := ""
	if len(whereClauses) > 0 {
		paymentWhere = "AND " + strings.Join(whereClauses, " AND ")
	}

	// Calculate offset
	offset := param.Page * param.PerPage
	args = append(args, param.PerPage, offset) // last args

	sql := `
WITH filtered_customers AS (
	SELECT
		c.id,
		c.full_name,
		c.phone_number,
		c.email,
		c.merchant_id
	FROM customers c
	INNER JOIN merchants m
		ON c.merchant_id = m.id
		AND m.id = $1
		AND m.deleted_at IS NULL
		AND m.status = 'ACTIVE'
	WHERE
		c.deleted_at IS NULL
		AND c.status = 'ACTIVE'
),
payment_aggregates AS (
	SELECT
		pi.customer_id,
		SUM(pi.amount) AS total_spending,
		MAX(pi.created_at) AS last_purchase
	FROM payment_intents pi
	INNER JOIN filtered_customers fc
		ON pi.customer_id = fc.id
		AND pi.merchant_id = fc.merchant_id
	INNER JOIN currencies cu
		ON pi.currency_id = cu.id
		AND cu.code ILIKE 'ETB'  -- Case-insensitive match
		AND cu.deleted_at IS NULL
		AND cu.status = 'ACTIVE'
	WHERE
		pi.deleted_at IS NULL
		AND pi.status = 'SUCCEEDED'
		%s
	GROUP BY pi.customer_id
),
total_count AS (
	SELECT COUNT(*) AS total_count
	FROM payment_aggregates
)
SELECT
	fc.id AS id,
	fc.full_name,
	fc.phone_number,
	fc.email,
	pa.total_spending,
	pa.last_purchase,
	tc.total_count
FROM payment_aggregates pa
JOIN filtered_customers fc ON pa.customer_id = fc.id
CROSS JOIN total_count tc
ORDER BY pa.total_spending DESC
LIMIT $%d
OFFSET $%d
`

	finalSQL := fmt.Sprintf(sql, paymentWhere, len(args)-1, len(args))

	rows, err := q.pool.Query(ctx, finalSQL, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var items []GetTopSpendingCustomersRow

	var count int

	for rows.Next() {
		var i GetTopSpendingCustomersRow
		if err := rows.Scan(
			&i.ID,
			&i.FullName,
			&i.PhoneNumber,
			&i.Email,
			&i.TotalSpending,
			&i.LastPurchase,
			&count,
		); err != nil {
			return nil, nil, err
		}

		items = append(items, i)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return items, &response.MetaData{
		FilterParams: pagewave.FilterParams{
			Page:    param.Page,
			PerPage: param.PerPage,
		},
		Total: count,
		Extra: param,
	}, nil
}
