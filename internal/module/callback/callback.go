package callback

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type callback struct {
	logger                   logit.Logger
	customerPersistance      storage.Customer
	currencyPersistance      storage.Currency
	paymentPersistance       storage.PaymentIntent
	config                   storage.Config
	merchantPersistance      storage.Merchant
	paymentMethodPersistance storage.PaymentMethod
	discount                 storage.Discount
	callBack                 storage.CallBack
	httpClinet               platform.HTTPClient
}

func NewCallback(logger logit.Logger,
	customerPersistance storage.Customer,
	currencyPersistance storage.Currency,
	paymentPersistance storage.PaymentIntent,
	config storage.Config,
	merchantPersistance storage.Merchant,
	paymentMethodPersistance storage.PaymentMethod,
	discount storage.Discount,
	callBack storage.CallBack,
	httpClinet platform.HTTPClient,
) module.Callback {
	return &callback{
		logger:                   logger,
		customerPersistance:      customerPersistance,
		currencyPersistance:      currencyPersistance,
		paymentPersistance:       paymentPersistance,
		config:                   config,
		merchantPersistance:      merchantPersistance,
		paymentMethodPersistance: paymentMethodPersistance,
		discount:                 discount,
		callBack:                 callBack,
		httpClinet:               httpClinet,
	}
}
func (c *callback) CallBackHandler(data string) error {
	ctx := context.Background()
	id, err := uuid.Parse(data)
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "error parsing callback id")
		c.logger.Error(ctx, "error parsing uuid", zap.Error(err))
		return err
	}
	_, err = c.callBack.GetCallBack(ctx, dto.CallBack{
		ID: id,
	})
	if err != nil {
		return err
	}
	return nil
}
