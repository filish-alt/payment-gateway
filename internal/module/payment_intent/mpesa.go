package paymentintent

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/utils"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentIntent) confirmPaymentWithMpesa(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	_ dto.ConfirmPaymentIntent,
	discount decimal.Decimal,
	_ dto.PaymentMethod,
) (interface{}, error) {
	p.logger.Info(ctx, "Confirm payment with mpesa",
		zap.Any("Payment Data:", paymentIntent))

	hash, err := utils.GenerateHash(paymentIntent.ID.String()+paymentIntent.CreatedAt.String(), 12)
	if err != nil {
		return nil, err
	}

	return p.mpesaPlatform.InitiateOC(ctx, dto.MpesaOcInitiate{
		Amount:           paymentIntent.Amount.Sub(discount),
		PartyA:           paymentIntent.Customer.PhoneNumber,
		PhoneNumber:      paymentIntent.Customer.PhoneNumber,
		AccountReference: hash,
		TransactionDesc:  utils.SanitizePaymentDescription(paymentIntent.Description),
	},
		paymentIntent.ID.String())
}

func (p *paymentIntent) Validate(ctx context.Context, param dto.ValidationTransaction) error {
	// TODO: to be implemented
	if p.driver.DriverPhone != param.BillRefNumber {
		return &dto.ValidationCallbackError{
			ResultCode: "C2B00012",
			ResultDesc: "Invalid Account Number",
		}
	}

	num1, err := strconv.ParseFloat(param.TransAmount, 64)
	if err != nil {
		return &dto.ValidationCallbackError{
			ResultCode: "C2B00016",
			ResultDesc: "Other Error",
		}
	}

	if p.driver.Amount != num1 {
		return &dto.ValidationCallbackError{
			ResultCode: "C2B00013",
			ResultDesc: "Invalid Amount",
		}
	}

	if p.driver.ShortCode != param.BusinessShortCode {
		return &dto.ValidationCallbackError{
			ResultCode: "C2B00015",
			ResultDesc: "Invalid Shortcode",
		}
	}

	p.logger.Info(ctx, "no error")

	return nil
}
func (p *paymentIntent) MpesaCallback(ctx context.Context,
	param dto.Envelope, paymentID string) error {
	pID, err := uuid.Parse(paymentID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "paymentID must be valid uuid")
		p.logger.Error(ctx, "invalid paymentID", zap.String("outtradeNo", paymentID),
			zap.Error(err))

		return err
	}

	exists, err := p.userWalletPersistence.CheckTopupPaymentIntentExists(ctx, pID)
	if err != nil {
		return err
	}

	if exists {
		return p.MpesaWalletCallback(ctx, param, pID)
	}

	pi, err := p.paymentPersistence.GetPaymentIntentDetail(ctx, pID, uuid.Nil)
	if err != nil {
		return err
	}

	paymentMethod, err := p.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, constant.MPesa)
	if err != nil {
		return err
	}

	sc := dto.WebPaymentConfirmation{
		PaymentID:              pi.ID,
		PaymentMethodName:      constant.MPesa,
		UniqueRefNo:            param.Envelope.Body.StkCallback.CheckoutRequestID,
		PaymentProviderAccount: p.accountingParams.MpesaCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}
	if param.Envelope.Body.StkCallback.ResultCode != 0 {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = param.Envelope.Body.StkCallback.ResultDesc
	}

	_, Ok, err := p.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        pi.MerchantID,
		PaymentMethodID:   paymentMethod.ID,
		PaymentMethodName: constant.MPesa,
	})
	if err != nil {
		return err
	}

	if Ok {
		account, _, err := p.account.GetAccount(ctx, pi.MerchantID, "")
		if err != nil {
			return err
		}

		sc.MerchantProviderAccount = account.MpesaAccountIn
	}

	_, err = p.webPaymentConfirmation(ctx, sc)

	return err
}
func (p *paymentIntent) MpesaWalletCallback(ctx context.Context,
	param dto.Envelope, pID uuid.UUID) error {
	pi, err := p.userWalletPersistence.GetTopupPaymentIntentByID(ctx, pID)
	if err != nil {
		return err
	}

	sc := dto.WebPaymentConfirmation{
		PaymentID:              pi.ID,
		PaymentMethodName:      constant.MPesa,
		UniqueRefNo:            param.Envelope.Body.StkCallback.CheckoutRequestID,
		PaymentProviderAccount: p.accountingParams.MpesaCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}
	if param.Envelope.Body.StkCallback.ResultCode != 0 {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = param.Envelope.Body.StkCallback.ResultDesc
	}

	_, err = p.webPaymentConfirmation(ctx, sc)

	return err
}
