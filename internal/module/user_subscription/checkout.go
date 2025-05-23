package usersubscription

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"
	"time"

	"github.com/google/uuid"
	"github.com/joomcode/errorx"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (s *userSubscription) CheckoutSubscription(ctx context.Context,
	id string, param dto.CheckoutSubscription) (interface{}, error) {
	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid checkout subscription data")
		s.logger.Error(ctx, "invalid checkout subscription data",
			zap.Any("checkout subscription data", param), zap.Error(err))
		return nil, err
	}

	sID, err := uuid.Parse(id)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid subscription id")
		s.logger.Error(ctx, "invalid subscription id",
			zap.Error(err),
			zap.String("subscription-id", id))
		return nil, err
	}

	userSubscription, err := s.userSubscriptionPersistence.GetUserSubscriptionByID(ctx,
		dto.GetUserSubscriptionByIDParams{
			ID: sID,
		})
	if err != nil {
		return nil, err
	}

	uspm, err := s.userSubscriptionPersistence.GetUserSubscriptionMethodByUserSubIDandStatus(
		ctx,
		dto.GetusersubscriptionMethodsParams{
			UserSubscriptionID: userSubscription.ID,
			Status:             constant.StatusActive,
		},
	)
	if err != nil && !errorx.IsOfType(err, errors.ErrNoRecordFound) {
		return nil, err
	}

	if uspm != nil && uspm.PaymentMethodID == param.PaymentMethod {
		err := errors.ErrBadRequest.New("You have already subscribed to this subscription plan")
		s.logger.Error(ctx, "already subscribed",
			zap.Error(err),
			zap.String("customer-id", userSubscription.Customer.ID.String()),
			zap.String("product-id", userSubscription.Price.ProductID.String()),
			zap.String("plan-id", userSubscription.Price.ID.String()),
			zap.String("payment-method", param.PaymentMethod.String()),
		)
		return nil, err
	}

	if userSubscription.Status == constant.StatusFailed ||
		userSubscription.Status == constant.StatusExpired ||
		userSubscription.Status == constant.StatusCancelled {
		err := errors.ErrBadRequest.New("the request has already been processed, cancelled, or has expired")
		s.logger.Error(ctx, "the request has already been processed, cancelled, or has expired",
			zap.Any("subscription-id", userSubscription.ID), zap.Error(err))
		return nil, err
	}

	if userSubscription.Status == constant.StatusProcessing {
		err := errors.ErrBadRequest.New("your request is being processed")
		s.logger.Error(ctx, "userSubscription is on process",
			zap.Any("subscription-id", userSubscription.ID), zap.Error(err))
		return nil, err
	}
	if userSubscription.TotalCyclesPaid != 0 {
		uspm, err = s.userSubscriptionPersistence.GetUserSubscriptionMethodByUserSubIDandStatus(
			ctx,
			dto.GetusersubscriptionMethodsParams{
				UserSubscriptionID: userSubscription.ID,
				Status:             constant.StatusProcessing,
			},
		)
		if err != nil && !errorx.IsOfType(err, errors.ErrNoRecordFound) {
			return nil, err
		}

		if uspm != nil {
			err := errors.ErrBadRequest.New("your request is being processed")
			s.logger.Error(ctx, "userSubscription is on process",
				zap.Any("subscription-id", userSubscription.ID), zap.Error(err))
			return nil, err
		}
	}

	// Check if the price plan is not active
	if userSubscription.Price.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("the subscription plan is not active")
		s.logger.Error(ctx,
			"the subscription plan is not active", zap.Error(err))
		return nil, err
	}

	// Check the payment method
	paymentMethod, err := s.paymentMethodPersistence.GetPaymentMethodByID(ctx, param.PaymentMethod)
	if err != nil {
		return nil, err
	}

	// Check if recurring is supported with the chosen payment method
	if paymentMethod.RecurringSupport != constant.StatusBoolYes {
		err := errors.ErrBadRequest.New("recurring is not supported with the chosen payment method")
		s.logger.Error(ctx,
			"recurring is supported with the chosen payment method", zap.Error(err))
		return nil, err
	}

	// Check if the payment method is not active
	if paymentMethod.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("the payment method is not active")
		s.logger.Error(ctx,
			"the payment method is not active", zap.String("method status",
				string(paymentMethod.Status)), zap.Error(err))
		return nil, err
	}

	// Create UserSubscription payment method
	userSubscriptionPaymentMethod, err := s.userSubscriptionPersistence.
		CreateUserSubscriptionPaymentMethod(ctx,
			dto.CreateUserSubscriptionMethodsParams{
				UserSubscriptionID: userSubscription.ID,
				PaymentMethodID:    param.PaymentMethod,
				Status:             constant.StatusProcessing,
			})
	if err != nil {
		return nil, err
	}

	method := map[constant.PaymentProvider]func(
		ctx context.Context,
		param dto.UserSubscriptionPaymentMethod,
		subscription dto.UserSubscription,
		// flat discount value
		discountValue decimal.Decimal,
	) (interface{}, error){
		constant.EnatBank: s.enatBankCheckout,
		constant.Telebirr: s.telebirrCheckout,
		constant.EtSwitch: s.etSwitchCheckout,
	}
	py, ok := method[paymentMethod.Name]
	if !ok {
		err := errors.ErrBadRequest.New("unsupported payment method provided")
		s.logger.Error(ctx,
			"unsupported payment method provided", zap.Error(err))
		return nil, err
	}

	//update UserSubscription status to processing
	if userSubscription.TotalCyclesPaid == 0 {
		if _, err := s.userSubscriptionPersistence.UpdateUserSubscription(ctx, dto.UserSubscription{
			ID:     userSubscription.ID,
			Status: constant.StatusProcessing,
		}); err != nil {
			return nil, err
		}
	}

	discountvalue, err := s.calculateDiscountesubscription(
		ctx,
		param.DiscountCode,
		param.PaymentMethod,
		*userSubscription,
	)
	if err != nil {
		return nil, err
	}

	return py(ctx, *userSubscriptionPaymentMethod, *userSubscription, discountvalue)
}
func (s *userSubscription) calculateDiscountesubscription(ctx context.Context,
	discountCode string, paymentMethodID uuid.UUID,
	userSubscription dto.UserSubscription) (decimal.Decimal, error) {
	if discountCode == "" {
		// If no discount code is provided, attempt to apply an active automatic discount
		return s.HandleAutomaticSubscriptionDiscount(ctx, paymentMethodID, userSubscription)
	}
	// Validate Discount
	discount, oK, err := s.Discount.GetActiveSubscriptionDiscount(ctx, dto.FetchActiveDiscountParams{
		DiscountCode:    discountCode,
		MerchantID:      userSubscription.Customer.MerchantID,
		PriceID:         userSubscription.Price.ID,
		PaymentMethodID: paymentMethodID,
	})
	if err != nil {
		return decimal.NewFromInt(0), err
	}
	if !oK {
		err := errors.ErrInvalidUserInput.New("The discount is not currently active")
		s.logger.Error(ctx, "The discount is not currently active",
			zap.Error(err), zap.String("discount_code", discountCode))
		return decimal.NewFromInt(0), err
	}
	exist, err := s.userSubscriptionPersistence.CheckDiscountUsage(ctx, dto.CheckDiscountUsageParams{
		DiscountID: discount.ID,
		CustomerID: userSubscription.Customer.ID,
		PriceID:    userSubscription.Price.ID,
	})
	if err != nil {
		return decimal.NewFromInt(0), err
	}
	discountvalue := decimal.NewFromInt(0)
	if exist {
		discountvalue = discount.PlanDiscount.Amount
		if discount.DiscountType == constant.AmountTypePercentage {
			discountvalue = userSubscription.Price.Amount.Mul(
				discount.PlanDiscount.Amount.Div(decimal.NewFromInt(100)))
		}
		// Add discount Code to UserSubscriptions
		if _, err := s.userSubscriptionPersistence.UpdateUserSubscription(ctx, dto.UserSubscription{
			ID:         userSubscription.ID,
			DiscountID: discount.ID,
		}); err != nil {
			return decimal.NewFromInt(0), err
		}
	}
	return discountvalue, nil

}
func (s *userSubscription) enatBankCheckout(
	ctx context.Context,
	subscriptionMethod dto.UserSubscriptionPaymentMethod,
	subscription dto.UserSubscription,
	// flat discount value
	discountValue decimal.Decimal,
) (interface{}, error) {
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
				zap.String("payment_method", string(constant.Telebirr)),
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
			err.Error()); err != nil {
			return nil, err
		}

		return nil, err
	}

	return result, nil
}

func (s *userSubscription) telebirrCheckout(
	ctx context.Context,
	subscriptionMethod dto.UserSubscriptionPaymentMethod,
	subscription dto.UserSubscription,
	// flat discount value
	_ decimal.Decimal,
) (interface{}, error) {
	// get provider config
	providerConfig, ok, err := s.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        subscription.Customer.MerchantID,
		PaymentMethodID:   subscriptionMethod.PaymentMethodID,
		PaymentMethodName: constant.Telebirr,
	})
	if err != nil {
		return nil, err
	}

	config := &s.teleBirrConfig
	if ok {
		config, ok = providerConfig.Config.(*state.TLConfig)
		if !ok {
			err = errors.ErrBadRequest.New(
				"invalid payment provider configuration")
			s.logger.Error(ctx,
				"invalid payment provider configuration",
				zap.String("payment_method", string(constant.Telebirr)),
				zap.String("merchant_id", subscription.Customer.MerchantID.String()),
				zap.Error(err),
			)
			return nil, err
		}
	}
	//Create mandate
	mandate, err := s.userSubscriptionPersistence.CreateUserMandate(ctx, dto.Mandate{
		PaymentMethodID: subscriptionMethod.ID,
	})
	if err != nil {
		return nil, err
	}

	//Send CreateMandate Request
	timestamp := constant.DateString(time.Now())
	cm, err := s.telebirrPlatform.CreateDDM(ctx, telebirr.CreateDDMRequest{
		ID:                   mandate.ID,
		TimeStamp:            timestamp,
		ReceiverParty:        subscription.Customer.PhoneNumber,
		PayerReferenceNumber: mandate.PayerRefID.String(),
		FirstPaymentDate:     timestamp[:8],
		Frequency:            string(subscription.Price.Frequency),
		ExpiredDate:          constant.DateString(time.Now().AddDate(20, 0, 0))[:8],
	}, config)
	if err != nil {
		if _, err := s.userSubscriptionPersistence.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
			ID:     mandate.ID,
			Status: constant.StatusFailed,
		}); err != nil {
			return nil, err
		}
		if err := s.RevertUserSubscriptionStatus(ctx, subscriptionMethod.ID,
			subscription, err.Error()); err != nil {
			return nil, err
		}
		return nil, err
	}

	return cm.Body, nil
}

func (p *userSubscription) HandleAutomaticSubscriptionDiscount(ctx context.Context,
	paymentMethodID uuid.UUID, sub dto.UserSubscription) (decimal.Decimal, error) {
	autoDiscount, ok, err := p.Discount.GetActiveAutomaticRecurringDiscount(ctx, dto.FetchActiveDiscountParams{
		MerchantID:      sub.Customer.MerchantID,
		PriceID:         sub.Price.ID,
		PaymentMethodID: paymentMethodID,
	})
	if err != nil {
		return decimal.Zero, nil
	}
	if !ok {
		err := errors.ErrInvalidUserInput.New("No active automatic recurring discount found")
		p.logger.Error(ctx, "No active automatic recurring discount is available for the selected payment method",
			zap.Error(err), zap.String("merchant-id", sub.Customer.MerchantID.String()),
			zap.String("price-id", sub.Price.ID.String()),
			zap.String("payment-method-id", paymentMethodID.String()))
		return decimal.Zero, err
	}
	exist, err := p.userSubscriptionPersistence.CheckDiscountUsage(ctx, dto.CheckDiscountUsageParams{
		DiscountID: autoDiscount.ID,
		CustomerID: sub.Customer.ID,
		PriceID:    sub.Price.ID,
	})
	if err != nil || !exist {
		return decimal.Zero, err
	}

	// Mark the discount as used by attaching its ID to the user subscription
	if _, err := p.userSubscriptionPersistence.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:         sub.ID,
		DiscountID: autoDiscount.ID,
	}); err != nil {
		return decimal.Zero, err
	}

	if autoDiscount.DiscountType == constant.AmountTypePercentage {
		return sub.Price.Amount.Mul(autoDiscount.Amount.Div(decimal.NewFromInt(100))), nil
	}
	return autoDiscount.Amount, nil
}
