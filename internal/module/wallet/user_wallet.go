package wallet

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/utils"

	"go.uber.org/zap"
)

func (w *wallet) Deposit(ctx context.Context,
	param dto.InitDeposit) (*dto.InitDepositResponse, error) {
	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		w.logger.Error(ctx, "invalid Input", zap.Error(err))

		return nil, err
	}

	paymentMethod, err := w.paymentMethodPersistence.GetPaymentMethodByID(ctx, param.PaymentMethod)
	if err != nil {
		return nil, err
	}

	if paymentMethod.WebSupport != constant.StatusBoolYes {
		err := errors.ErrBadRequest.New("the payment method does not support web payment")
		w.logger.Error(ctx,
			"the payment method does not support web payment",
			zap.Any("Payment Method:", paymentMethod), zap.Error(err))

		return nil, err
	}

	if paymentMethod.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("the payment method is not active")
		w.logger.Error(ctx,
			"the payment method is not active", zap.String("method status",
				string(paymentMethod.Status)), zap.Error(err))

		return nil, err
	}

	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		w.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	pay, err := w.walletPersistence.CreateTopupPaymentIntent(ctx, dto.InitDeposit{
		UserID:        user.SsoID,
		Amount:        param.Amount,
		CurrencyID:    param.CurrencyID,
		Status:        constant.StatusProcessing,
		PaymentReason: string(constant.PaymentReasonWALLETTOPUP),
		PaymentMethod: param.PaymentMethod,
		Extra:         param.Extra,
		ReturnURL:     param.ReturnURL,
	})
	if err != nil {
		return nil, err
	}

	method := map[constant.PaymentProvider]func(
		ctx context.Context,
		paymentIntent dto.Deposit,
		user dto.UserDetail,
	) (interface{}, error){
		constant.EnatBank: w.confirmPaymentWithEnatBank,
		constant.Telebirr: w.confirmPaymentWithTeleBirr,
		constant.MPesa:    w.confirmPaymentWithMpesa,
		constant.Awash:    w.confirmPaymentWithAwash,
	}

	py, ok := method[paymentMethod.Name]
	if !ok {
		err := errors.ErrBadRequest.New("unsupported payment method provided")
		w.logger.Error(ctx,
			"unsupported payment method provided", zap.Error(err))

		return nil, err
	}

	res, err := py(ctx, *pay, *user)
	if err != nil {
		if _, err := w.walletPersistence.UpdateTopupPaymentIntent(ctx,
			dto.UpdateTopupPaymentIntent{
				ID:           pay.ID,
				Status:       constant.StatusFailed,
				ReasonFailed: err.Error(),
			}); err != nil {
			return nil, err
		}

		return nil, err
	}

	return &dto.InitDepositResponse{
		ID:  pay.ID,
		URL: res,
	}, nil
}
