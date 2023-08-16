package seeds

import (
	"context"
	"log"

	"github.com/jackc/pgx/v4/pgxpool"
	"paymentgateway/internal/constant/model/dto"
)

func CreateProducts(db *pgxpool.Pool, param *dto.Product) error {
	log.Println(param)
	_, err := db.Exec(context.Background(),
		`INSERT INTO products(
			id,
			name,
			branch_id,
			description, 
			status
			) VALUES ($1, $2, $3, $4, $5)`,
		param.ID,
		param.Name,
		param.BranchID,
		param.Description,
		param.Status,
	)
	return err
}
