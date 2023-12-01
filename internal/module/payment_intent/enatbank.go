package paymentintent

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentintent) confirmPaymentWithEnatBank(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	_ dto.PaymentMethod,
	_ dto.CustomerConsent,
	discount decimal.Decimal,
) (interface{}, error) {

	p.logger.Info(ctx, "Confirm payment with enat bank",
		zap.Any("Payment Data:", paymentIntent))
	amount := paymentIntent.Amount.Sub(discount)
	currency, err := p.currencyPersistance.GetCurrenciesByID(ctx, paymentIntent.CurrencyID)
	if err != nil {
		return nil, err
	}

	param := enatbank.WebPay{
		TransactionID:   paymentIntent.ID,
		OrderID:         paymentIntent.ID,
		PhoneNumber:     paymentIntent.Customer.PhoneNumber,
		Amount:          amount,
		Currency:        currency.Code,
		TransDateTime:   time.Now().String(),
		TransactionType: string(paymentIntent.PaymentType),
		ReturnURL:       paymentIntent.ReturnURL,
		Remark:          paymentIntent.Description,
		Status:          string(paymentIntent.Status),
	}

	paymentResult, err := p.enatBankPlatform.WebPay(ctx, param)
	if err != nil {
		return nil, err
	}

	return paymentResult, nil
}

func (p *paymentintent) EnatbankCallBackNotification(ctx context.Context,
	param enatbank.WebPayConfirmation) (*enatbank.WebPayConfirmationResponse, error) {

	pID, err := uuid.Parse(param.OrderID)
	if err != nil {
		return nil, err
	}
	p.logger.Info(ctx, "EnatbankCallBackNotification", zap.Any("param", param), zap.Any("PaymentID", pID))

	sc := dto.WebPaymentConfirmation{
		PaymentID:              pID,
		PaymentMethodName:      constant.EnatBank,
		UniqueRefNo:            param.ConversationID,
		PaymentProviderAccount: p.accountingParams.EnatBankCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}
	if param.ErrorCode != "0" {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = param.ErrorDescription
	}

	confirmation, err := p.webPaymentConfirmation(ctx, sc)
	if err != nil {
		return nil, err
	}

	return &enatbank.WebPayConfirmationResponse{
		AcknowledgementID: confirmation.ID,
	}, nil
}
