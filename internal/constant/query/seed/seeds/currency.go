package seeds

import (
	"context"

	"github.com/jackc/pgx/v4/pgxpool"
	"paymentgateway/internal/constant/model/dto"
)

func CreateCurrency(db *pgxpool.Pool, param *dto.Currency) error {
	_, err := db.Exec(context.Background(),
		`INSERT INTO currencies (
			id,
			name,
			code,
			status
			) VALUES ($1, $2, $3, $4)`,
		param.ID,
		param.Name,
		param.Code,
		param.Status,
	)

	return err
}
