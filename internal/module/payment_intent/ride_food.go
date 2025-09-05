package paymentintent

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"time"

	mpc "dev.azure.com/2f-capital/testproject/merchantportalclient.git/checkout/validate_callback"
	"github.com/google/uuid"
	"go.uber.org/zap"

	mp "dev.azure.com/2f-capital/testproject/merchantportalclient.git"
)

func (p *paymentIntent) CallBack(ctx context.Context, param mp.ProductPaymentRequest) error {
	resp := mpc.ValidateCallback(&param)

	acc, method, err := p.getBankDetails(ctx, resp.Method)
	if err != nil {
		return err
	}

	if _, err := p.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, method); err != nil {
		return err
	}

	pID, err := uuid.Parse(resp.ProductPaymentID)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid product payment id")
		p.logger.Warn(ctx, "invalid product payment id", zap.Error(err), zap.String("product-id", resp.ProductPaymentID))

		return err
	}

	intent, err := p.paymentPersistence.GetPaymentIntentDetail(ctx, pID, uuid.Nil)
	if err != nil {
		return err
	}

	if intent.Status == constant.StatusSucceeded {
		return nil
	}

	if intent.Status != constant.StatusPending {
		err := errors.ErrBadRequest.New("the request has already been completed,cancelled, or has expired")
		p.logger.Error(ctx, "the request has already been completed,cancelled, or has expired",
			zap.Any("payment-id", intent.ID), zap.Error(err))

		return err
	}

	if _, err := p.paymentPersistence.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:     intent.ID,
		Status: constant.StatusProcessing,
	}); err != nil {
		return err
	}

	sc := dto.WebPaymentConfirmation{
		PaymentID:              pID,
		PaymentMethodName:      method,
		UniqueRefNo:            param.PaymentIntent.ID,
		PaymentProviderAccount: acc,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}

	if mp.PaymentFailed == resp.Status {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = resp.ReasonFailed
	}

	_, err = p.ProcessProviderCallback(ctx, sc)

	return err
}

func (p *paymentIntent) getBankDetails(ctx context.Context, bank string) (string, constant.PaymentProvider, error) {
	var accNum string

	var method constant.PaymentProvider

	switch bank {
	case mp.Telebirr:
		accNum = p.accountingParams.TelebirrCashInAccount
		method = constant.Telebirr
	case mp.EnatBank:
		accNum = p.accountingParams.EnatBankCashInAccount
		method = constant.EnatBank
	case mp.ETHSwitch:
		accNum = p.accountingParams.EnatBankCashInAccount
		method = constant.EtSwitch
	case mp.Mpesa:
		accNum = p.accountingParams.MpesaCashInAccount
		method = constant.MPesa
	case mp.ZemenBank:
		accNum = p.accountingParams.ZemenBankCashInAccount
		method = constant.Zemen
	case mp.AmharaBank:
		accNum = p.accountingParams.AmharaBankCashInAccount
		method = constant.AmharaBank
	default:
		err := errors.ErrInvalidUserInput.New("invalid banking method")
		p.logger.Warn(ctx, "invalid banking method", zap.Error(err))

		return "", "", err
	}

	return accNum, method, nil
}
