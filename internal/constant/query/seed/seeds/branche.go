package seeds

import (
	"context"

	"github.com/jackc/pgx/v4/pgxpool"
	"paymentgateway/internal/constant/model/dto"
)

func CreateBranch(db *pgxpool.Pool, param *dto.Branch) error {
	_, err := db.Exec(context.Background(),
		`INSERT INTO branches (
			id,
			name,
			merchant_branch_code,
			merchant_id, 
			address, 
			status, 
			email, 
			website,
			is_default
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8,$9)`,
		param.ID,
		param.Name,
		param.MerchantBranchCode,
		param.MerchantID,
		param.Address,
		param.Status,
		param.Email,
		param.Website,
		param.IsDefault,
	)

	return err
}
