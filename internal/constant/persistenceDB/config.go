package persistencedb

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
)

func (q *PersistenceDB) GetConfigs(ctx context.Context,
	param pagewave.FilterParams) ([]dto.Config, *response.MetaData, error) {
	filterParam := pagewave.GetFilterSQLWithCustomWhere("deleted_at IS NULL",
		param)

	sql := pagewave.GetSelectColumnsQuery([]string{
		"id",
		"max_payout",
		"min_payout",
		"tax",
		"vat",
		"service_fee",
		"custom_service_fee",
		"version",
		"status",
		"created_at",
	}, "configs", filterParam)

	rows, err := q.Pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	configs := []dto.Config{}

	var count int

	for rows.Next() {
		var i dto.Config
		if err := rows.Scan(
			&i.ID,
			&i.MaxPayout,
			&i.MinPayout,
			&i.Tax,
			&i.Vat,
			&i.ServiceFee,
			&i.CustomServiceFee,
			&i.Version,
			&i.Status,
			&i.CreatedAt,
			&count,
		); err != nil {
			return nil, nil, err
		}

		configs = append(configs, i)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return configs, &response.MetaData{Total: count, FilterParams: param}, nil
}
