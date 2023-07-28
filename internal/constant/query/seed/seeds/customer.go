package seeds

import (
	"context"
	"paymentgateway/internal/constant/model/dto"

	"github.com/jackc/pgx/v4/pgxpool"
)

func CreateCustomer(db *pgxpool.Pool, param *dto.Customer) error {
	_, err := db.Exec(context.Background(),
		`INSERT INTO customers (
			business_id,
			full_name,
			phone_number,
			email,
			status
			) VALUES ($1, $2, $3, $4,$5)`,
		param.BusinessID,
		param.FullName,
		param.PhoneNumber,
		param.Email,
		param.Status,
	)
	return err
}
