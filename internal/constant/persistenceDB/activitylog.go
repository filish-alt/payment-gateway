package persistencedb

import (
	"context"
	"database/sql"
	"paymentgateway/internal/constant/model/response"
	"time"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/jackc/pgtype"
)

type ActivityLogParams struct {
	ID             uuid.UUID      `json:"id"`
	UserID         sql.NullString `json:"user_id"`
	MerchantID     uuid.NullUUID  `json:"merchant_id"`
	Domain         sql.NullString `json:"domain"`
	Action         string         `json:"action"`
	RequestObject  pgtype.JSON    `json:"request_object"`
	ResponseObject pgtype.JSON    `json:"response_object"`
	URL            string         `json:"url"`
	IPAddress      string         `json:"ip_address"`
	UserAgent      sql.NullString `json:"user_agent"`
	DeviceType     sql.NullString `json:"device_type"`
	DeviceModel    sql.NullString `json:"device_model"`
	AppVersion     sql.NullString `json:"app_version"`
	Browser        sql.NullString `json:"browser"`
	OS             sql.NullString `json:"os"`
	OSVersion      sql.NullString `json:"os_version"`
	CreatedAt      time.Time      `json:"created_at"`
	UpdatedAt      time.Time      `json:"updated_at"`
	Status         string         `json:"status"`
	Error          sql.NullString `json:"error"`
}

func (q *PersistenceDB) GetActivityLogs(
	ctx context.Context,
	param pagewave.FilterParams, whereClause string) ([]ActivityLogParams, *response.MetaData, error) {
	_, filterParam := pagewave.GetFilterSQL(param)
	if whereClause != "" {
		filterParam = pagewave.GetFilterSQLWithCustomWhere(whereClause, param)
	}

	rows, err := q.Pool.Query(ctx, pagewave.GetSelectColumnsQueryWithJoins([]string{
		"act.id",
		"act.user_id",
		"act.merchant_id",
		"act.domain",
		"act.action",
		"act.request_object",
		"act.response_object",
		"act.url",
		"act.ip_address",
		"act.user_agent",
		"act.browser",
		"act.device_model",
		"act.device_type",
		"act.app_version",
		"act.os",
		"act.os_version",
		"act.created_at",
		"act.updated_at",
		"act.status",
		"act.error",
	}, pagewave.Table{
		Name:  "activity_logs",
		Alias: "act",
	}, nil, filterParam))
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var count int

	items := []ActivityLogParams{}

	for rows.Next() {
		var i ActivityLogParams
		if err := rows.Scan(
			&i.ID, &i.UserID, &i.MerchantID, &i.Domain, &i.Action, &i.RequestObject, &i.ResponseObject,
			&i.URL, &i.IPAddress, &i.UserAgent, &i.Browser, &i.DeviceModel,
			&i.DeviceType, &i.AppVersion, &i.OS, &i.OSVersion, &i.CreatedAt,
			&i.UpdatedAt, &i.Status, &i.Error, &count,
		); err != nil {
			return nil, nil, err
		}

		items = append(items, i)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return items, &response.MetaData{
		Total:        count,
		FilterParams: param,
	}, nil
}

// Wrapper functions for different log types
func (q *PersistenceDB) GetMerchantActivityLogs(ctx context.Context,
	param pagewave.FilterParams) ([]ActivityLogParams, *response.MetaData, error) {
	return q.GetActivityLogs(ctx, param, "")
}
