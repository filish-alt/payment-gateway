package usersubscription

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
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
		s.logger.Info(ctx, "invalid checkout subscription data",
			zap.Any("checkout subscription data", param), zap.Error(err))
		return nil, err
	}

	sID, err := uuid.Parse(id)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid subscription id")
		s.logger.Info(ctx, "invalid subscription id",
			zap.Error(err),
			zap.String("subscription-id", id))
		return nil, err
	}

	userSubscription, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx,
		dto.GetUserSubscriptionByIDParams{
			ID: sID,
		})
	if err != nil {
		return nil, err
	}

	uspm, err := s.userSubscriptionPersistance.GetUserSubscriptionMethodByUserSubIDandStatus(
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

	// Check if the price plan is not active
	if userSubscription.Price.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("the subscription plan is not active")
		s.logger.Error(ctx,
			"the subscription plan is not active", zap.Error(err))
		return nil, err
	}

	// Check the payment method
	paymentMethod, err := s.paymentMethodPersistance.GetPaymentMethodByID(ctx, param.PaymentMethod)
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
	userSubscriptionPaymentMethod, err := s.userSubscriptionPersistance.
		CreateUserSubscriptionPaymentMethod(ctx,
			dto.CreateUserSubscriptionMethodsParams{
				UserSubscriptionID: userSubscription.ID,
				PaymentMethodID:    param.PaymentMethod,
			})
	if err != nil {
		return nil, err
	}

	method := map[string]func(
		ctx context.Context,
		param dto.UserSubscriptionPaymentMethod,
		subscription dto.UserSubscription,
		// flat discount value
		discountValue decimal.Decimal,
	) (interface{}, error){
		constant.EnatBank: s.enatBankCheckout,
		constant.Telebirr: s.telebirrCheckout,
	}
	py, ok := method[paymentMethod.Name]
	if !ok {
		err := errors.ErrBadRequest.New("unsupported payment method provided")
		s.logger.Error(ctx,
			"unsupported payment method provided", zap.Error(err))
		return nil, err
	}

	//update UserSubscription status to processing
	if _, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:     userSubscription.ID,
		Status: constant.StatusProcessing,
	}); err != nil {
		return nil, err
	}
	discountvalue := decimal.NewFromInt(0)
	if param.DiscountCode != "" {
		discountvalue, err = s.calculateDiscountesubscription(ctx, param.DiscountCode, param.PaymentMethod, *userSubscription)
		if err != nil {
			return nil, err
		}
	}

	return py(ctx, *userSubscriptionPaymentMethod, *userSubscription, discountvalue)
}
func (s *userSubscription) calculateDiscountesubscription(ctx context.Context,
	discountCode string, paymentMethodID uuid.UUID,
	userSubscription dto.UserSubscription) (decimal.Decimal, error) {
	// Validate Discount
	discount, oK, err := s.Discount.FetchActiveDiscountByCode(ctx, dto.FetchActiveDiscountParams{
		Code:            discountCode,
		PriceID:         userSubscription.Price.ID,
		PaymentMethodID: paymentMethodID,
	})
	if err != nil {
		return decimal.NewFromInt(0), err
	}
	if !oK {
		err := errors.ErrInvalidUserInput.New("At present, this discount code is inactive")
		s.logger.Info(ctx, "At present, this discount code is inactive",
			zap.Error(err), zap.String("discount_code", discountCode))
		return decimal.NewFromInt(0), err
	}
	CustomerUsage, err := s.userSubscriptionPersistance.CheckCustomerDiscountUsage(ctx,
		dto.GetCustomerDiscountUsage{
			DiscountID: discount.ID,
			CustomerID: userSubscription.Customer.ID,
		})
	if err != nil {
		return decimal.NewFromInt(0), err
	}
	if CustomerUsage >= discount.MaxRedemptionPerUser {
		err := errors.ErrInvalidUserInput.New("At present, this discount code is inactive")
		s.logger.Info(ctx, "At present, this discount code is inactive",
			zap.Error(err), zap.String("discount_code", discountCode))
		return decimal.NewFromInt(0), err
	}
	discountvalue := discount.Amount
	if discount.DiscountType == constant.DiscountTypePERCENT {
		discountvalue = userSubscription.Price.Amount.Mul(
			discount.Amount.Div(decimal.NewFromInt(100)))
	}
	totalUsage, err := s.userSubscriptionPersistance.GetDiscountUsage(ctx, discount.ID)
	if err != nil {
		return decimal.NewFromInt(0), err
	}
	if discount.MaxBudget != 0 {
		usageAmount := discount.Amount.Mul(decimal.NewFromInt(totalUsage)).Add(discountvalue)
		if decimal.NewFromInt(discount.MaxBudget).LessThan(usageAmount) {
			err := errors.ErrInvalidUserInput.New("At present, this discount code is inactive")
			s.logger.Info(ctx, "At present, this discount code is inactive",
				zap.Error(err), zap.String("discount_code", discountCode))
			return decimal.NewFromInt(0), err
		}
	} else if discount.MaxRedemption <= totalUsage {
		err := errors.ErrInvalidUserInput.New("At present, this discount code is inactive")
		s.logger.Info(ctx, "At present, this discount code is inactive",
			zap.Error(err), zap.String("discount_code", discountCode))
		return decimal.NewFromInt(0), err
	}
	// Add discount Code to UserSubscriptions
	if _, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:         userSubscription.ID,
		DiscountID: discount.ID,
	}); err != nil {
		return decimal.NewFromInt(0), err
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

	s.logger.Info(ctx, "Checkout subscription with enat bank",
		zap.Any("Subscription Data:", subscription))
	// get price config
	price, err := s.pricePersistance.GetPriceByID(ctx, subscription.Price.ID, subscription.Customer.MerchantID)
	if err != nil {
		return nil, err
	}

	//update UserSubscription status to processing
	if _, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:     subscription.ID,
		Status: constant.StatusProcessing,
	}); err != nil {
		return nil, err
	}
	param := enatbank.SubscriptionRequest{
		PhoneNumber:       subscription.Customer.PhoneNumber,
		SubscriptionID:    subscriptionMethod.ID.String(),
		Frequency:         string(subscription.Price.Frequency),
		Amount:            subscription.Price.Amount,
		Currency:          price.Currency.Code,
		RequestDateTime:   time.Now().String(),
		Remark:            subscription.Remark,
		SubscriptionType:  constant.NEWSUBSCRIPTION,
		EffectiveDate:     time.Now(),
		NumberOfCycles:    int(subscription.Price.RecurringCycle),
		FrequencyInterval: subscription.Price.FrequencyInterval,
		Discount:          discountValue,
	}

	existingSubscription, ok, err := s.userSubscriptionPersistance.CheckIfCustomerHaveActiveSubscription(ctx,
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

	result, err := s.enatBankPlatform.CreateMandate(ctx, param)
	if err != nil {
		if _, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:           subscriptionMethod.ID,
				Status:       constant.StatusFailed,
				ReasonFailed: err.Error(),
			}); err != nil {
			return nil, err
		}

		if _, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
			ID:     subscription.ID,
			Status: constant.StatusPending,
		}); err != nil {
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
	discountValue decimal.Decimal,
) (interface{}, error) {

	//Create mandate
	mandate, err := s.userSubscriptionPersistance.CreateUserMandate(ctx, subscriptionMethod.ID)
	if err != nil {
		return nil, err
	}
	s.logger.Info(ctx, "consider DiscountValue", zap.String("discount_value", discountValue.String()))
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
	})
	if err != nil {
		if _, err := s.userSubscriptionPersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
			ID:     mandate.ID,
			Status: constant.StatusFailed,
		}); err != nil {
			return nil, err
		}

		if _, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:           subscriptionMethod.ID,
				Status:       constant.StatusFailed,
				ReasonFailed: err.Error(),
			}); err != nil {
			return nil, err
		}

		if _, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
			ID:     subscription.ID,
			Status: constant.StatusPending,
		}); err != nil {
			return nil, err
		}

		return nil, err
	}

	return cm.Body, nil
}
