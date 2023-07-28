package seeds

import (
	"context"
	"log"
	"paymentgateway/internal/constant/model/dto"

	"github.com/jackc/pgx/v4/pgxpool"
)

func CreateProductAndService(db *pgxpool.Pool, param *dto.ProductAndService) error {
	log.Println(param)
	_, err := db.Exec(context.Background(),
		`INSERT INTO product_and_services(
			id,
			name,
			branch_id,
			business_id, 
			description, 
			status
			) VALUES ($1, $2, $3, $4, $5, $6)`,
		param.ID,
		param.Name,
		param.BranchID,
		param.BusinessID,
		param.Description,
		param.Status,
	)
	return err
}
