package persistencedb

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/response"
	"time"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
)

type currencies struct {
	ID        uuid.UUID
	Name      string
	Code      string
	Status    constant.Status
	CreatedAt time.Time
	UpdatedAt time.Time
}

func (q *PersistenceDB) GetAllCurrencies(ctx context.Context,
	param pagewave.FilterParams) ([]currencies, *response.MetaData, error) {
	filter := pagewave.GetFilterSQLWithCustomWhere("deleted_at IS NULL", param)
	q.log.Info(ctx, fmt.Sprintf("filter query:%v", filter))
	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		"id",
		"name",
		"code",
		"status",
		"created_at",
		"updated_at",
	}, pagewave.Table{
		Name:  "currencies",
		Alias: "cr",
	}, nil, filter)
	rows, err := q.pool.Query(ctx, sql)
	fmt.Println(sql)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var items []currencies
	var count int
	for rows.Next() {
		var i currencies
		if err := rows.Scan(
			&i.ID,
			&i.Name,
			&i.Code,
			&i.Status,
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
