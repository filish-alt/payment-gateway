package persistencedb

import (
	"context"
	"database/sql"
	"fmt"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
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
	ThirdPartyID        string
	ReturnURL           sql.NullString
	CallBackURL         sql.NullString
	CancelAtPeriodEnd   db.NullStatusBool
	Uspm                pgtype.JSON
	CreatedAt           time.Time
	UpdatedAt           time.Time
	DeletedAt           sql.NullTime
	CancellationDetail  pgtype.JSON
}

func (q *PersistenceDB) GetAllUserSubscriptions(ctx context.Context,
	param pagewave.FilterParams, merchantID uuid.UUID) ([]UserSubscription, *response.MetaData, error) {

	query := "us.deleted_at IS NULL"
	if merchantID != uuid.Nil {
		query = fmt.Sprintf("%s AND m.id='%v'", query, merchantID)
	}

	filterParam := pagewave.GetFilterSQLWithCustomWhere(query, param)

	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		"us.id",
		"us.status",
		"us.last_paid",
		"us.next_payment_expected",
		"us.total_cycles_paid",
		"us.cancelled_at",
		"us.remark",
		"us.processor_initiated",
		"us.current_period_start",
		"us.current_period_end",
		"us.third_party_id",
		"us.return_url",
		"us.call_back_url",
		"us.cancel_at_period_end",
		"us.cancellation_detail",
		"us.created_at",
		"us.updated_at",
		`(
			SELECT JSON_AGG(
				json_build_object(
				  'id',  uspm.id,
				  'user_subscription_id',  uspm.user_subscription_id,
				  'payment_method_id',  uspm.payment_method_id,
				  'total_cycles_paid', uspm.total_cycles_paid,
				  'status',  uspm.status,
				  'created_at',  uspm.created_at,
				  'updated_at',  uspm.updated_at
				)
			)
			FROM user_subscription_payment_methods uspm
			WHERE us.ID = uspm.user_subscription_id
		) AS uspm`,
		`json_build_object(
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
					'grace_period',pr.grace_period,
					'created_at',pr.created_at,
					'updated_at',pr.updated_at,
					'surcharge_merchant',pr.surcharge_merchant) AS price,
		json_build_object(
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
						'updated_at',p.updated_at) AS product,
		json_build_object(
						'id', pm.id, 
						'name', pm.name, 
						'logo', pm.logo, 
						'status', pm.status, 
						'web_support', pm.web_support, 
						'bill_support', pm.bill_support, 
						'recurring_support', pm.recurring_support, 
						'payout_support', pm.payout_support, 
						'require_payment_initiation', pm.require_payment_initiation, 
						'created_at',pm.created_at,
						'updated_at',pm.updated_at) AS paymentMethods,
		json_build_object(
							'id', c.id, 
							'full_name', c.full_name, 
							'phone_number', c.phone_number, 
							'email', c.email, 
							'status', c.status, 
							'created_at',c.created_at,
							'updated_at',c.updated_at) AS customer,
		json_build_object(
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
		Name:  "user_subscriptions",
		Alias: "us",
	}, []pagewave.JOIN{
		{
			Table: pagewave.Table{
				Name:  "prices",
				Alias: "pr",
			},
			JoinType: "JOIN",
			On:       "pr.id = us.price_id",
		},
		{
			Table: pagewave.Table{
				Name:  "products",
				Alias: "p",
			},
			JoinType: "JOIN",
			On:       "p.id = pr.product_id",
		},
		{
			Table: pagewave.Table{
				Name:  "currencies",
				Alias: "cu",
			},
			JoinType: "JOIN",
			On:       "cu.id = pr.currency_id",
		},
		{
			Table: pagewave.Table{
				Name:  "customers",
				Alias: "c",
			},
			JoinType: "JOIN",
			On:       "c.id = us.customer_id",
		},
		{
			Table: pagewave.Table{
				Name:  "merchants",
				Alias: "m",
			},
			JoinType: "JOIN",
			On:       "m.id = c.merchant_id",
		},
		{
			Table: pagewave.Table{
				Name:  "user_subscription_payment_methods",
				Alias: "uspm",
			},
			JoinType: "JOIN",
			On:       "uspm.user_subscription_id = us.id",
		},
		{
			Table: pagewave.Table{
				Name:  "payment_methods",
				Alias: "pm",
			},
			JoinType: "JOIN",
			On:       "pm.id = uspm.payment_method_id",
		},
	}, filterParam)
	rows, err := q.pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	result := []UserSubscription{}
	var count int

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
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.Uspm,
			&i.Price,
			&i.Currency,
			&i.Product,
			&i.PaymentMethod,
			&i.Customer,
			&i.Merchant,
			&count,
		); err != nil {
			return nil, nil, err
		}

		result = append(result, i)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return result, &response.MetaData{Total: count, FilterParams: param}, nil
}

const expireSubscriptions = `-- name: CleanUpExpireSubscriptions :exec
UPDATE user_subscriptions
SET status = 'EXPIRED'
WHERE status IN ('PROCESSING', 'PENDING')
 and updated_at between now()- $1::INTERVAL and now()- $2::INTERVAL
`

func (q *PersistenceDB) CleanUpExpireSubscriptions(ctx context.Context, upperLimit, lowerLimit time.Duration) error {
	_, err := q.pool.Exec(ctx, expireSubscriptions, upperLimit, lowerLimit)
	return err
}
