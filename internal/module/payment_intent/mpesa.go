package paymentintent

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"strconv"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (m *paymentintent) confirmPaymentWithMpesa(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	_ dto.PaymentMethod,
	_ dto.CustomerConsent,
	discount decimal.Decimal,
) (interface{}, error) {

	m.logger.Info(ctx, "Confirm payment with mpesa",
		zap.Any("Payment Data:", paymentIntent))
	amount := paymentIntent.Amount.Sub(discount)
	param := dto.MpesaOcInitiate{
		Amount:      amount,
		PartyA:      paymentIntent.Customer.PhoneNumber,
		PhoneNumber: paymentIntent.Customer.PhoneNumber,
	}

	paymentResult, err := m.mpesaPlatform.InitiateOC(ctx, param,
		paymentIntent.ID.String())
	if err != nil {
		return nil, err
	}

	return paymentResult, nil
}

func (m *paymentintent) Validate(ctx context.Context, param dto.ValidationTransaction) error {

	// TODO: to be implemented
	if m.driver.DriverPhone != param.BillRefNumber {
		return &dto.ValidationCallback{
			ResultCode: "C2B00012",
			ResultDesc: "Invalid Account Number",
		}
	}

	num1, err := strconv.ParseFloat(param.TransAmount, 64)
	if err != nil {
		return &dto.ValidationCallback{
			ResultCode: "C2B00016",
			ResultDesc: "Other Error",
		}
	}

	if m.driver.Amount != num1 {
		return &dto.ValidationCallback{
			ResultCode: "C2B00013",
			ResultDesc: "Invalid Amount",
		}
	}

	if m.driver.ShortCode != param.BusinessShortCode {
		return &dto.ValidationCallback{
			ResultCode: "C2B00015",
			ResultDesc: "Invalid Shortcode",
		}
	}
	m.logger.Info(ctx, "no error")
	return nil
}
func (m *paymentintent) MpesaCallback(ctx context.Context, param dto.Envelope, paymentID string) error {
	pID, err := uuid.Parse(paymentID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "paymentID must be valid uuid")
		m.logger.Error(ctx, "invalid paymentID", zap.String("outtradeNo", paymentID),
			zap.Error(err))
		return err

	}
	pi, err := m.paymentPersistance.GetPaymentIntentDetail(ctx, pID, uuid.Nil)
	if err != nil {
		return err
	}

	sc := dto.WebPaymentConfirmation{
		PaymentID:              pi.ID,
		PaymentMethodName:      constant.MPesa,
		UniqueRefNo:            param.Envelope.Body.StkCallback.CheckoutRequestID,
		PaymentProviderAccount: m.accountingParams.MpesaCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}
	if param.Envelope.Body.StkCallback.ResultCode != 0 {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = param.Envelope.Body.StkCallback.ResultDesc
	}
	_, err = m.webPaymentConfirmation(ctx, sc)
	return err
}
