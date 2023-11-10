package paymentintent

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentintent) confirmPaymentWithAmharaBank(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	paymentMethod dto.PaymentMethod,
	customerConsent dto.CustomerConsent,
	_ decimal.Decimal,
) (interface{}, error) {

	p.logger.Info(ctx, "Confirm payment with mpesa",
		zap.Any("Payment Data:", paymentIntent))

	oID, err := p.GenerateHash(ctx, paymentIntent.ID.String())
	if err != nil {
		return nil, err
	}
	customerPayment := dto.CustomerPayment{
		ID:                      paymentIntent.Customer.ID,
		CustomerPaymentMethodID: paymentMethod.ID,
		PaymentIntentID:         paymentIntent.ID,
		OrderID:                 oID,
		CustomerPaymentMethod: &dto.CustomerPaymentMethod{
			AccountNumber: customerConsent.AccountNumber,
		},
	}

	err = p.ahmaraBankPlatform.ValidateTransaction(ctx, paymentIntent, customerPayment)
	if err != nil {
		return nil, err
	}

	acc := dto.CustomerAccount{
		CustomerID:      paymentIntent.Customer.ID,
		AccountNumber:   customerConsent.AccountNumber,
		PaymentMethodID: paymentMethod.ID,
	}
	if err := acc.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.logger.Error(ctx,
			"Invalid Input", zap.Error(err))
		return nil, err
	}

	customerAccount, err := p.customerPersistance.CreateCustomerAccount(ctx, acc)
	if err != nil {
		return nil, err
	}

	paymentResult, err := p.ahmaraBankPlatform.MakeTransaction(ctx, paymentIntent, dto.CustomerPayment{
		ID:                      paymentIntent.Customer.ID,
		CustomerPaymentMethodID: paymentMethod.ID,
		PaymentIntentID:         paymentIntent.ID,
		OrderID:                 oID,
		CustomerPaymentMethod: &dto.CustomerPaymentMethod{
			AccountNumber: customerAccount.AccountNumber,
		},
	},
		dto.CustomerConsent{
			AccountNumber:   customerAccount.AccountNumber,
			PaymentMethodID: paymentMethod.ID.String(),
		},
	)
	if err != nil {
		return nil, err
	}

	return paymentResult, nil
}

func (p *paymentintent) GenerateHash(ctx context.Context, input string) (string, error) {
	hash := sha256.New()

	_, err := hash.Write([]byte(input))
	if err != nil {
		err := errors.ErrInternalServerError.New("unable to generate hash for payment order")
		p.logger.Error(ctx,
			"unsupported payment method provided", zap.Error(err))
		return "", err
	}

	hashBytes := hash.Sum(nil)

	hashString := hex.EncodeToString(hashBytes)

	if len(hashString) > 12 {
		hashString = hashString[:12]
	}

	return hashString, nil
}
