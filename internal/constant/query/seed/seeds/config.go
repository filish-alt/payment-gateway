package seeds

import (
	"context"
	"paymentgateway/internal/constant/model/dto"

	"github.com/jackc/pgx/v4/pgxpool"
)

func AddConfig(db *pgxpool.Pool, param *dto.CreateConfig) error {
	_, err := db.Exec(context.Background(),
		`INSERT INTO configs (
			max_payout,
			min_payout,
			tax,
			vat,
			service_fee
			) VALUES ($1, $2, $3, $4,$5)`,
		param.MaxPayout,
		param.MinPayout,
		param.Tax,
		param.Vat,
		param.ServiceFee,
	)

	return err
}
