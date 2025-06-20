package paymentmethods

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"go.uber.org/zap"
)

type paymentMethod struct {
	paymentMethodPersistence storage.PaymentMethod
	logger                   logit.Logger
}

func Init(
	paymentMethodPersistence storage.PaymentMethod,
	logger logit.Logger) module.PaymentMethod {
	return &paymentMethod{
		paymentMethodPersistence: paymentMethodPersistence,
		logger:                   logger,
	}
}

func (p *paymentMethod) GetAllPaymentMethods(ctx context.Context,
	param pagewave.PgnFltQueryParams) ([]dto.PaymentMethod, *response.MetaData, error) {
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name: "name",
			Type: pagewave.String,
		},
		{
			Name: "label",
			Type: pagewave.String,
		},
		{
			Name: "status",
			Type: pagewave.String,
		},
		{
			Name: "web_support",
			Type: pagewave.String,
		},
		{
			Name: "bill_support",
			Type: pagewave.String,
		},
		{
			Name: "recurring_support",
			Type: pagewave.String,
		},
		{
			Name: "payout_support",
			Type: pagewave.String,
		},
		{
			Name: "updated_at",
			Type: pagewave.Date,
		},
		{
			Name: "created_at",
			Type: pagewave.Date,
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
		p.logger.Error(ctx, "invalid filed provided for filter param", zap.Error(err))

		return nil, nil, err
	}

	return p.paymentMethodPersistence.GetAllPaymentMethods(ctx, filter)
}
