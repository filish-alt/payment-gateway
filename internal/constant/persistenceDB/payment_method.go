package persistencedb

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
)

func (q *PersistenceDB) GetAllPaymentMethods(ctx context.Context,
	param pagewave.FilterParams) ([]dto.PaymentMethod, *response.MetaData, error) {
	filterParam := pagewave.GetFilterSQLWithCustomWhere("deleted_at IS NULL", param)
	sql := pagewave.GetSelectColumnsQuery([]string{
		"id",
		"name",
		"label",
		"logo",
		"status",
		"web_support",
		"bill_support",
		"recurring_support",
		"payout_support",
		"require_account",
		"created_at",
		"updated_at",
	}, "payment_methods", filterParam)

	rows, err := q.Pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}

	defer rows.Close()

	methods := []dto.PaymentMethod{}

	var count int

	for rows.Next() {
		var i dto.PaymentMethod
		if err := rows.Scan(
			&i.ID,
			&i.Name,
			&i.Label,
			&i.Logo,
			&i.Status,
			&i.WebSupport,
			&i.BillSupport,
			&i.RecurringSupport,
			&i.PayoutSupport,
			&i.RequireAccount,
			&i.CreatedAt,
			&i.UpdatedAt,
			&count,
		); err != nil {
			return nil, nil, err
		}

		methods = append(methods, i)
	}

	if err := rows.Err(); err != nil {
		return nil, nil, err
	}

	return methods, &response.MetaData{Total: count, FilterParams: param}, nil
}
