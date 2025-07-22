package wallet

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"time"
)

func (w *wallet) confirmPaymentWithEnatBank(
	ctx context.Context,
	paymentIntent dto.Deposit,
	paymentMethod dto.PaymentMethod,
	user dto.Users,
) (interface{}, error) {
	currency, err := w.currencyPersistence.GetCurrenciesByID(ctx,
		paymentIntent.CurrencyID)
	if err != nil {
		return nil, err
	}

	param := enatbank.WebPay{
		TransactionID:   paymentIntent.ID,
		OrderID:         paymentIntent.ID,
		PhoneNumber:     user.Phone,
		Amount:          paymentIntent.Amount,
		Currency:        currency.Code,
		TransDateTime:   time.Now().String(),
		TransactionType: string(paymentIntent.PaymentReason),
		ReturnURL:       paymentIntent.ReturnURL,
		Status:          string(paymentIntent.Status),
	}

	return w.enatBankPlatform.WebPay(ctx, param, nil)
}
