package persistencedb

import (
	"context"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/response"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
)

func (q *PersistenceDB) GetListOfMerchants(ctx context.Context,
	param pagewave.FilterParams) ([]db.Merchant, *response.MetaData, error) {

	filterParam := pagewave.GetFilterSQLWithCustomWhere("deleted_at IS NULL", param)
	sql := pagewave.GetSelectColumnsQuery([]string{
		"id",
		"name",
		"email",
		"phone_number",
		"address",
		"merchant_name",
		"license_document",
		"license_number",
		"tin_number",
		"secret",
		"logo",
		"recurring",
		"detail",
		"return_url",
		"callback_url",
		"status",
		"wallet_id",
		"created_at",
		"updated_at",
		"payment_method_list",
	}, "merchants", filterParam)
	rows, err := q.pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	merchants := []db.Merchant{}
	var count int

	for rows.Next() {
		var i db.Merchant
		if err := rows.Scan(
			&i.ID,
			&i.Name,
			&i.Email,
			&i.PhoneNumber,
			&i.Address,
			&i.MerchantName,
			&i.LicenseDocument,
			&i.LicenseNumber,
			&i.TinNumber,
			&i.Secret,
			&i.Logo,
			&i.Recurring,
			&i.Detail,
			&i.Recurring,
			&i.CallbackUrl,
			&i.Status,
			&i.WalletID,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.PaymentMethodList,
			&count,
		); err != nil {
			return nil, nil, err
		}
		merchants = append(merchants, i)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return merchants, &response.MetaData{Total: count, FilterParams: param}, nil
}
