package persistencedb

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"paymentgateway/internal/constant/model/response"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"github.com/shopspring/decimal"
)

// UserPaymentRequestRow represents a payment request with user information
type UserPaymentRequestRow struct {
	ID            uuid.UUID
	RequesterID   sql.NullString
	PayerID       sql.NullString
	Amount        decimal.Decimal
	CurrencyID    uuid.UUID
	Note          string
	Status        sql.NullString
	DeclineReason sql.NullString
	CancelReason  sql.NullString
	ExpiresAt     sql.NullTime
	CreatedAt     time.Time
	UpdatedAt     time.Time
	RequesterUser pgtype.JSONB
	PayerUser     pgtype.JSONB
	Currency      pgtype.JSONB
}

func (q *PersistenceDB) ListUserPaymentRequestsWithFilter(
	ctx context.Context,
	userID string,
	param pagewave.FilterParams,
) ([]UserPaymentRequestRow, *response.MetaData, error) {
	filterParam := pagewave.GetFilterSQLWithCustomWhere(
		fmt.Sprintf(
			"(pr.requester_id = '%s' OR pr.payer_id = '%s') AND pr.deleted_at IS NULL",
			userID, userID),
		param)

	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		`pr.id,
		pr.requester_id,
		pr.payer_id,
		pr.amount,
		pr.currency_id,
		pr.note,
		pr.status,
		pr.decline_reason,
		pr.cancel_reason,
		pr.expires_at,
		pr.created_at,
		pr.updated_at,
		jsonb_build_object(
			'id', requester_u.id,
			'first_name', requester_u.first_name,
			'last_name', requester_u.last_name,
			'middle_name', requester_u.middle_name,
			'phone', requester_u.phone,
			'email', requester_u.email,
			'profile_picture', requester_u.profile_picture
		) AS requester_user,
		jsonb_build_object(
			'id', payer_u.id,
			'first_name', payer_u.first_name,
			'last_name', payer_u.last_name,
			'middle_name', payer_u.middle_name,
			'phone', payer_u.phone,
			'email', payer_u.email,
			'profile_picture', payer_u.profile_picture
		) AS payer_user,
		jsonb_build_object(
			'id', c.id, 
			'name', c.name, 
			'code', c.code, 
			'status', c.status, 
			'created_at',c.created_at,
			'updated_at',c.updated_at
		) AS currency`,
	}, pagewave.Table{
		Name:  "payment_requests",
		Alias: "pr",
	}, []pagewave.JOIN{
		{
			Table: pagewave.Table{
				Name:  fmt.Sprintf("%s.users", q.options.SSODB),
				Alias: "requester_u",
			},
			JoinType: "JOIN",
			On:       "pr.requester_id = requester_u.id::text",
		},
		{
			Table: pagewave.Table{
				Name:  fmt.Sprintf("%s.users", q.options.SSODB),
				Alias: "payer_u",
			},
			JoinType: "JOIN",
			On:       "pr.payer_id = payer_u.id::text",
		},
		{
			Table: pagewave.Table{
				Name:  "currencies",
				Alias: "c",
			},
			JoinType: "JOIN",
			On:       "pr.currency_id = c.id",
		},
	}, filterParam)

	rows, err := q.Pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var (
		items []UserPaymentRequestRow
		count int
	)

	for rows.Next() {
		var i UserPaymentRequestRow
		if err := rows.Scan(
			&i.ID,
			&i.RequesterID,
			&i.PayerID,
			&i.Amount,
			&i.CurrencyID,
			&i.Note,
			&i.Status,
			&i.DeclineReason,
			&i.CancelReason,
			&i.ExpiresAt,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.RequesterUser,
			&i.PayerUser,
			&i.Currency,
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
