package paymentlink

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	sqlcustom "dev.azure.com/2f-capital/go-packages/utils.git/sql"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type paymentLinkPersistence struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func Init(persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.PaymentLink {
	return &paymentLinkPersistence{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}

func (s *paymentLinkPersistence) CreatePaymentLink(ctx context.Context, mID uuid.UUID,
	param dto.CreatePaymentLinkInput) (*dto.PaymentLinkOutput, error) {

	code := uuid.New().String()[:8]
	link, err := s.persistenceQueries.CreatePaymentLink(ctx, db.CreatePaymentLinkParams{
		MerchantID:  mID,
		Code:        code,
		Title:       param.Title,
		ExpiresAt:   sql.TimeOrNull(param.ExpiresAt),
		Status:      "ACTIVE",
		MaxUsage:    sql.Int64OrNull(param.MaxUsage),
		TotalAmount: sql.DecimalOrNull(param.TotalAmount),
	})
	if err != nil {
		err := errors.ErrUnableToCreate.Wrap(err, "error creating the product")
		s.logger.Error(ctx, "unable to create the product", zap.Error(err), zap.Any("product", param))

		return nil, err
	}
	var productIDs []uuid.UUID

	for _, item := range param.Items {
		itemID := uuid.New()
		err := s.persistenceQueries.AddProductToPaymentLink(ctx, db.AddProductToPaymentLinkParams{
			ID:                    itemID,
			PaymentLinkID:         link.ID,
			ProductID:             item.ProductID,
			MerchantQuantity:      item.Quantity,
			AllowCustomerQuantity: item.CustomerCanAdjust,
			MinQuantity:           sqlcustom.Int64OrNull(item.MinQuantity),
			MaxQuantity:           sqlcustom.Int64OrNull(item.MaxQuantity),
		})
		if err != nil {
			err := errors.ErrUnableToCreate.Wrap(err, "failed to add payment link item")
			s.logger.Error(ctx, "failed to add payment link item", zap.Error(err), zap.Any("product", param))

			return nil, err
		}
		productIDs = append(productIDs, item.ProductID)
	}
	return &dto.PaymentLinkOutput{
		ID:         link.ID,
		MerchantID: link.MerchantID,
		Title:      link.Title,
		ProductID:  productIDs,
		ExpiresAt:  link.ExpiresAt.Time,
	}, nil
}
