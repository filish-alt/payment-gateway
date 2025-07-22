package wallet

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"

	"go.uber.org/zap"
)

func (w *wallet) Deposit(ctx context.Context,
	ssoID string, param dto.InitDeposit) (*dto.Deposit, error) {
	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		w.logger.Error(ctx, "invalid Input", zap.Error(err))
		return nil, err
	}

	_, err := w.userPersistence.GetUserByID(ctx, ssoID)
	if err != nil {
		return nil, err
	}

	currency, err := w.currencyPersistence.GetCurrenciesByID(ctx, param.CurrencyID)
	if err != nil {
		return nil, err
	}

	pay, err := w.walletPersistence.CreateTopupPaymentIntent(ctx, dto.InitDeposit{
		UserID:              ssoID,
		ThirdPartyPaymentID: param.ThirdPartyPaymentID,
		Amount:              param.Amount,
		CurrencyID:          param.CurrencyID,
		Status:              constant.StatusPending,
		PaymentReason:       string(constant.PaymentReasonWALLETTOPUP),
		Extra:               param.Extra,
		ReturnURL:           param.ReturnURL,
	})
	if err != nil {
		return nil, err
	}

	pay.Currency = *currency
	pay.TopayURL = fmt.Sprintf(w.topayURL, pay.ID.String())
	return pay, nil
}
