package persistencedb

import (
	"context"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/response"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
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
