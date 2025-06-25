package customer

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type customer struct {
	log             logit.Logger
	customerStorage storage.Customer
}

func Init(log logit.Logger, customerStorage storage.Customer) module.Customer {
	return &customer{
		log:             log,
		customerStorage: customerStorage,
	}
}

func (c *customer) GetAllCustomers(ctx context.Context,
	param pagewave.PgnFltQueryParams) ([]dto.CustomerList, *response.MetaData, error) {
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:   "full_name",
			Type:   pagewave.String,
			DBName: "c.full_name",
		},
		{
			Name:   "email",
			Type:   pagewave.String,
			DBName: "c.email",
		},
		{
			Name:   "phone_number",
			Type:   pagewave.String,
			DBName: "c.phone_number",
		},
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "c.status",
		},
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "c.updated_at",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "c.created_at",
		},
		{
			Name: "merchant_status",
			Type: pagewave.Enum,
			Values: []string{string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "m.status",
		},
		{
			Name:   "merchant_id",
			Type:   pagewave.String,
			DBName: "m.id",
		},
		{
			Name:   "merchant_updated_at",
			Type:   pagewave.Date,
			DBName: "m.updated_at",
		},
		{
			Name:   "merchant_created_at",
			Type:   pagewave.Date,
			DBName: "m.created_at",
		},
		{
			Name:   "merchant_email",
			Type:   pagewave.String,
			DBName: "m.email",
		},
		{
			Name:   "merchant_phone_number",
			Type:   pagewave.String,
			DBName: "m.phone_number",
		},
		{
			Name:   "merchant_name",
			Type:   pagewave.String,
			DBName: "m.merchant_name",
		},
		{
			Name:   "tin_number",
			Type:   pagewave.String,
			DBName: "m.tin_number",
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 10,
	})

	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
		c.log.Error(ctx, "invalid filed provided for filter param", zap.Error(err))

		return nil, nil, err
	}

	return c.customerStorage.GetAllCustomers(ctx, filter)
}

func (c *customer) GetIncomingCustomerMetrics(
	ctx context.Context,
	merchantID string,
	timeLabel string,
) (*dto.GetIncomingCustomerMetrics, error) {
	ID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		c.log.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, err
	}

	now := time.Now().UTC()

	var duration time.Duration

	switch timeLabel {
	case "1 day":
		duration = 24 * time.Hour
	case "7 days":
		duration = 7 * 24 * time.Hour
	case "15 days":
		duration = 15 * 24 * time.Hour
	case "1 month":
		duration = 30 * 24 * time.Hour // Approximate
	case "1 year":
		duration = 365 * 24 * time.Hour // Approximate
	default:
		err := errors.ErrBadRequest.New(fmt.Sprintf("unsupported timeLabel: %s", timeLabel))
		c.log.Error(ctx, "unsupported timeLabel:", zap.String("timeLabel", timeLabel))

		return nil, err
	}

	currEnd := now
	currStart := now.Add(-duration)
	prevEnd := currStart
	prevStart := currStart.Add(-duration)

	args := dto.GetIncomingCustomerMetricsParams{
		MerchantID:      ID,
		CurrWindowStart: currStart,
		CurrWindowEnd:   currEnd,
		PrevWindowStart: prevStart,
		PrevWindowEnd:   prevEnd,
	}

	return c.customerStorage.GetIncomingCustomerMetrics(ctx, args)
}
