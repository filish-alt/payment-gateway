package merchant

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
)

type merchant struct {
	log logit.Logger
	db  persistencedb.PersistenceDB
}

func Init(log logit.Logger, db persistencedb.PersistenceDB) storage.Merchant {
	return &merchant{
		log: log,
		db:  db,
	}
}

func (m *merchant) GetMerchantByID(_ context.Context, merchanID uuid.UUID) (*dto.Merchant, error) {
	if merchanID != uuid.MustParse("07947fa3-ce94-4c13-882e-0a79ec6ada69") {
		return nil, errors.ErrResourceNotFound.New("service not found")
	}
	return &dto.Merchant{
		Status: dto.StatusActive,
		ID:     uuid.MustParse("07947fa3-ce94-4c13-882e-0a79ec6ada69"),
		Secret: "$argon2id$v=19$m=65536,t=4,p=8$0iecG2UIh5CfMQ$lnN7Ra9sMsg6eghee8AITyGBa1g0sEB562uLHY8LF4w",
	}, nil
}
