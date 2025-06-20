package seeds

import (
	"context"

	"github.com/jackc/pgx/v4/pgxpool"
	"paymentgateway/internal/constant/model/dto"
)

func CreateCustomer(db *pgxpool.Pool, param *dto.Customer) error {
	_, err := db.Exec(context.Background(),
		`INSERT INTO customers (
			merchant_id,
			full_name,
			phone_number,
			email,
			status
			) VALUES ($1, $2, $3, $4,$5)`,
		param.MerchantID,
		param.FullName,
		param.PhoneNumber,
		param.Email,
		param.Status,
	)

	return err
}
