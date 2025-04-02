package usersubscription

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/state"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (s *userSubscription) ConfirmCallBack(
	ctx context.Context,
	param enatbank.SubscriptionConfirmationResponse) (*enatbank.EBSubscriptionConfirmationForSystem, error) {
	// get user subscription
	subscriptionMethodID, err := uuid.Parse(param.SubscriptionID)
	if err != nil {
		err = errors.ErrEnatBankInvalidRequest.Wrap(err, "unable to parse subscription method id")
		s.logger.Error(ctx, "unable to parse subscription method id", zap.Error(err))
		return nil, err
	}

	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		s.logger.Error(ctx,
			"Invalid Input", zap.Error(err))
		return nil, err
	}

	subscription, err := s.userSubscriptionPersistence.GetUserSubscriptionsByMethodID(ctx, subscriptionMethodID)
	if err != nil {
		return nil, err
	}

	product, err := s.productPersistence.GetProductByID(ctx, subscription.Price.ProductID,
		subscription.Customer.MerchantID)
	if err != nil {
		return nil, err
	}

	config, err := s.config.GetConfig(ctx)
	if err != nil {
		return nil, err
	}
	merchant, err := s.merchantPersistence.GetMerchantByID(ctx, subscription.Customer.MerchantID)
	if err != nil {
		return nil, err
	}
	serviceFee := config.ServiceFee
	if !merchant.ServiceFee.IsZero() {
		serviceFee = merchant.ServiceFee
	}
	surCharge := decimal.Zero
	if subscription.Price.SurchargeMerchant == constant.StatusBoolNO {
		surCharge = subscription.Price.Amount.
			Mul(serviceFee.
				Div(decimal.NewFromInt(100)),
			)
	}

	paymentMethod, err := s.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, constant.EnatBank)
	if err != nil {
		return nil, err
	}

	paymentProviderConfig := &s.enatBankParams
	providerConfig, Ok, err := s.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        product.MerchantID,
		PaymentMethodID:   paymentMethod.ID,
		PaymentMethodName: constant.EnatBank,
	})
	if err != nil {
		return nil, err
	}

	if Ok {
		paymentProviderConfig, Ok = providerConfig.Config.(*state.EnatBankConfig)
		if !Ok {
			err = errors.ErrBadRequest.New("invalid payment provider configuration")
			s.logger.Error(ctx,
				"invalid payment provider configuration",
				zap.String("payment_method", string(paymentMethod.Name)),
				zap.String("merchant_id", product.MerchantID.String()),
				zap.Error(err),
			)
			return nil, err
		}
	}
	wallet, err := s.wallet.GetPrimaryWalletByMerchantID(ctx, product.MerchantID)
	if err != nil {
		return nil, err
	}
	paymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		Status:                   constant.StatusProcessing,
		ThirdPartyPaymentID:      subscription.ThirdPartyID,
		UserSubscriptionMethodID: subscriptionMethodID,
		PaymentType:              constant.PaymentTypeRecurring,
		Amount:                   subscription.Price.Amount.Add(surCharge),
		CurrencyID:               subscription.Price.CurrencyID,
		CallBackURL:              subscription.CallBackURL,
		ReturnURL:                subscription.ReturnURL,
		BranchID:                 product.BranchID,
		Extra:                    subscription.Extra,
		CustomerID:               subscription.Customer.ID,
		SplitBill:                constant.StatusBoolNO,
		MerchantID:               product.MerchantID,
		ReasonFailed:             param.ErrorDescription,
		ConfigVersion:            config.Version,
		ProviderCut:              decimal.NewFromInt(paymentProviderConfig.RecurringCut),
		Description:              subscription.Price.Description,
		WalletID:                 wallet.ID,
	})
	if err != nil {
		return nil, err
	}

	sc := dto.SubscriptionPaymentConfirmation{
		Payment:                *paymentIntent,
		PaymentMethodName:      constant.EnatBank,
		UniqueRefNo:            param.BillRefNo,
		TransTime:              param.SubscriptionRequest.RequestDateTime,
		PaymentProviderAccount: s.accountingParams.EnatBankCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
	}

	if Ok {
		account, err := s.accounting.GetAccount(ctx, product.MerchantID)
		if err != nil {
			return nil, err
		}
		sc.MerchantProviderAccount = account.EnatBankAccountIn
	}

	if param.ErrorCode != "0" {
		sc.ReasonFailed = param.ErrorDescription
		sc.PaymentSucceeded = constant.StatusBoolNO
	}

	p, err := s.ConfirmUserSubscriptionPaymentCallBack(ctx, sc, paymentProviderConfig, Ok)
	if err != nil {
		return nil, err
	}

	return &enatbank.EBSubscriptionConfirmationForSystem{
		AcknowledgementID: p.ID,
	}, nil
}

func (s *userSubscription) enatBankCancelUserSubscription(
	ctx context.Context,
	uspm *dto.UserSubscriptionPaymentMethod,
	us dto.UserSubscription,
	feedback dto.FeedBack,
	providerConfig *state.EnatBankConfig,
) error {
	if _, err := s.enatBankPlatform.CancelSubscriptionEnatBank(ctx, enatbank.EBcancelSubscriptionRequest{
		PhoneNumber:       us.Customer.PhoneNumber,
		SubscriptionID:    uspm.ID.String(),
		ConversationID:    uspm.ID.String(),
		TerminationRemark: feedback.Reason,
		TerminationDate:   time.Now(),
	}, providerConfig); err != nil {
		return err
	}

	if _, err := s.userSubscriptionPersistence.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:     uspm.ID,
			Status: constant.StatusCancelled,
		}); err != nil {
		return err
	}

	return nil
}
