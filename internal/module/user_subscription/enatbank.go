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

	//check if transaction already exist
	exist, err := s.paymentIntent.CheckTransactionExists(ctx, param.BillRefNo, paymentMethod.ID)
	if err != nil {
		return nil, err
	}

	if exist {
		err := errors.ErrBadRequest.New("transaction already exist by the given bill reference number")
		s.logger.Error(ctx,
			"transaction already exist",
			zap.Error(err),
			zap.String("user_subscription_id", subscription.ID.String()),
			zap.String("bill_ref_no", param.BillRefNo),
		)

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
		TransTime:              param.RequestDateTime,
		PaymentProviderAccount: s.accountingParams.EnatBankCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
	}

	if Ok {
		account, _, err := s.accounting.GetAccount(ctx, product.MerchantID, "")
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
			Status: constant.StatusCanceled,
		}); err != nil {
		return err
	}

	return nil
}

func (s *userSubscription) enatBankCheckout(
	ctx context.Context,
	subscriptionMethod dto.UserSubscriptionPaymentMethod,
	subscription dto.UserSubscription,
	// flat discount value
	discountValue decimal.Decimal,
) (*dto.SubscriptionProcessResponse, error) {
	// get provider config
	providerConfig, ok, err := s.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        subscription.Customer.MerchantID,
		PaymentMethodID:   subscriptionMethod.PaymentMethodID,
		PaymentMethodName: constant.EnatBank,
	})
	if err != nil {
		return nil, err
	}

	pConfig := &s.enatBankParams
	if ok {
		pConfig, ok = providerConfig.Config.(*state.EnatBankConfig)
		if !ok {
			err = errors.ErrBadRequest.New(
				"invalid payment provider configuration")
			s.logger.Error(ctx,
				"invalid payment provider configuration",
				zap.String("payment_method", string(constant.EnatBank)),
				zap.String("merchant_id", subscription.Customer.MerchantID.String()),
				zap.Error(err),
			)

			return nil, err
		}
	}

	s.logger.Info(ctx, "Checkout subscription with enat bank",
		zap.Any("Subscription Data:", subscription))
	// get price config
	price, err := s.pricePersistence.GetPriceByID(ctx, dto.GetPriceParams{
		ID:         subscription.Price.ID,
		MerchantID: subscription.Customer.MerchantID,
	})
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
	if price.SurchargeMerchant == constant.StatusBoolNO {
		surCharge = subscription.Price.Amount.Mul(
			serviceFee.Div(decimal.NewFromInt(100)))
	}

	param := enatbank.SubscriptionRequest{
		PhoneNumber:       subscription.Customer.PhoneNumber,
		SubscriptionID:    subscriptionMethod.ID.String(),
		Frequency:         string(subscription.Price.Frequency),
		Amount:            subscription.Price.Amount.Add(surCharge),
		Currency:          price.Currency.Code,
		RequestDateTime:   time.Now().String(),
		Remark:            subscription.Remark,
		SubscriptionType:  constant.NEWSUBSCRIPTION,
		EffectiveDate:     time.Now(),
		NumberOfCycles:    int(subscription.Price.RecurringCycle),
		FrequencyInterval: subscription.Price.FrequencyInterval,
		Discount:          discountValue,
	}

	existingSubscription, ok, err := s.userSubscriptionPersistence.CheckIfCustomerHaveSubscription(ctx,
		dto.GetUserSubscriptionByCustomerIDandProductIDParams{
			CustomerID: subscription.Customer.ID,
			ProductID:  subscription.Price.ProductID,
			PriceID:    subscription.Price.ID,
		})
	if err != nil {
		return nil, err
	}

	if ok {
		param.EffectiveDate = existingSubscription.CurrentPeriodEnd
	}

	result, err := s.enatBankPlatform.CreateMandate(ctx, param, pConfig)
	if err != nil {
		if err := s.RevertUserSubscriptionStatus(ctx,
			subscriptionMethod.ID,
			subscription,
			err.Error(),
			constant.EnatBank,
			subscriptionMethod.PaymentMethodID,
			subscription.Customer.MerchantID,
			subscription.Customer.PhoneNumber,
		); err != nil {
			return nil, err
		}

		return nil, err
	}

	// Create standardized response for EnatBank subscription (pending type - awaiting callback)
	return &dto.SubscriptionProcessResponse{
		SubscriptionID:   subscription.ID,
		Type:             constant.SubscriptionResponseTypePending,
		ConfirmationData: result,
		Message:          "Subscription setup initiated. Please complete on your device.",
		ProviderData:     result,
		Success:          true,
	}, nil
}
