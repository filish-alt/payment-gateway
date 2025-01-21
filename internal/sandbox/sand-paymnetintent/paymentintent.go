package sandboxpaymentintent


import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type sandbox_paymentintent struct {
	module.PaymentIntent
	logger              logit.Logger
	paymentPersistance  storage.PaymentIntent
	paymentMethodPersistance storage.PaymentMethod
	state state.PaymentConfig
}

func InitPaymentIntent(paymentintent module.PaymentIntent, logger logit.Logger,paymentpersistance storage.PaymentIntent, paymentMethodPersistance storage.PaymentMethod,state state.PaymentConfig) module.PaymentIntent {
	return &sandbox_paymentintent{
		PaymentIntent: paymentintent,
		logger: logger,
		paymentPersistance: paymentpersistance,
		paymentMethodPersistance: paymentMethodPersistance,
		state: state,
	}
}
func (p *sandbox_paymentintent) ConfirmPaymentIntent(ctx context.Context,
	paymentID string, param dto.ConfirmPaymentIntent) (interface{}, error) {
	paymentMethod := &dto.PaymentMethod{}
	var err error
	if param.PaymentMethod != uuid.Nil {
		paymentMethod, err = p.paymentMethodPersistance.GetPaymentMethodByID(ctx, param.PaymentMethod)
		if err != nil {
			return nil, err
		}
	}
	if err := param.Validate(*paymentMethod); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.logger.Error(ctx,
			"Invalid Input", zap.Error(err))
		return nil, err
	}

	pID, err := uuid.Parse(paymentID)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid payment id")
		p.logger.Error(ctx,
			"Invalid Input", zap.Error(err))
		return nil, err
	}

	payment, err := p.paymentPersistance.GetPaymentIntentDetail(ctx, pID, uuid.Nil)
	if err != nil {
		return nil, err
	}

	var valid bool
	switch paymentMethod.Name {
	case constant.EnatBank:
		for _, account := range p.state.BankAccountSample {
			p.logger.Debug(ctx, "Checking EnatBank account", zap.String("account", account))
			if account == param.AccountNumber {
				valid = true
				break
			}
		}
    case constant.Telebirr,constant.MPesa, constant.Airtime:
		for _, account := range p.state.PhonenumberSample {
			if account == payment.Customer.PhoneNumber {
				valid = true
				break
			}
		}

	
   case constant.AmharaBank,constant.Zemen:
	for _, account := range p.state.OtpBankSample {
		if account.AccountNumber == param.AccountNumber && account.OTP == param.OTP{
			valid = true
			break
		}
	}

}
  if !valid {
	err := errors.ErrBadRequest.New("validation failed for the provided input")
	p.logger.Error(ctx, "validation failed", zap.Any("payment method", paymentMethod), zap.Error(err))
	return nil, err
   }

	return p.py(ctx, *payment)
}


func (p *sandbox_paymentintent) py(ctx context.Context, payment dto.PaymentIntent) (interface{}, error) {
	
	p.logger.Info(ctx, "Payment Intent Confirmed", zap.String("Payment ID", payment.ID.String()))
	return map[string]interface{}{
		"status":  "success",
		"message": "Payment intent confirmed successfully",
	}, nil
}