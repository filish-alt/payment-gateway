package paymentintent

import (
	"context"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type paymentintent struct {
	logger              logit.Logger
	paymentPersistance  storage.PaymentIntent
	customerPersistance storage.Customer
}

func Init(logger logit.Logger,
	paymentPersistance storage.PaymentIntent,
	customerPersistance storage.Customer,
) module.PaymentIntent {
	return &paymentintent{
		logger:              logger,
		paymentPersistance:  paymentPersistance,
		customerPersistance: customerPersistance,
	}
}

func (p *paymentintent) InitPaymentIntent(ctx context.Context,
	param dto.InitPaymentIntent) (*dto.PaymentIntent, error) {

	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.logger.Error(ctx,
			"Invalid Input", zap.Error(err))
		return nil, err
	}

	merchantID, err := uuid.Parse(ctx.Value("x-tenant").(string))
	if err != nil && merchantID != uuid.Nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
		p.logger.Error(ctx, "invalid merchant id", zap.Any("merchant-id", ctx.Value("x-tenant")), zap.Error(err))
		return nil, err
	}

	// check if merchantID is not nill
	if merchantID == uuid.Nil {
		merchantID = param.MerchantID
	}

	param.MerchantID = merchantID
	param.Customer.MerchantID = merchantID

	// check merchant id not nill
	if param.MerchantID == uuid.Nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
		p.logger.Error(ctx, "invalid merchant id", zap.Any("merchant-id", ctx.Value("x-tenant")), zap.Error(err))
		return nil, err
	}

	// check if customer exists
	customer, err := p.customerPersistance.CreateCustomer(ctx, param.Customer)
	if err != nil {
		return nil, err
	}

	return p.paymentPersistance.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ThirdPartyPaymentID: param.ThirdPartyPaymentID,
		PaymentType:         string(constant.PaymentTypeOneTime),
		StatusCode:          string(constant.StatusPending),
		Amount:              param.Amount,
		CurrencyID:          param.CurrencyID,
		CallBackURL:         param.CallBackURL,
		ReturnURL:           param.ReturnURL,
		BranchID:            param.BranchID,
		MerchantID:          param.MerchantID,
		Description:         param.Description,
		Extra:               param.Extra,
		BillRefNO:           param.BillRefNO,
		SplitBill:           param.SplitBill,
		CustomerID:          customer.ID,
	})
}
