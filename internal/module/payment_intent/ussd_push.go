package paymentintent

import (
	"context"
	"fmt"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentIntent) confirmPaymentWithUSSDPush(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	_ dto.ConfirmPaymentIntent,
	discount decimal.Decimal,
	paymentMethod dto.PaymentMethod,
) (*dto.PaymentProcessResponse, error) {
	p.logger.Info(ctx, "Confirm payment with USSD Push",
		zap.Any("Payment Data:", paymentIntent))

	// Check if provider config exists for this merchant and payment method
	providerConfig, ok, err := p.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        paymentIntent.Merchant.ID,
		PaymentMethodID:   paymentMethod.ID,
		PaymentMethodName: paymentMethod.Name,
	})
	if err != nil {
		return nil, err
	}

	var config *state.TLConfig
	if ok {
		config, ok = providerConfig.Config.(*state.TLConfig)
		if !ok {
			err = errors.ErrBadRequest.New("invalid USSD Push payment provider configuration")
			p.logger.Error(ctx,
				"invalid USSD Push payment provider configuration",
				zap.String("payment_method", string(paymentMethod.Name)),
				zap.String("merchant_id", paymentIntent.MerchantID.String()),
				zap.Error(err),
			)

			return nil, err
		}
	}

	var payerPhone string

	switch paymentIntent.PaymentType {
	case constant.PaymentTypeP2P, constant.PaymentTypeTopUp:
		user, err := p.userPersistence.GetUserByID(ctx, paymentIntent.PayerUserID)
		if err != nil {
			return nil, err
		}

		payerPhone = user.Phone
	case constant.PaymentTypeOneTime:
		payerPhone = paymentIntent.Customer.PhoneNumber
	}

	if payerPhone == "" {
		err = errors.ErrInvalidUserInput.New("payer phone number is required for USSD Push payment")
		p.logger.Error(ctx, "missing payer phone number for USSD Push payment",
			zap.String("payment_intent_id", paymentIntent.ID.String()),
			zap.Error(err),
		)

		return nil, err
	}
	
	// Prepare USSD Push payment request
	ussdPushRequest := telebirr.CreateUSSDPushPaymentRequest{
		CustomerPhone:            payerPhone,
		Amount:                   paymentIntent.Amount.Sub(discount),
		Currency:                 string(constant.ETB),
		OriginatorConversationID: paymentIntent.ID.String(),
	}

	// Validate the request
	if err := ussdPushRequest.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid USSD Push payment request")
		p.logger.Error(ctx, "USSD Push request validation failed", zap.Error(err))

		return nil, err
	}

	// Initiate USSD Push payment
	response, err := p.telebirrPlatform.InitiateUSSDPush(ctx, ussdPushRequest, config)
	if err != nil {
		return nil, err
	}

	// Check if the initial request was successful
	if !response.IsSuccessful() {
		err = errors.ErrBadRequest.New(fmt.Sprintf("USSD Push payment failed: %s", response.ResponseDesc))
		p.logger.Error(ctx, "USSD Push payment request failed",
			zap.String("response_code", response.ResponseCode),
			zap.String("response_desc", response.ResponseDesc),
			zap.String("service_status", response.ServiceStatus),
			zap.Error(err),
		)

		return nil, err
	}

	// Create standardized response for USSD Push (pending type - awaiting callback)
	responseData := map[string]interface{}{
		"conversation_id":            response.ConversationID,
		"originator_conversation_id": paymentIntent.ID.String(),
		"amount":                     paymentIntent.Amount.Sub(discount).String(),
		"currency":                   string(constant.ETB),
		"payer_phone":                payerPhone,
		"expected_callback_time":     "2-5 minutes",
	}

	return &dto.PaymentProcessResponse{
		PaymentID:        paymentIntent.ID,
		Type:             constant.PaymentResponseTypePending,
		ConfirmationData: responseData,
		Message:          "USSD Push payment initiated. Please check your phone for payment confirmation.",
		ProviderData:     response,
		Success:          true,
	}, nil
}

// USSDPushCallbackNotification handles the callback notification from Telebirr USSD system
func (p *paymentIntent) USSDPushCallbackNotification(
	ctx context.Context,
	payload telebirr.USSDPushCallbackRequest) error {
	// Validate callback payload
	if err := payload.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid USSD Push callback payload")
		p.logger.Error(ctx, "USSD Push callback validation failed", zap.Error(err))

		return err
	}

	paymentIntentID, err := uuid.Parse(payload.OriginatorConversationID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid payment intent id in callback")
		p.logger.Error(ctx, "invalid payment intent id in USSD Push callback", zap.Error(err))

		return err
	}

	// Get payment intent details
	paymentIntent, err := p.paymentPersistence.GetPaymentIntentDetail(ctx, paymentIntentID, uuid.Nil)
	if err != nil {
		return err
	}

	if paymentIntent.Status == constant.StatusSucceeded {
		p.logger.Info(ctx, "Payment already succeeded, ignoring callback",
			zap.String("payment_intent_id", paymentIntentID.String()))

		return nil
	}

	// Get payment method details
	paymentMethod, err := p.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, constant.USSDPush)
	if err != nil {
		return err
	}

	// Check provider configuration for account details
	_, providerConfigExists, err := p.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        paymentIntent.Merchant.ID,
		PaymentMethodID:   paymentMethod.ID,
		PaymentMethodName: paymentMethod.Name,
	})
	if err != nil {
		return err
	}

	var account *dto.Account
	if providerConfigExists {
		account, _, err = p.account.GetAccount(ctx, paymentIntent.MerchantID, "")
		if err != nil {
			return err
		}
	}

	// Prepare web payment confirmation
	sc := dto.WebPaymentConfirmation{
		PaymentID:              paymentIntentID,
		PaymentMethodName:      constant.USSDPush,
		UniqueRefNo:            payload.TransactionID,
		PaymentProviderAccount: p.accountingParams.TelebirrCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}

	// Check if payment was successful
	if !payload.IsPaymentSuccessful() {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = payload.ResultDesc
	}

	// Use merchant-specific account if available
	if account != nil {
		sc.MerchantProviderAccount = account.TelebirrAccountIn
	}

	// Process the callback through the standard payment confirmation flow
	_, err = p.ProcessProviderCallback(ctx, sc)

	return err
}
