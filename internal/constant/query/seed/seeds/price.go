package seeds

import (
	"context"

	"paymentgateway/internal/constant/model/dto"

	"github.com/jackc/pgx/v4/pgxpool"
)

func CreatePrice(db *pgxpool.Pool, param *dto.Price) error {
	_, err := db.Exec(context.Background(),
		`INSERT INTO prices (
			name,
			product_id,
			currency_id,
			description,
			amount,
			expiration,
			status,
			frequency,
			recurring_cycle,
			frequency_interval
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8,$9, $10)`,
		param.Name,
		param.ProductID,
		param.CurrencyID,
		param.Description,
		param.Amount,
		param.Expiration,
		param.Status,
		param.Frequency,
		param.RecurringCycle,
		param.FrequencyInterval,
	)

	return err
}
