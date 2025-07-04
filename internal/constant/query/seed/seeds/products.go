package seeds

import (
	"context"
	"log"

	"paymentgateway/internal/constant/model/dto"

	"github.com/jackc/pgx/v4/pgxpool"
)

func CreateProducts(db *pgxpool.Pool, param *dto.Product) error {
	log.Println(param)
	_, err := db.Exec(context.Background(),
		`INSERT INTO products(
			id,
			name,
			merchant_id,
			branch_id,
			description, 
			status
			) VALUES ($1, $2, $3, $4, $5,$6)`,
		param.ID,
		param.Name,
		param.MerchantID,
		param.BranchID,
		param.Description,
		param.Status,
	)

	return err
}
