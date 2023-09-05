package customer

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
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
				string(constant.ACTIVE),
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
			Values: []string{string(constant.ACTIVE),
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
			Name:   "merchant_id",
			Type:   pagewave.Date,
			DBName: "m.merchant_id",
		},
		{
			Name:   "merchant_email",
			Type:   pagewave.Date,
			DBName: "m.email",
		},
		{
			Name:   "merchant_phone_number",
			Type:   pagewave.Date,
			DBName: "m.phone_number",
		},
		{
			Name:   "merchant_name",
			Type:   pagewave.Date,
			DBName: "m.merchant_name",
		},
		{
			Name:   "tin_number",
			Type:   pagewave.Date,
			DBName: "m.tin_number",
		},
		{
			Name:   "tin_number",
			Type:   pagewave.Date,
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
		c.log.Info(ctx, "invalid filed provided for filter param", zap.Error(err))
		return nil, nil, err
	}
	return c.customerStorage.GetAllCustomers(ctx, filter)
}
