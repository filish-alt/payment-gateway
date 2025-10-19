package usersubscription

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"

	"github.com/google/uuid"
	"github.com/joomcode/errorx"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (s *userSubscription) CheckoutSubscription(ctx context.Context,
	id string, param dto.CheckoutSubscription) (*dto.SubscriptionProcessResponse, error) {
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

	if uspm != nil && uspm.PaymentMethodID.String() == param.PaymentMethod {
		err := errors.ErrBadRequest.New("You have already subscribed to this subscription plan")
		s.logger.Error(ctx, "already subscribed",
			zap.Error(err),
			zap.String("customer-id", userSubscription.Customer.ID.String()),
			zap.String("product-id", userSubscription.Price.ProductID.String()),
			zap.String("plan-id", userSubscription.Price.ID.String()),
			zap.String("payment-method", param.PaymentMethod),
		)

		return nil, err
	}

	if userSubscription.Status == constant.StatusFailed ||
		userSubscription.Status == constant.StatusExpired ||
		userSubscription.Status == constant.StatusCanceled {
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
		uspm, err := s.userSubscriptionPersistence.GetUserSubscriptionMethodByUserSubIDandStatus(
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

	pmID, err := uuid.Parse(param.PaymentMethod)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid payment method id")
		s.logger.Error(ctx, "invalid payment method id",
			zap.Error(err),
			zap.String("payment method-id", param.PaymentMethod))

		return nil, err
	}

	// Check the payment method
	paymentMethod, err := s.paymentMethodPersistence.GetPaymentMethodByID(ctx, pmID)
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
				PaymentMethodID:    pmID,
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
	) (*dto.SubscriptionProcessResponse, error){
		constant.EnatBank: s.enatBankCheckout,
		constant.Telebirr: s.telebirrCheckout,
		constant.EtSwitch: s.etSwitchCheckout,
		constant.Wallet:   s.walletCheckout,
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
		pmID,
		*userSubscription,
	)
	if err != nil {
		return nil, err
	}

	standardizedResponse, err := py(ctx, *userSubscriptionPaymentMethod, *userSubscription, discountvalue)
	if err != nil {
		if err := s.RevertUserSubscriptionStatus(
			ctx,
			userSubscriptionPaymentMethod.ID,
			*userSubscription,
			err.Error(),
			*paymentMethod,
		); err != nil {
			return nil, err
		}

		return nil, err
	}

	return standardizedResponse, nil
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

func (s *userSubscription) HandleAutomaticSubscriptionDiscount(ctx context.Context,
	paymentMethodID uuid.UUID, sub dto.UserSubscription) (decimal.Decimal, error) {
	autoDiscount, ok, err := s.Discount.GetActiveAutomaticRecurringDiscount(ctx, dto.FetchActiveDiscountParams{
		MerchantID:      sub.Customer.MerchantID,
		PriceID:         sub.Price.ID,
		PaymentMethodID: paymentMethodID,
	})
	if err != nil {
		return decimal.Zero, err
	}

	if !ok {
		return decimal.Zero, nil
	}

	exist, err := s.userSubscriptionPersistence.CheckDiscountUsage(ctx, dto.CheckDiscountUsageParams{
		DiscountID: autoDiscount.ID,
		CustomerID: sub.Customer.ID,
		PriceID:    sub.Price.ID,
	})
	if err != nil {
		return decimal.Zero, err
	}

	if !exist {
		return decimal.Zero, nil
	}

	// Mark the discount as used by attaching its ID to the user subscription
	if _, err := s.userSubscriptionPersistence.UpdateUserSubscription(ctx, dto.UserSubscription{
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
