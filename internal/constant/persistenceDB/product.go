package persistencedb

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
)

func (q *PersistenceDB) GetAllProducts(ctx context.Context,
	param pagewave.FilterParams) ([]dto.Product, *response.MetaData, error) {

	filterParam := pagewave.GetFilterSQLWithCustomWhere("deleted_at IS NULL", param)
	sql := pagewave.GetSelectColumnsQuery([]string{
		"id",
		"name",
		"status",
		"description",
		"branch_id",
		"merchant_id",
		"created_at",
		"updated_at",
	}, "products", filterParam)
	rows, err := q.pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	products := []dto.Product{}
	var count int

	for rows.Next() {
		var i dto.Product
		if err := rows.Scan(
			&i.ID,
			&i.Name,
			&i.Status,
			&i.Description,
			&i.BranchID,
			&i.MerchantID,
			&i.CreatedAt,
			&i.UpdatedAt,
			&count,
		); err != nil {
			return nil, nil, err
		}
		products = append(products, i)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return products, &response.MetaData{Total: count, FilterParams: param}, nil
}
