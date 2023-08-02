package seeds

import (
	"context"
	"paymentgateway/internal/constant/model/dto"

	"github.com/jackc/pgx/v4/pgxpool"
)

func CreateMerchant(db *pgxpool.Pool, param *dto.Merchant) error {
	_, err := db.Exec(context.Background(),
		`INSERT INTO merchants (
			id,
			name,
			email,
			phone_number,
			address,
			merchant_name,
			license_document, 
			license_number, 
			tin_number, 
			secret, 
			logo,
			unit_amount,
			recurring,
			detail,
			return_url,
			call_back_url,
			commission,
			status
			) VALUES ($1, $2, $3, $4, $5, $6, $7, $8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18)`,
		param.ID,
		param.Name,
		param.Email,
		param.PhoneNumber,
		param.Address,
		param.MerchantName,
		param.LicenseDocument,
		param.LicenseNumber,
		param.TINNumber,
		param.Secret,
		param.Logo,
		param.UnitAmount,
		param.Recurring,
		param.Detail,
		param.ReturnURL,
		param.CallbackURL,
		param.Commission,
		param.Status,
	)
	return err
}
