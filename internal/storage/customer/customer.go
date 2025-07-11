package customer

import (
	"context"
	"encoding/json"
	"fmt"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
)

type customerPersistence struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func InitCustomer(persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.Customer {
	return &customerPersistence{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}

func (c *customerPersistence) CreateCustomer(ctx context.Context,
	param dto.Customer) (*dto.Customer, error) {
	createdCustomer, err := c.persistenceQueries.CreateCustomer(ctx,
		db.CreateCustomerParams{
			MerchantID:  param.MerchantID,
			PhoneNumber: param.PhoneNumber,
			FullName:    sql.StringOrNull(param.FullName),
			Email:       sql.StringOrNull(param.Email),
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create customer")
		c.logger.Error(ctx,
			"unable to create customer", zap.Error(err))

		return nil, err
	}

	return &dto.Customer{
		ID:          createdCustomer.ID,
		MerchantID:  createdCustomer.MerchantID,
		FullName:    createdCustomer.FullName.String,
		PhoneNumber: createdCustomer.PhoneNumber,
		Email:       createdCustomer.Email.String,
		Status:      constant.Status(createdCustomer.Status),
		CreatedAt:   param.CreatedAt,
		UpdatedAt:   param.UpdatedAt,
	}, nil
}

func (c *customerPersistence) GetCustomerByID(ctx context.Context,
	param uuid.UUID) (*dto.Customer, error) {
	cDB, err := c.persistenceQueries.GetCustomerByID(ctx, param)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err = errors.ErrNoRecordFound.Wrap(err, "customer not found")
			c.logger.Error(ctx, "customer not found with this ID", zap.Error(err))

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get customer")
		c.logger.Error(ctx, "unable to find customer due to db error", zap.Error(err))

		return nil, err
	}

	return &dto.Customer{
		ID:          cDB.ID,
		MerchantID:  cDB.MerchantID,
		FullName:    cDB.FullName.String,
		PhoneNumber: cDB.PhoneNumber,
		Email:       cDB.Email.String,
		Status:      constant.Status(cDB.Status),
		CreatedAt:   cDB.CreatedAt,
		UpdatedAt:   cDB.UpdatedAt,
	}, nil
}
func (c *customerPersistence) GetCustomerByPhoneNum(ctx context.Context,
	phone string, merchantID uuid.UUID) (*dto.Customer, error) {
	cDB, err := c.persistenceQueries.GetCustomerByPhoneNum(ctx, db.GetCustomerByPhoneNumParams{
		PhoneNumber: phone,
		MerchantID:  merchantID,
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err = errors.ErrNoRecordFound.Wrap(err, "customer not found")
			c.logger.Error(ctx, "customer not found with this ID", zap.Error(err))

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get customer")
		c.logger.Error(ctx, "unable to find customer due to db error", zap.Error(err))

		return nil, err
	}

	return &dto.Customer{
		ID:          cDB.ID,
		MerchantID:  cDB.MerchantID,
		FullName:    cDB.FullName.String,
		PhoneNumber: cDB.PhoneNumber,
		Email:       cDB.Email.String,
		Status:      constant.Status(cDB.Status),
		CreatedAt:   cDB.CreatedAt,
		UpdatedAt:   cDB.UpdatedAt,
	}, nil
}
func (c *customerPersistence) GetAllCustomers(ctx context.Context,
	param pagewave.FilterParams) ([]dto.CustomerList, *response.MetaData, error) {
	customers, metadata, err := c.persistenceQueries.GetAllCustomers(ctx, param)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "error unable to get the list of customers")
		c.logger.Error(ctx,
			"error unable to get the list of customers", zap.Error(err))

		return nil, nil, err
	}

	result := []dto.CustomerList{}
	for _, v := range customers {
		result = append(result, dto.CustomerList{
			ID:          v.ID,
			FullName:    v.FullName.String,
			Email:       v.Email.String,
			PhoneNumber: v.PhoneNumber,
			Status:      constant.Status(v.Status),
			CreatedAt:   v.CreatedAt,
			UpdatedAt:   v.UpdatedAt,
			Merchant:    v.Merchant,
		})
	}

	return result, metadata, nil
}

func (c *customerPersistence) GetActiveSubscribersMetrics(ctx context.Context,
	arg dto.GetActiveSubscribersMetricsParams) (*dto.GetActiveSubscribersMetrics, error) {
	ic, err := c.persistenceQueries.GetActiveSubscribersMetrics(ctx, db.GetActiveSubscribersMetricsParams{
		MerchantID:      arg.MerchantID,
		CurrWindowStart: arg.CurrWindowStart,
		CurrWindowEnd:   arg.CurrWindowEnd,
		PrevWindowStart: arg.PrevWindowStart,
		PrevWindowEnd:   arg.PrevWindowEnd,
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err = errors.ErrNoRecordFound.Wrap(err, "active subscribers metrics not found")
			c.logger.Error(ctx, "active subscribers metrics not found", zap.Error(err))

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get active subscribers metrics")
		c.logger.Error(ctx, "unable to find active subscribers metrics", zap.Error(err))

		return nil, err
	}

	return &dto.GetActiveSubscribersMetrics{
		CountCurrent:  ic.CountCurrent,
		CountPrevious: ic.CountPrevious,
		Diff:          ic.Diff,
		PctDiff:       ic.PctDiff,
	}, nil
}

func (c *customerPersistence) GetIncomingCustomerMetrics(ctx context.Context,
	arg dto.GetIncomingCustomerMetricsParams) (*dto.GetIncomingCustomerMetrics, error) {
	ic, err := c.persistenceQueries.GetIncomingCustomerMetrics(ctx, db.GetIncomingCustomerMetricsParams{
		MerchantID:      arg.MerchantID,
		CurrWindowStart: arg.CurrWindowStart,
		CurrWindowEnd:   arg.CurrWindowEnd,
		PrevWindowStart: arg.PrevWindowStart,
		PrevWindowEnd:   arg.PrevWindowEnd,
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err = errors.ErrNoRecordFound.Wrap(err, "incoming customer metrics not found")
			c.logger.Error(ctx, "incoming customer metrics  not found", zap.Error(err))

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get incoming customer metrics")
		c.logger.Error(ctx, "unable to find incoming customer metrics", zap.Error(err))

		return nil, err
	}

	return &dto.GetIncomingCustomerMetrics{
		CountCurrent:  ic.CountCurrent,
		CountPrevious: ic.CountPrevious,
		Diff:          ic.Diff,
		PctDiff:       ic.PctDiff,
	}, nil
}

func (c *customerPersistence) GetTopSpendingCustomers(
	ctx context.Context,
	merchantID uuid.UUID,
	param dto.TopSpendingCustomersQueryParams,
) ([]dto.GetTopSpendingCustomersRow, *response.MetaData, error) {
	topCustomers, metadata, err := c.persistenceQueries.GetTopSpendingCustomers(ctx, merchantID, param)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err = errors.ErrNoRecordFound.Wrap(err, "top customers list not found")
			c.logger.Error(ctx, "top customers list not found", zap.Error(err))

			return nil, nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get top customers")
		c.logger.Error(ctx, "unable to find top customers due to db error", zap.Error(err))

		return nil, nil, err
	}

	return topCustomers, metadata, nil
}

func (c *customerPersistence) PaymentTypeSummaryByMerchant(ctx context.Context,
	arg dto.PaymentTypeSummaryByMerchantParams) (*dto.PaymentTypeSummary, error) {
	dbSummary, err := c.persistenceQueries.PaymentTypeSummaryByMerchant(ctx, db.PaymentTypeSummaryByMerchantParams{
		MerchantID:      arg.MerchantID,
		CurrWindowStart: arg.CurrWindowStart,
		CurrWindowEnd:   arg.CurrWindowEnd,
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err = errors.ErrNoRecordFound.Wrap(err, "payment type summary not found")
			c.logger.Error(ctx, "payment type summary not found", zap.Error(err))
			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get payment type summary")
		c.logger.Error(ctx, "unable to get payment type summary", zap.Error(err))
		return nil, err
	}

	// Handle payment methods unmarshaling—driver may hand us bytes, string,
	// slice of interface/maps, or pgtype.JSON. We just marshal anything else.
	var paymentMethods []dto.PaymentMethodSummary
	if dbSummary.PaymentMethods != nil {
		var (
			raw []byte
			err error
		)
		switch v := dbSummary.PaymentMethods.(type) {
		case []byte:
			raw = v
		case string:
			raw = []byte(v)
		default:
			// fallback: marshal whatever we got
			raw, err = json.Marshal(v)
			if err != nil {
				c.logger.Error(ctx,
					"failed to marshal payment methods for fallback",
					zap.String("go-type", fmt.Sprintf("%T", v)),
					zap.Error(err),
				)
				return nil, errors.ErrInternalServerError.Wrap(err, "invalid payment methods data")
			}
		}

		if err := json.Unmarshal(raw, &paymentMethods); err != nil {
			c.logger.Error(ctx,
				"failed to unmarshal payment methods JSON",
				zap.ByteString("raw", raw),
				zap.Error(err),
			)
			return nil, errors.ErrInternalServerError.Wrap(err, "invalid payment methods data")
		}
	}

	return &dto.PaymentTypeSummary{
		SubscriptionTotal: dbSummary.SubscriptionTotal,
		OnetimeTotal:      dbSummary.OnetimeTotal,
		BillerTotal:       dbSummary.BillerTotal,
		SubscriptionPct:   dbSummary.SubscriptionPct,
		OnetimePct:        dbSummary.OnetimePct,
		BillerPct:         dbSummary.BillerPct,
		PaymentMethods:    paymentMethods,
	}, nil
}
