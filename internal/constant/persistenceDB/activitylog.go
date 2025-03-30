package persistencedb

import (
	"context"
	"database/sql"
	"fmt"
	"paymentgateway/internal/constant/model/response"
	"time"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"github.com/jackc/pgtype"
)

type ActivityLogParams struct {
	ID             uuid.UUID
	UserID         uuid.NullUUID
	Action         string
	RequestObject  pgtype.JSON
	ResponseObject pgtype.JSON
	URL            string
	IPAddress      string
	Method         sql.NullString
	StatusCode     sql.NullInt32
	Headers        pgtype.JSON
	QueryParams    pgtype.JSON
	DeviceType     sql.NullString
	Browser        sql.NullString
	OS             sql.NullString
	Location       sql.NullString
	CreatedAt      time.Time
	UserInfo
}

type UserInfo struct {
	FirstName      sql.NullString `json:"first_name"`
	MiddleName     sql.NullString `json:"middle_name"`
	LastName       sql.NullString `json:"last_name"`
	Phone          sql.NullString `json:"phone"`
	Email          sql.NullString `json:"email"`
	Gender         sql.NullString `json:"gender"`
	ProfilePicture sql.NullString `json:"profile_picture"`
}

func (q *PersistenceDB) GetActivityLogs(
	ctx context.Context,
	param pagewave.FilterParams, whereClause string) ([]ActivityLogParams, *response.MetaData, error) {
	filterParam := pagewave.GetFilterSQLWithCustomWhere(whereClause, param)
	rows, err := q.pool.Query(ctx, pagewave.GetSelectColumnsQueryWithJoins([]string{
		"act.id",
		"act.user_id",
		"act.action",
		"act.request_object",
		"act.response_object",
		"act.url",
		"act.ip_address",
		"act.method",
		"act.status_code",
		"act.headers",
		"act.query_params",
		"act.device_type",
		"act.browser",
		"act.os",
		"act.location",
		"act.created_at",
		"ssou.first_name as first_name",
		"ssou.middle_name as middle_name",
		"ssou.last_name as last_name",
		"ssou.phone as phone",
		"ssou.email as email",
		"ssou.gender as gender",
		"ssou.profile_picture as profile_picture",
	}, pagewave.Table{
		Name:  "activity_logs",
		Alias: "act",
	}, []pagewave.JOIN{
		{
			Table: pagewave.Table{
				Name:  fmt.Sprintf("%s.users", q.options.SSODB),
				Alias: "ssou",
			},
			JoinType: "LEFT JOIN",
			On:       "act.user_id = ssou.id",
		},
	}, filterParam))
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var count int
	var items []ActivityLogParams
	var i ActivityLogParams

	for rows.Next() {
		if err := rows.Scan(
			&i.ID, &i.UserID, &i.Action, &i.RequestObject, &i.ResponseObject,
			&i.URL, &i.IPAddress, &i.Method, &i.StatusCode, &i.Headers,
			&i.QueryParams, &i.DeviceType, &i.Browser, &i.OS, &i.Location,
			&i.CreatedAt, &i.FirstName, &i.MiddleName, &i.LastName,
			&i.Phone, &i.Email, &i.Gender, &i.ProfilePicture, &count,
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
func (q *PersistenceDB) GetPersonalActivityLogs(ctx context.Context, param pagewave.FilterParams,
	userID uuid.UUID) ([]ActivityLogParams, *response.MetaData, error) {
	return q.GetActivityLogs(ctx, param, fmt.Sprintf("user_id = '%s'", userID.String()))
}

func (q *PersistenceDB) GetUsersActivityLogs(ctx context.Context, param pagewave.FilterParams,
	userID uuid.UUID) ([]ActivityLogParams, *response.MetaData, error) {
	return q.GetActivityLogs(ctx, param, fmt.Sprintf("user_id = '%s'", userID.String()))
}
