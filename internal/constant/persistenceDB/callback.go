package persistencedb

import (
	"context"
	"database/sql"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/response"
	"time"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/jackc/pgtype"
)

func (q *PersistenceDB) GetCallbackList(ctx context.Context,
	param pagewave.FilterParams) ([]db.GetCallBackByIDRow, *response.MetaData, error) {
	filterParam := pagewave.GetFilterSQLWithCustomWhere("deleted_at IS NULL", param)

	sql := pagewave.GetSelectColumnsQuery([]string{`
    id,
	merchant_id,
    transaction_id,
    payment_type,
    payment_provider,
    trials,
    status,
    url,
    method,
    call_back_action,
	source,
    payment_intent_id,
    user_subscription_id,
    reason_failed,
    last_response_code,
	locked,
	next_retry_at,
	trigger_count,
	created_at,
	updated_at
`,
	}, "call_backs", filterParam)

	rows, err := q.pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}

	defer rows.Close()

	var count int

	var items []db.GetCallBackByIDRow

	for rows.Next() {
		var i db.GetCallBackByIDRow
		if err := rows.Scan(
			&i.ID,
			&i.MerchantID,
			&i.TransactionID,
			&i.PaymentType,
			&i.PaymentProvider,
			&i.Trials,
			&i.Status,
			&i.Url,
			&i.Method,
			&i.CallBackAction,
			&i.Source,
			&i.PaymentIntentID,
			&i.UserSubscriptionID,
			&i.ReasonFailed,
			&i.LastResponseCode,
			&i.Locked,
			&i.NextRetryAt,
			&i.TriggerCount,
			&i.CreatedAt,
			&i.UpdatedAt,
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

func (q *PersistenceDB) GetCallbackHistoryList(ctx context.Context,
	param pagewave.FilterParams) ([]GetCallbackHistoryRow, *response.MetaData, error) {
	filterParam := pagewave.GetFilterSQLWithCustomWhere("ch.deleted_at IS NULL", param)

	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{`
    ch.id,
	ch.callback_id,
    ch.status,
    ch.response_code,
    ch.reason_failed,
    ch.retry_count,
    ch.next_retry_at,
	ch.created_at,
	ch.updated_at,
	json_build_object(
	   'id',cb.id,
	   'merchant_id',cb.merchant_id,
	   'transaction_id',cb.transaction_id,
	   'payment_type',cb.payment_type,
	   'payment_provider',cb.payment_provider,
	   'trials',cb.trials,
	   'status',cb.status,
	   'url',cb.url,
	   'method',cb.method,
	   'call_back_action',cb.call_back_action,
	   'source',cb.source,
	   'payment_intent_id',cb.payment_intent_id,
	   'user_subscription_id',cb.user_subscription_id,
	   'reason_failed',cb.reason_failed,
	   'last_response_code',cb.last_response_code,
	   'locked',cb.locked,
	   'next_retry_at',cb.next_retry_at,
	   'trigger_count',cb.trigger_count,
	   'created_at',cb.created_at,
	   'updated_at',cb.updated_at
	) AS callback
`,
	}, pagewave.Table{
		Name:  "callback_history",
		Alias: "ch",
	}, []pagewave.JOIN{
		{
			Table: pagewave.Table{
				Name:  "call_backs",
				Alias: "cb",
			},
			JoinType: "JOIN",
			On:       "ch.callback_id=cb.id",
		},
	}, filterParam)

	rows, err := q.pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}

	defer rows.Close()

	var count int

	var items []GetCallbackHistoryRow

	for rows.Next() {
		var i GetCallbackHistoryRow
		if err := rows.Scan(
			&i.ID,
			&i.CallbackID,
			&i.Status,
			&i.ResponseCode,
			&i.ReasonFailed,
			&i.RetryCount,
			&i.NextRetryAt,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.Callback,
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

type GetCallbackHistoryRow struct {
	ID           uuid.UUID
	CallbackID   uuid.UUID
	Callback     pgtype.JSON
	Status       db.CallBackStatuses
	ResponseCode int64
	ReasonFailed sql.NullString
	RetryCount   int64
	NextRetryAt  sql.NullTime
	CreatedAt    time.Time
	UpdatedAt    time.Time
}
