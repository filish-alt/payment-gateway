package persistencedb

import (
	"context"
	"database/sql"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"time"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
)

type Customer struct {
	ID          uuid.UUID
	Merchant    dto.Merchant
	FullName    sql.NullString
	PhoneNumber string
	Email       sql.NullString
	Status      db.Status
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (q *PersistenceDB) GetAllCustomers(ctx context.Context,
	param pagewave.FilterParams) ([]Customer, *response.MetaData, error) {

	filterParam := pagewave.GetFilterSQLWithCustomWhere("c.deleted_at IS NULL",
		param)
	filterParam.GroupBy = `c.id,m.id,total_count`

	sql := pagewave.GetSelectColumnsQueryWithJoins([]string{
		"c.id",
		"c.full_name",
		"c.email",
		"c.phone_number",
		"c.status",
		"c.created_at",
		"c.updated_at",
		`json_build_object(
			'id', m.id, 
			'name', m.name, 
			'phone_number', m.phone_number, 
			'email', m.email, 
			'status', m.status, 
			'address', m.address, 
			'merchant_name', m.merchant_name, 
			'license_document', m.license_document, 
			'license_number', m.license_number, 
			'tin_number', m.tin_number, 
			'secret', m.secret, 
			'logo', m.logo, 
			'recurring', m.recurring, 
			'detail', m.detail, 
			'return_url', m.return_url, 
			'callback_url', m.callback_url, 
			'created_at',m.created_at,
			'updated_at',m.updated_at) AS merchant`,
	}, pagewave.Table{
		Name:  "customers",
		Alias: "c",
	}, []pagewave.JOIN{

		{
			Table: pagewave.Table{
				Name:  "merchants",
				Alias: "m",
			},
			JoinType: "JOIN",
			On:       "m.id = c.merchant_id",
		},
	}, filterParam)
	rows, err := q.pool.Query(ctx, sql)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	customers := []Customer{}
	var count int

	for rows.Next() {
		var i Customer
		if err := rows.Scan(
			&i.ID,
			&i.FullName,
			&i.Email,
			&i.PhoneNumber,
			&i.Status,
			&i.CreatedAt,
			&i.UpdatedAt,
			&i.Merchant,
			&count,
		); err != nil {
			return nil, nil, err
		}

		customers = append(customers, i)
	}
	if err := rows.Err(); err != nil {
		return nil, nil, err
	}
	return customers, &response.MetaData{Total: count, FilterParams: param}, nil
}
