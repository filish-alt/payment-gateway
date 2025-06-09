package usersubscription

import (
	"context"
	"fmt"
	"math"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform/httpclient"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

// RetryConfig defines the parameters for the retry mechanism
type RetryConfig struct {
	BaseDelay   time.Duration
	MaxDelay    time.Duration
	MaxAttempts int32
}

// Constants for retry mechanism and timeouts
const (
	baseRetryDelay   = 1 * time.Hour
	maxRetryDelay    = 24 * time.Hour
	maxRetryAttempts = 10
)

// Default retry configuration
var defaultRetryConfig = RetryConfig{
	BaseDelay:   baseRetryDelay,
	MaxDelay:    maxRetryDelay,
	MaxAttempts: maxRetryAttempts,
}

// Valid subscription status transitions
var validStatusTransitions = map[constant.Status][]constant.Status{
	constant.StatusActive:     {constant.StatusPassDue, constant.StatusCancelling},
	constant.StatusPassDue:    {constant.StatusActive, constant.StatusFailed, constant.StatusCancelling},
	constant.StatusFailed:     {constant.StatusActive, constant.StatusPassDue, constant.StatusCancelling},
	constant.StatusCancelling: {constant.StatusCancelled},
	constant.StatusCancelled:  {},                                                                     // Terminal state
	constant.StatusExpired:    {constant.StatusActive, constant.StatusPassDue, constant.StatusFailed}, // Terminal state
	constant.StatusPending:    {constant.StatusActive, constant.StatusFailed},                         // Initial state
}

// calculateNextRetryTime implements exponential backoff for failed payment attempts
func calculateNextRetryTime(failedAttempts int32, config RetryConfig) time.Time {
	// Calculate exponential backoff delay: baseDelay * 2^attempts
	retryDelay := config.BaseDelay * time.Duration(math.Pow(2, float64(failedAttempts)))

	// Cap at maximum delay
	if retryDelay > config.MaxDelay {
		retryDelay = config.MaxDelay
	}

	return time.Now().Add(retryDelay)
}

// InitiateRecurringPayment processes all active subscriptions and attempts to collect payments
// It handles retries, status updates, and payment provider interactions
func (s *userSubscription) InitiateRecurringPayment(ctx context.Context) {
	// Create a parent context that can be used for all operations
	parentCtx, cancel := context.WithCancel(ctx)
	defer cancel() // Ensure all resources are cleaned up when function exits

	s.logger.Info(parentCtx, "Starting recurring payment processing")

	userSubscriptions, err := s.userSubscriptionPersistence.GetActiveUserSubscriptions(parentCtx)
	if err != nil {
		s.logger.Error(parentCtx, "Failed to retrieve active subscriptions", zap.Error(err))
		return
	}

	s.logger.Info(parentCtx, "Retrieved active subscriptions for processing",
		zap.Int("subscription_count", len(userSubscriptions)))

	for i := range userSubscriptions {
		subscription := userSubscriptions[i]
		subLogger := s.logger.With(
			zap.String("subscription_id", subscription.ID.String()),
			zap.String("customer_id", subscription.Customer.ID.String()),
			zap.String("merchant_id", subscription.Customer.MerchantID.String()))

		// Process each subscription in a separate function to improve error isolation
		if err := s.processSubscription(ctx, subscription, subLogger); err != nil {
			subLogger.Error(ctx, "Error processing subscription", zap.Error(err))
		}

	}
}

// processSubscription handles the processing logic for a single subscription
// Returns an error if processing fails completely, but handles many errors internally
func (s *userSubscription) processSubscription(
	ctx context.Context,
	subscription dto.UserSubscription,
	logger logit.Logger) error {
	// Check grace period and update status if needed
	currentGracePeriodInterval := time.Since(subscription.NextPaymentExpected).Hours()
	expectedGracePeriodInterval, err := utils.ParseMixedDuration(subscription.Price.GracePeriod)
	if err != nil {
		logger.Error(ctx, "Failed to parse grace period", zap.Error(err),
			zap.String("grace_period", subscription.Price.GracePeriod))
		return err
	}

	if currentGracePeriodInterval > expectedGracePeriodInterval.Hours() &&
		subscription.Status == constant.StatusActive {
		logger.Info(ctx, "Subscription past grace period, marking as past due",
			zap.Float64("current_interval_hours", currentGracePeriodInterval),
			zap.Float64("expected_interval_hours", expectedGracePeriodInterval.Hours()))

		if err := s.handleSubscriptionStatusAndWebhook(ctx, subscription, constant.StatusPassDue); err != nil {
			logger.Error(ctx, "Failed to update subscription to past due", zap.Error(err))
		}
	}

	// Get active payment method for this subscription
	userSubscriptionPaymentMethod, err := s.userSubscriptionPersistence.GetUserSubscriptionMethodByUserSubIDandStatus(ctx,
		dto.GetusersubscriptionMethodsParams{
			UserSubscriptionID: subscription.ID,
			Status:             constant.StatusActive,
		})
	if err != nil {
		return err
	}

	logger = logger.With(zap.String("payment_method_id", userSubscriptionPaymentMethod.ID.String()))

	// Skip this payment attempt if we're still in the backoff period
	if !userSubscriptionPaymentMethod.NextRetryAt.IsZero() &&
		time.Now().Before(userSubscriptionPaymentMethod.NextRetryAt) {
		logger.Info(ctx, "Skipping payment attempt due to retry backoff",
			zap.Time("next_retry", userSubscriptionPaymentMethod.NextRetryAt),
			zap.Int32("failed_attempts", userSubscriptionPaymentMethod.FailedAttempts))
		return nil
	}

	// Check for max retries - handle this case separately from normal processing
	if userSubscriptionPaymentMethod.FailedAttempts >= defaultRetryConfig.MaxAttempts {
		logger.Warn(ctx, "Maximum retry attempts exceeded, marking subscription as past due",
			zap.Int32("failed_attempts", userSubscriptionPaymentMethod.FailedAttempts),
			zap.String("failure_reason", userSubscriptionPaymentMethod.FailureReason))

		if err := s.handleSubscriptionStatusAndWebhook(ctx, subscription, constant.StatusPassDue); err != nil {
			return err
		}
		return nil
	}

	// Get payment method details
	paymentMethod, err := s.paymentMethodPersistence.GetPaymentMethodByID(
		ctx, userSubscriptionPaymentMethod.PaymentMethodID)
	if err != nil {
		return err
	}

	logger = logger.With(zap.String("payment_provider", string(paymentMethod.Name)))

	// Check if payment initiation is required
	if paymentMethod.RequirePaymentInitiation != constant.StatusBoolYes {
		logger.Info(ctx, "Payment method does not require payment initiation, skipping")
		return nil
	}

	// Get product details
	product, err := s.productPersistence.GetProductByID(ctx, subscription.Price.ProductID,
		subscription.Customer.MerchantID)
	if err != nil {
		return err
	}

	// Get config and merchant details
	config, err := s.config.GetConfig(ctx)
	if err != nil {
		return err
	}

	merchant, err := s.merchantPersistence.GetMerchantByID(ctx, product.MerchantID)
	if err != nil {
		return err
	}

	// Calculate service fee and surcharge
	serviceFee := config.ServiceFee
	if !merchant.ServiceFee.IsZero() {
		serviceFee = merchant.ServiceFee
	}

	surCharge := decimal.Zero
	if subscription.Price.SurchargeMerchant == constant.StatusBoolNO {
		surCharge = subscription.Price.Amount.Mul(serviceFee.Div(decimal.NewFromInt(100)))
	}

	// Get provider configuration
	providerConfig, providerCut, isCustom, err := s.getProviderConfig(ctx,
		paymentMethod.Name,
		paymentMethod.ID,
		subscription.Customer.MerchantID)
	if err != nil {
		logger.Error(ctx, "Failed to get provider config",
			zap.Error(err),
			zap.String("payment_provider", string(paymentMethod.Name)))

		return err
	}
	logger = logger.With(zap.Bool("is_custom_config", isCustom))

	// Get wallet information
	wallet, err := s.wallet.GetPrimaryWalletByMerchantID(ctx, subscription.Customer.MerchantID)
	if err != nil {
		logger.Error(ctx, "Failed to get primary wallet", zap.Error(err))

		// Update retry info and continue with other subscriptions
		if err := s.updateRetryMechanismAfterFailure(ctx, userSubscriptionPaymentMethod.FailedAttempts,
			userSubscriptionPaymentMethod.ID, err.Error()); err != nil {
			logger.Error(ctx, "Failed to update retry mechanism after wallet error", zap.Error(err))
		}

		return err
	}

	switch c := providerConfig.(type) {
	case *state.TLConfig:

		if err := s.checkServiceHealth(ctx, c.DDMUrl.DDMURL); err != nil {
			return err
		}

		paymentIntent, err := s.initiatePayment(ctx,
			subscription,
			surCharge,
			userSubscriptionPaymentMethod,
			product,
			config,
			wallet,
			providerCut,
		)
		if err != nil {
			return err
		}

		s.InitiateRecurringPaymentsWithTeleBirr(ctx,
			*paymentIntent,
			subscription,
			c,
		)
	case *state.EtSwitchConfig:
		if err := s.checkServiceHealth(ctx, c.BaseURL); err != nil {
			return err
		}

		paymentIntent, err := s.initiatePayment(ctx,
			subscription,
			surCharge,
			userSubscriptionPaymentMethod,
			product,
			config,
			wallet,
			providerCut,
		)
		if err != nil {
			return err
		}

		s.InitiateRecurringPaymentsWithETSwitch(ctx, *paymentIntent, c, isCustom)
	case *state.AirtimeConfig:
		if err := s.checkServiceHealth(ctx, c.SDPChargeURL); err != nil {
			return err
		}

		paymentIntent, err := s.initiatePayment(ctx,
			subscription,
			surCharge,
			userSubscriptionPaymentMethod,
			product,
			config,
			wallet,
			providerCut,
		)
		if err != nil {
			return err
		}

		s.InitiateRecurringPaymentsWithAirtime(ctx, subscription,
			*paymentIntent, c, isCustom)
	default:
		errMsg := fmt.Sprintf("Unsupported payment provider: %s", paymentMethod.Name)
		logger.Error(ctx, errMsg)

		// Update retry info and continue with other subscriptions
		if err := s.updateRetryMechanismAfterFailure(ctx, userSubscriptionPaymentMethod.FailedAttempts,
			userSubscriptionPaymentMethod.ID, errMsg); err != nil {
			logger.Error(ctx, "Failed to update retry mechanism after unsupported provider error", zap.Error(err))
		}

		return errors.ErrBadRequest.New(errMsg)
	}

	return nil
}

func (s *userSubscription) checkServiceHealth(ctx context.Context, host string) error {
	if err := s.httpClient.CheckHealth(ctx, host); err != nil {
		if cbErr, ok := err.(*httpclient.CircuitBreakerError); ok {
			s.logger.Error(ctx, "Service unavailable",
				zap.String("host", host),
				zap.String("state", cbErr.State))
			return errors.ErrServiceUnavailable.New("payment service is temporarily unavailable")
		}

		err := errors.ErrBadRequest.New("invalid error type")
		s.logger.Error(ctx, "invalid error type",
			zap.String("host", host),
			zap.Error(err))
		return err
	}
	return nil
}

func (s *userSubscription) initiatePayment(ctx context.Context,
	subscription dto.UserSubscription,
	surCharge decimal.Decimal,
	userSubscriptionPaymentMethod *dto.UserSubscriptionPaymentMethod,
	product *dto.Product,
	config *dto.Config,
	wallet *dto.Wallet,
	providerCut decimal.Decimal,
) (*dto.PaymentIntent, error) {
	// Create payment intent
	return s.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ThirdPartyPaymentID:      subscription.ThirdPartyID,
		UserSubscriptionMethodID: userSubscriptionPaymentMethod.ID,
		PaymentType:              constant.PaymentTypeRecurring,
		Amount:                   subscription.Price.Amount.Add(surCharge),
		CurrencyID:               subscription.Price.CurrencyID,
		CallBackURL:              subscription.CallBackURL,
		ReturnURL:                subscription.ReturnURL,
		BranchID:                 product.BranchID,
		CustomerID:               subscription.Customer.ID,
		SplitBill:                constant.StatusBoolNO,
		Status:                   constant.StatusProcessing,
		Extra:                    subscription.Extra,
		MerchantID:               product.MerchantID,
		ConfigVersion:            config.Version,
		ProviderCut:              providerCut,
		Description:              subscription.Price.Description,
		WalletID:                 wallet.ID,
	})
}

// updateRetryMechanismAfterFailure updates retry information and payment method status after a failure
func (s *userSubscription) updateRetryMechanismAfterFailure(
	ctx context.Context,
	currentFailedAttempts int32,
	paymentMethodID uuid.UUID,
	errorMessage string,
) error {
	// Calculate next retry time based on attempts (current + 1)
	failedAttempts := currentFailedAttempts + 1
	nextRetryAt := calculateNextRetryTime(failedAttempts, s.retryConfig)

	// Update payment method with retry information
	now := time.Now()
	_, err := s.userSubscriptionPersistence.UpdateUserSubscriptionPaymentMethod(
		ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:             paymentMethodID,
			FailedAttempts: &failedAttempts,
			LastFailedAt:   &now,
			NextRetryAt:    &nextRetryAt,
			FailureReason:  &errorMessage,
		})

	return err
}

// handleSubscriptionStatusAndWebhook updates subscription status and triggers webhook
// Returns error if the operation fails
func (s *userSubscription) handleSubscriptionStatusAndWebhook(
	ctx context.Context,
	subscription dto.UserSubscription,
	status constant.Status,
) error {
	// Validate status transition
	if !s.isValidStatusTransition(ctx, subscription, status) {
		return errors.ErrBadRequest.New(fmt.Sprintf("invalid status transition to %s", status))
	}

	// Update subscription status
	us, err := s.userSubscriptionPersistence.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:     subscription.ID,
		Status: status,
	})
	if err != nil {
		return fmt.Errorf("failed to update subscription status: %w", err)
	}

	// Trigger webhook notification
	cbs := s.TranslateSubscriptionStatus(us)
	return s.HandleCancelCallback(ctx, dto.CreateCallbackParams{
		URL:                us.CallBackURL,
		Method:             constant.MethodPost,
		PaymentType:        constant.PaymentTypeCancel,
		Status:             constant.StatusProcessing,
		CallBackAction:     cbs.Type,
		Source:             cbs.Source,
		MerchantID:         us.Customer.MerchantID,
		UserSubscriptionID: us.ID,
		Locked:             constant.StatusBoolYes,
	})
}

// isValidStatusTransition checks if a status transition is valid
func (s *userSubscription) isValidStatusTransition(
	ctx context.Context,
	subscription dto.UserSubscription,
	newStatus constant.Status) bool {

	// Check if the transition is valid
	validTransitions, exists := validStatusTransitions[subscription.Status]
	if !exists {
		return false
	}

	// If current and new status are the same, it's a valid "transition" (no-op)
	if subscription.Status == newStatus {
		return true
	}

	// Check if new status is in valid transitions
	for _, validStatus := range validTransitions {
		if validStatus == newStatus {
			return true
		}
	}

	s.logger.Warn(ctx, "Invalid status transition attempted",
		zap.String("current_status", string(subscription.Status)),
		zap.String("target_status", string(newStatus)),
		zap.Strings("valid_transitions", s.statusesToStrings(validTransitions)))

	return false
}

// statusesToStrings converts a slice of Status to a slice of strings
func (s *userSubscription) statusesToStrings(statuses []constant.Status) []string {
	result := make([]string, len(statuses))
	for i, status := range statuses {
		result[i] = string(status)
	}
	return result
}

func (s *userSubscription) CancelUserSubscriptionWithStatusCancelling(ctx context.Context) {
	userSubscriptions, err := s.userSubscriptionPersistence.GetCancellingUserSubscriptions(ctx)
	if err != nil {
		s.logger.Error(ctx, "Cancellation cron Not proceeding")
		return
	}

	for i := range userSubscriptions {
		subscription := userSubscriptions[i]

		promise.ExecuteRoutine(ctx, promise.Routine{
			Name: subscription.ID.String(),
			Operation: func(ctx context.Context, log logit.Logger) {
				_, err := s.CancelUserSubscriptionByID(ctx, subscription, dto.FeedBack{
					Feedback: "Subscription cancellation for user subscriptions with status cancelling",
					Reason:   "Cancelled user subscription on product, price, and merchant deletion",
				})
				if err != nil {
					log.Error(ctx,
						"error cancelling user subscription",
						zap.Error(err),
						zap.String("user-subscription-id", subscription.ID.String()),
					)
				}
			},
			OnCancelled: func(ctx context.Context, log logit.Logger) {
				log.Error(ctx, "cancel operation failed", zap.String("subscription-id", subscription.ID.String()))
			},
		}, s.logger)
	}
}
func (s *userSubscription) InitiateRecurringCancellSubscription(ctx context.Context) {
	uscancell, err := s.userSubscriptionPersistence.GetUserSubscriptionsToBeCancelled(ctx)
	if err != nil {
		s.logger.Error(ctx, "Recurring Payment to cancel Not proceeding")
		return
	}
	for _, subscription := range uscancell {
		if err := s.handleSubscriptionStatusAndWebhook(ctx, subscription, constant.StatusCancelled); err != nil {
			s.logger.Error(ctx, "Failed to update subscription to past due", zap.Error(err))
		}
	}
}
func (s *userSubscription) ExpireSubscription(ctx context.Context) {
	err := s.userSubscriptionPersistence.ExpireSubscription(
		ctx,
		s.cleanUp.ExpiredSubscriptions.UpperLimit,
		s.cleanUp.ExpiredSubscriptions.LowerLimit)
	if err != nil {
		s.logger.Error(ctx, "expiring subscription failed", zap.Error(err))
		return
	}
}

func (s *userSubscription) CleanUpExpiredMandates(ctx context.Context) {
	mandates, err := s.userSubscriptionPersistence.GetExpiredMandates(ctx)
	if err != nil {
		s.logger.Error(ctx, "cleaning up expired mandates failed", zap.Error(err))
		return
	}

	for _, m := range mandates {
		paymentMethod, err := s.paymentMethodPersistence.GetPaymentMethodByID(ctx,
			m.UserSubscriptionPaymentMethod.PaymentMethodID)
		if err != nil {
			continue
		}

		if m.UserSubscriptionStatus != constant.StatusExpired ||
			m.UserSubscriptionPaymentMethod.Status != constant.StatusFailed {
			s.logger.Error(ctx, "subscription or payment method status not valid for mandate cancellation",
				zap.String("mandate-id", m.ID.String()),
				zap.String("user-subscription-status", string(m.UserSubscriptionStatus)),
				zap.String("payment-method-status", string(m.UserSubscriptionPaymentMethod.Status)),
			)
			continue
		}

		if err := s.cancelMandate(ctx,
			paymentMethod.Name,
			paymentMethod.ID,
			m.UserSubscriptionPaymentMethod.ID,
			m.Customer.MerchantID,
			m.Customer.PhoneNumber); err != nil {
			s.logger.Error(ctx, "cancelling mandate failed",
				zap.Error(err),
				zap.String("mandate-id", m.ID.String()),
				zap.String("payment-method-id", m.UserSubscriptionPaymentMethod.PaymentMethodID.String()),
			)
			continue
		}
	}
}

func (s *userSubscription) cancelMandate(ctx context.Context,
	paymentProviderName constant.PaymentProvider,
	paymentProviderID,
	uspmID,
	merchantID uuid.UUID,
	phoneNumber string) (err error) {

	config, _, _, err := s.getProviderConfig(ctx, paymentProviderName, paymentProviderID, merchantID)
	if err != nil {
		s.logger.Error(ctx, "failed to get provider config for mandate cancellation",
			zap.Error(err),
			zap.String("payment-provider", string(paymentProviderName)),
			zap.String("uspm-id", uspmID.String()))
		return err
	}

	var providerErr error
	switch c := config.(type) {
	case *state.TLConfig:
		providerErr = s.telebirrCancelUserSubscription(ctx, &dto.UserSubscriptionPaymentMethod{
			ID: uspmID,
		}, dto.UserSubscription{
			Customer: dto.Customer{
				PhoneNumber: phoneNumber,
				MerchantID:  merchantID,
			},
		}, c)
	case *state.EnatBankConfig:
		providerErr = s.enatBankCancelUserSubscription(ctx, &dto.UserSubscriptionPaymentMethod{
			ID: uspmID,
		}, dto.UserSubscription{
			Customer: dto.Customer{
				PhoneNumber: phoneNumber,
				MerchantID:  merchantID,
			},
		}, dto.FeedBack{Feedback: "subscription expired", Reason: "expired"}, c)
	case *state.EtSwitchConfig:
		providerErr = s.etSwitchCancelUserSubscription(ctx, &dto.UserSubscriptionPaymentMethod{
			ID: uspmID,
		}, c)
	default:
		s.logger.Error(ctx, "unsupported provider for mandate cancellation",
			zap.String("payment-provider", string(paymentProviderName)),
			zap.String("uspm-id", uspmID.String()))
		return errors.ErrBadRequest.New("unsupported payment provider for mandate cancellation")
	}

	if providerErr != nil {
		s.logger.Error(ctx, "failed to cancel mandate with provider",
			zap.Error(providerErr),
			zap.String("payment-provider", string(paymentProviderName)),
			zap.String("uspm-id", uspmID.String()))
		return providerErr
	}

	return nil
}

func (s *userSubscription) getProviderConfig(ctx context.Context,
	paymentProviderName constant.PaymentProvider,
	paymentProviderID,
	merchantID uuid.UUID) (any, decimal.Decimal, bool, error) {

	paymentProviderConfig,
		customConfigExists,
		err := s.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        merchantID,
		PaymentMethodID:   paymentProviderID,
		PaymentMethodName: paymentProviderName,
	})
	if err != nil {
		return nil, decimal.Zero, false, err
	}

	if customConfigExists {
		conf, cut, err := s.handleCustomProviderConfig(paymentProviderConfig, paymentProviderName)
		return conf, cut, true, err
	}

	conf, cut, err := s.handleDefaultProviderConfig(paymentProviderName)
	return conf, cut, false, err
}

func (s *userSubscription) handleDefaultProviderConfig(
	providerName constant.PaymentProvider,
) (any, decimal.Decimal, error) {
	switch providerName {
	case constant.Telebirr:
		return &s.teleBirrConfig, decimal.NewFromInt(s.teleBirrConfig.RecurringCut), nil
	case constant.EtSwitch:
		return &s.etSwitchConfig, decimal.NewFromInt(s.etSwitchConfig.RecurringCut), nil
	case constant.Airtime:
		return &s.airtimeConfig, decimal.NewFromInt(s.airtimeConfig.RecurringCut), nil
	default:
		return nil, decimal.Zero, errors.ErrInternalServerError.New("unsupported provider")
	}
}

func (s *userSubscription) handleCustomProviderConfig(
	config *dto.PaymentProviderConfig,
	providerName constant.PaymentProvider) (any, decimal.Decimal, error) {
	var providerCut decimal.Decimal
	var providerConfig any

	switch providerName {
	case constant.Telebirr:
		if c, ok := config.Config.(*state.TLConfig); ok {
			providerConfig = c
			providerCut = decimal.NewFromInt(c.RecurringCut)
		}
	case constant.EtSwitch:
		if c, ok := config.Config.(*state.EtSwitchConfig); ok {
			providerConfig = c
			providerCut = decimal.NewFromInt(c.RecurringCut)
		}
	case constant.Airtime:
		if c, ok := config.Config.(*state.AirtimeConfig); ok {
			providerConfig = c
			providerCut = decimal.NewFromInt(c.RecurringCut)
		}
	// Handle all other possible providers - graceful fallback
	default:
		return nil,
			decimal.Zero,
			errors.ErrInternalServerError.New("unsupported provider for custom config " + string(providerName))
	}

	if providerConfig == nil {
		return nil,
			decimal.Zero,
			errors.ErrAccountingClientError.New("provider config is nil for " + string(providerName))
	}
	return providerConfig, providerCut, nil
}
