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
	"github.com/jackc/pgtype"
)

type UserSubscription struct {
	ID                  uuid.UUID
	Customer            dto.Customer
	PaymentMethod       dto.PaymentMethod
	Merchant            dto.Merchant
	Price               dto.Price
	Product             dto.Product
	Currency            dto.Currency
	Status              db.SubscriptionStatus
	LastPaid            sql.NullTime
	NextPaymentExpected sql.NullTime
	TotalCyclesPaid     sql.NullInt64
	Remark              sql.NullString
	ProcessorInitiated  db.NullStatusBool
	TrialStart          sql.NullTime
	TrialEnd            sql.NullTime
	CurrentPeriodStart  sql.NullTime
	CurrentPeriodEnd    sql.NullTime
	CancelledAt         sql.NullTime
	ThirdPartyID        sql.NullString
	ReturnURL           sql.NullString
	CallBackURL         sql.NullString
	CancelAtPeriodEnd   db.NullStatusBool
	CreatedAt           time.Time
	UpdatedAt           time.Time
	DeletedAt           sql.NullTime
	CancellationDetail  pgtype.JSON
	PaymentMethodList   []uuid.UUID
}

func (q *PersistenceDB) GetAllUserSubscriptions(ctx context.Context,
	param pagewave.FilterParams) ([]UserSubscription, *response.MetaData, error) {
	// Get filter SQL from pagewave to maintain filtering capability
	_, filterSQL := pagewave.GetFilterSQL(param)

	// Base filter for final status subscriptions
	baseFilter := "us.deleted_at IS NULL"

	// Helper function to convert table aliases to CTE field names
	convertToCTEContext := func(sql string) string {
		// Map of table aliases to their corresponding field names in the CTE
		aliasMap := map[string]string{
			"us.":   "",                 // user_subscriptions fields are direct in CTE
			"pr.":   "price->",          // prices fields are in price JSON object
			"cu.":   "currency->",       // currencies fields are in currency JSON object
			"p.":    "product->",        // products fields are in product JSON object
			"pm.":   "payment_method->", // payment_methods fields are in payment_method JSON object
			"c.":    "customer->",       // customers fields are in customer JSON object
			"m.":    "merchant->",       // merchants fields are in merchant JSON object
			"uspm.": "uspm->",           // user_subscription_payment_methods fields are in uspm JSON array
		}

		result := sql
		for alias, replacement := range aliasMap {
			result = strings.ReplaceAll(result, alias, replacement)
		}

		return result
	}

	// Build additional filters - apply them to the CTE where table aliases exist
	where := ""
	if len(filterSQL.Where) > 0 {
		where = fmt.Sprintf("AND (%s)", filterSQL.Where)
	}

	if len(filterSQL.Search) > 0 {
		if where != "" {
			where += fmt.Sprintf(" AND (%s)", filterSQL.Search)
		} else {
			where = fmt.Sprintf("AND (%s)", filterSQL.Search)
		}
	}

	// Build order by clause
	orderBy := "ORDER BY created_at DESC"

	if len(filterSQL.Sort) > 0 {
		convertedSort := convertToCTEContext(filterSQL.Sort)
		orderBy = fmt.Sprintf("ORDER BY %s", convertedSort)
	}

	// Build limit and offset
	limitOffset := ""
	if filterSQL.Limit > 0 {
		limitOffset = fmt.Sprintf("LIMIT %d OFFSET %d", filterSQL.Limit, filterSQL.Offset)
	}

	// Optimized query with window function for count and better structure
	sql := fmt.Sprintf(`
		WITH subscription_data AS (
			SELECT 
				us.id,
				us.status,
				us.last_paid,
				us.next_payment_expected,
				us.total_cycles_paid,
				us.cancelled_at,
				us.remark,
				us.processor_initiated,
				us.current_period_start,
				us.current_period_end,
				us.third_party_id,
				us.return_url,
				us.call_back_url,
				us.cancel_at_period_end,
				us.cancellation_detail,
				us.payment_method_list,
				us.created_at,
				us.updated_at,
				-- Use window function for count instead of CROSS JOIN
				COUNT(*) OVER() as total_count,
				-- Optimize JSON building with row_to_json
				row_to_json(pr.*) as price,
				row_to_json(cu.*) as currency,
				row_to_json(p.*) as product,
				row_to_json(pm.*) as payment_method,
				row_to_json(c.*) as customer,
				row_to_json(m.*) as merchant
			FROM user_subscriptions us
			JOIN prices pr ON pr.id = us.price_id
			JOIN products p ON p.id = pr.product_id
			JOIN currencies cu ON cu.id = pr.currency_id
			JOIN customers c ON c.id = us.customer_id
			JOIN merchants m ON m.id = c.merchant_id
			LEFT JOIN user_subscription_payment_methods uspm ON uspm.user_subscription_id = us.id
			LEFT JOIN payment_methods pm ON pm.id = uspm.payment_method_id
			WHERE %s %s
		)
		SELECT 
			id, status, last_paid, next_payment_expected, total_cycles_paid,
			cancelled_at, remark, processor_initiated, current_period_start,
			current_period_end, third_party_id, return_url, call_back_url,
			cancel_at_period_end, cancellation_detail, payment_method_list,
			created_at, updated_at, price, currency, product, 
			payment_method, customer, merchant, total_count
		FROM subscription_data
		%s %s`, baseFilter, where, orderBy, limitOffset)

	rows, err := q.Pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}

	defer rows.Close()

	result := []UserSubscription{}

	var totalCount int

	for rows.Next() {
		var i UserSubscription
		if err := rows.Scan(
			&i.ID,
			&i.Status,
			&i.LastPaid,
			&i.NextPaymentExpected,
			&i.TotalCyclesPaid,
			&i.CancelledAt,
			&i.Remark,
			&i.ProcessorInitiated,
			&i.CurrentPeriodStart,
			&i.CurrentPeriodEnd,
			&i.ThirdPartyID,
			&i.ReturnURL,
			&i.CallBackURL,
			&i.CancelAtPeriodEnd,
			&i.CancellationDetail,
			&i.PaymentMethodList,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.Price,
			&i.Currency,
			&i.Product,
			&i.PaymentMethod,
			&i.Customer,
			&i.Merchant,
			&totalCount,
		); err != nil {
			return nil, nil, err
		}

		result = append(result, i)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return result, &response.MetaData{Total: totalCount, FilterParams: param}, nil
}

const expireSubscriptions = `-- name: CleanUpExpireSubscriptions :exec
UPDATE user_subscriptions
SET status = 'EXPIRED'
WHERE status IN ('PROCESSING', 'PENDING')
 and updated_at between now()- $1::INTERVAL and now()- $2::INTERVAL
`

func (q *PersistenceDB) CleanUpExpireSubscriptions(ctx context.Context, upperLimit, lowerLimit time.Duration) error {
	_, err := q.Pool.Exec(ctx, expireSubscriptions, upperLimit, lowerLimit)
	return err
}
