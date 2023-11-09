package paymentintent

import (
	"context"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform/utils"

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

	var err error
	mID := uuid.UUID{}
	if domain, ok := ctx.Value("x-domain").(string); ok {
		switch domain {
		case string(constant.Merchant):
			if mID, err = uuid.Parse(ctx.Value("x-tenant").(string)); err != nil {
				err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
				p.logger.Error(ctx, "invalid merchant id", zap.Any("merchant-id", ctx.Value("x-tenant")), zap.Error(err))
				return nil, err
			}
		case string(constant.User):
			if merchant, ok := ctx.Value("x-merchant").(dto.Merchant); ok {
				mID = merchant.ID
			}
		}
	}

	param.Customer.MerchantID = mID
	customer, err := p.customerPersistance.CreateCustomer(ctx, param.Customer)
	if err != nil {
		return nil, err
	}

	hash, err := utils.GenerateHash(uuid.NewString()+time.Now().String()+utils.CapitalLetters, 8)
	if err != nil {
		return nil, err
	}

	return p.paymentPersistance.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ThirdPartyPaymentID: param.ThirdPartyPaymentID,
		PaymentType:         string(constant.PaymentTypeOneTime),
		StatusCode:          string(constant.StatusPending),
		Amount:              param.Amount,
		CallBackURL:         param.CallBackURL,
		ReturnURL:           param.ReturnURL,
		BranchID:            param.BranchID,
		MerchantID:          mID,
		Description:         param.Description,
		Extra:               param.Extra,
		BillRefNO:           hash,
		SplitBill:           param.SplitBill,
		CurrencyID:          param.CurrencyID,
		CustomerID:          customer.ID,
	})
}

func (p *paymentintent) EnatBankWebPaymentConfirmation(_ context.Context, _ enatbank.WebPayConfirmation) error {
	return nil
}
func (p *paymentintent) GetPaymentIntentDetailByID(ctx context.Context, paymentIntentID,
	merchantID string) (*dto.PaymentIntent, error) {
	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "merchant_id must be valid uuid")
		p.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID), zap.Error(err))
		return nil, err

	}
	pID, err := uuid.Parse(paymentIntentID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "merchant_id must be valid uuid")
		p.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", paymentIntentID), zap.Error(err))
		return nil, err

	}
	return p.paymentPersistance.GetPaymentIntentDetailByID(ctx, pID, mID)
}
