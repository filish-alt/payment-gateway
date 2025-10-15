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
			'merchant_code', m.merchant_code, 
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

	rows, err := q.Pool.Query(ctx, sql)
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
	whereClauses = append(whereClauses, fmt.Sprintf("(pi.created_at BETWEEN $%d AND $%d)",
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
	WHERE
		c.deleted_at IS NULL
		AND c.status = 'ACTIVE'
		AND c.merchant_id = $1
),
payment_aggregates AS (
	SELECT
		pi.customer_id,
		SUM(pi.amount) AS total_spending,
		MAX(pi.created_at) AS last_purchase
	FROM payment_intents pi
	INNER JOIN filtered_customers fc
		ON pi.customer_id = fc.id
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
)
SELECT
	fc.id AS id,
	fc.full_name,
	fc.phone_number,
	fc.email,
	pa.total_spending,
	pa.last_purchase,
    COUNT(*) OVER() AS total_count
FROM payment_aggregates pa
JOIN filtered_customers fc ON pa.customer_id = fc.id
ORDER BY pa.total_spending DESC
LIMIT $%d
OFFSET $%d
`

	finalSQL := fmt.Sprintf(sql, paymentWhere, len(args)-1, len(args))

	rows, err := q.Pool.Query(ctx, finalSQL, args...)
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

func (q *PersistenceDB) GetCustomerTransactions(
	ctx context.Context,
	phone string,
	param pagewave.FilterParams,
) ([]dto.GetCustomerTransactionsRow, *response.MetaData, error) {
	baseWhere := "p.customer_id IN (SELECT id FROM customers WHERE phone = $1)"
	filterParam := pagewave.GetFilterSQLWithCustomWhere(baseWhere, param)

	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		`
		p.payment_type,
		p.status,
		p.amount,
		p.created_at,
		p.merchant_id,
		m.name AS merchant_name,
		m.logo AS merchant_logo
		`,
	}, pagewave.Table{
		Name:  "payment_intents",
		Alias: "p",
	}, []pagewave.JOIN{
		{
			Table:    pagewave.Table{Name: "merchants", Alias: "m"},
			JoinType: "JOIN",
			On:       "p.merchant_id = m.id",
		},
	}, filterParam)

	rows, err := q.Pool.Query(ctx, sql, phone)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var count int

	var result []dto.GetCustomerTransactionsRow

	for rows.Next() {
		var i dto.GetCustomerTransactionsRow
		if err := rows.Scan(
			&i.PaymentType,
			&i.Status,
			&i.Amount,
			&i.CreatedAt,
			&i.MerchantID,
			&i.MerchantName,
			&i.MerchantLogo,
			&count,
		); err != nil {
			return nil, nil, err
		}

		result = append(result, i)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return result, &response.MetaData{
		Total:        count,
		FilterParams: param,
	}, nil
}
