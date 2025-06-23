package seeds

import (
	"context"

	"paymentgateway/internal/constant/model/dto"

	"github.com/jackc/pgx/v4/pgxpool"
)

func CreatePaymentMethod(db *pgxpool.Pool, param *dto.PaymentMethod) error {
	_, err := db.Exec(context.Background(),
		`INSERT INTO payment_methods (
			name,
			label,
			status,
			logo,
			web_support,
			bill_support,
			recurring_support,
			payout_support
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		param.Name,
		param.Label,
		param.Status,
		param.Logo,
		param.WebSupport,
		param.BillSupport,
		param.RecurringSupport,
		param.PayoutSupport,
	)

	return err
}
