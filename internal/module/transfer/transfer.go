package transfer

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type transfer struct {
	transferStorage      storage.Transfer
	paymentMethodStorage storage.PaymentMethod
	merchantPersistance  storage.Merchant

	log logit.Logger
}

func Init(transferStorage storage.Transfer,
	paymentMethodStorage storage.PaymentMethod,
	merchantPersistance storage.Merchant,
	log logit.Logger) module.Transfer {
	return &transfer{
		transferStorage:      transferStorage,
		paymentMethodStorage: paymentMethodStorage,
		log:                  log,
		merchantPersistance:  merchantPersistance,
	}
}

func (t *transfer) Create(ctx context.Context, param dto.CreateTransfer) (*dto.Transfer, error) {
	paymentmethods, _, err := t.paymentMethodStorage.GetAllPaymentMethods(ctx, pagewave.FilterParams{})
	if err != nil {
		return nil, err
	}

	if err := param.Validate(paymentmethods); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		t.log.Error(ctx,
			"Invalid Input", zap.Error(err))
		return nil, err
	}

	merchantID := uuid.Nil
	transferSource := constant.TransferSourceExternal
	var merchant *dto.Merchant

	if domain, ok := ctx.Value("x-domain").(string); ok {
		switch domain {
		case string(constant.Merchant):
			merchantID, err = uuid.Parse(ctx.Value("x-tenant").(string))
			if err != nil {
				err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
				t.log.Error(ctx, "invalid merchant id", zap.Any("merchant-id", ctx.Value("x-tenant")), zap.Error(err))
				return nil, err
			}

			merchant, err = t.merchantPersistance.GetMerchantByID(ctx, merchantID)
			if err != nil {
				return nil, err
			}

			transferSource = constant.TransferSourceInternal

		case string(constant.User):
			m, ok := ctx.Value("x-merchant").(dto.Merchant)
			if !ok {
				err = errors.ErrInvalidUserInput.New("invalid merchant ")
				t.log.Error(ctx, "invalid merchant id", zap.Any("merchant", ctx.Value("x-merchant")), zap.Error(err))
				return nil, err
			}

			merchant = &m
			merchantID = merchant.ID
		}
	}

	if param.CallBackURL == "" {
		param.CallBackURL = merchant.CallbackURL
	}

	if param.ReturnURL == "" {
		param.ReturnURL = merchant.ReturnURL
	}

	return t.transferStorage.Create(ctx, merchantID, param, transferSource)
}
