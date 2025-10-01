package usersubscription

import (
	"context"
	"encoding/json"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/platform/utils"
	"strings"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/nexus.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/dongri/phonenumber"
	"github.com/google/uuid"
	"github.com/joomcode/errorx"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (s *userSubscription) CreateUserSubscription(ctx context.Context,
	param dto.CreateUserSubscription) (*dto.UserSubscription, error) {
	merchant, ok := ctx.Value("x-merchant").(dto.Merchant)
	if !ok {
		err := errors.ErrInternalServerError.New("unable to parse merchant")

		s.logger.Error(ctx, "unable to parse merchant")

		return nil, err
	}

	pm, _, err := s.paymentMethodPersistence.GetAllPaymentMethods(ctx, pagewave.FilterParams{})
	if err != nil {
		return nil, err
	}

	if err := param.Validate(pm); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		s.logger.Error(ctx,
			"Invalid Input", zap.Any("Create User Subscription", "Validation"), zap.Error(err))

		return nil, err
	}

	//check it the price exist and its status
	price, err := s.pricePersistence.GetPriceByID(ctx, dto.GetPriceParams{
		ID:         param.PriceID,
		MerchantID: merchant.ID,
	})
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to get price")
		s.logger.Error(ctx, "unable to get price", zap.Error(err))

		return nil, err
	}

	if price.Status != constant.StatusActive {
		err = errors.ErrBadRequest.Wrap(err, "the selected subscription plan is not active")
		s.logger.Error(ctx,
			"the selected subscription plan is not active", zap.Error(err))

		return nil, err
	}

	if price.ServiceID != "" {
		err = errors.ErrBadRequest.Wrap(err,
			"the plan selected is airtime plan, use message app to subscribe")
		s.logger.Error(ctx,
			"the plan selected is airtime plan, use message app to subscribe",
			zap.Error(err))

		return nil, err
	}

	param.Customer.MerchantID = merchant.ID

	if param.CallBackURL == "" {
		param.CallBackURL = merchant.CallbackURL
	}

	if param.ReturnURL == "" {
		param.ReturnURL = merchant.ReturnURL
	}

	//check if the customer exist this function make update or insert
	param.Customer.PhoneNumber = phonenumber.Parse(param.Customer.PhoneNumber, "ET")

	customer, err := s.customerPersistence.CreateCustomer(ctx, param.Customer)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to create customer")
		s.logger.Error(ctx,
			"unable to create customer", zap.Error(err))

		return nil, err
	}
	//check if there is existing subscripition
	exisrtst, err := s.userSubscriptionPersistence.CheckIfCustomerHaveInProcessSubscriptions(ctx, customer.ID)
	if err != nil {
		return nil, err
	}

	if exisrtst {
		err := errors.ErrBadRequest.New("you have subscription in progres")
		s.logger.Error(ctx, "userSubscription is on process",
			zap.Any("customer-id", customer.ID), zap.Error(err))

		return nil, err
	}

	param.Customer.ID = customer.ID

	sub, err := s.userSubscriptionPersistence.CreateUserSubscription(ctx, param)
	if err != nil {
		return nil, err
	}

	sub.TopayURL = fmt.Sprintf(s.topayURL, sub.ID.String())

	return sub, nil
}

func (s *userSubscription) GetUserSubscription(ctx context.Context, id string) (*dto.UserSubscriptionResponse, error) {
	userSubsID, err := uuid.Parse(id)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user-subscription-id")
		s.logger.Error(ctx, "invalid user-subscription-id", zap.Error(err))

		return nil, err
	}

	us, err := s.userSubscriptionPersistence.GetUserSubscriptionDetailByID(ctx, userSubsID)
	if err != nil {
		return nil, err
	}

	pm, _, err := s.paymentMethodPersistence.GetAllPaymentMethods(ctx, pagewave.FilterParams{})
	if err != nil {
		return nil, err
	}

	automaticDiscount, err := s.ValidateAutomaticSubscriptionDiscount(ctx, *us)
	if err != nil {
		return nil, err
	}

	return &dto.UserSubscriptionResponse{
		UserSubscriptionDetail: *us,
		AllowedPaymentMethod:   AllowedPayemntMethods(pm, *us),
		AutomaticDiscount:      *automaticDiscount,
	}, nil
}

func (s *userSubscription) handleUserDomain(ctx context.Context, param *pagewave.PgnFltQueryParams) error {
	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user sso id not found")
		s.logger.Error(ctx, "user sso id not found", zap.Error(err))

		return err
	}

	parsedPhone := phonenumber.Parse(user.Phone, "ET")
	if param.Filter != "" {
		param.Filter = pagewave.AddFilter(param.Filter, "customer_phone_number", "=", `"`+parsedPhone+`"`)
	} else {
		param.Filter = pagewave.CreateFilter("customer_phone_number", "=", parsedPhone)
	}

	return nil
}

func (s *userSubscription) GetListOfUserSubscriptions(ctx context.Context,
	param pagewave.PgnFltQueryParams, strDomain string) ([]dto.UserSubscriptionList, *response.MetaData, error) {
	if constant.Domain(strDomain) == constant.User {
		if err := s.handleUserDomain(ctx, &param); err != nil {
			return nil, nil, err
		}
	}

	params := []pagewave.FieldType{
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
				string(constant.StatusProcessing),
				string(constant.StatusCanceled),
				string(constant.StatusPassDue),
			},
			DBName: "us.status",
		},
		{
			Name: "uspm_status",
			Type: pagewave.Enum,
			Values: []string{string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
				string(constant.StatusProcessing),
				string(constant.StatusCanceled),
			},
			DBName: "uspm.status",
		},
		{
			Name:   "cancelled_at",
			Type:   pagewave.Date,
			DBName: "us.cancelled_at",
		},
		{
			Name:   "third_party_id",
			Type:   pagewave.String,
			DBName: "us.third_party_id",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "us.created_at",
		},
		{
			Name: "price_status",
			Type: pagewave.Enum,
			Values: []string{string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "pr.status",
		},
		{
			Name:   "amount",
			Type:   pagewave.Number,
			DBName: "pr.amount",
		},

		{
			Name:   "frequency_interval",
			Type:   pagewave.Number,
			DBName: "pr.frequency_interval",
		},
		{
			Name: "frequency",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.FrequencyMonthly),
				string(constant.FrequencyDaily),
				string(constant.FrequencyYearly),
				string(constant.FrequencyWeekly)},
			DBName: "pr.frequency",
		},
		{
			Name:   "recurring_cycle",
			Type:   pagewave.Number,
			DBName: "pr.recurring_cycle",
		},

		{
			Name:   "price_updated_at",
			Type:   pagewave.Date,
			DBName: "pr.updated_at",
		},
		{
			Name:   "currency_name",
			Type:   pagewave.String,
			DBName: "cu.name",
		},
		{
			Name:   "currency_code",
			Type:   pagewave.String,
			DBName: "cu.code",
		},
		{
			Name:   "currency_created_at",
			Type:   pagewave.Date,
			DBName: "cu.created_at",
		},
		{
			Name: "currency_status",
			Type: pagewave.Enum,
			Values: []string{string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "cu.status",
		},
		{
			Name:   "currency_updated_at",
			Type:   pagewave.Date,
			DBName: "cu.updated_at",
		},
		{
			Name:   "price_created_at",
			Type:   pagewave.Date,
			DBName: "pr.created_at",
		},
		{
			Name:   "price_updated_at",
			Type:   pagewave.Date,
			DBName: "pr.updated_at",
		},

		{
			Name:   "merchant_name",
			Type:   pagewave.String,
			DBName: "m.name",
		},
		{
			Name: "merchant_status",
			Type: pagewave.Enum,
			Values: []string{string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "m.status",
		},
		{
			Name:   "merchant_email",
			Type:   pagewave.String,
			DBName: "m.email",
		},
		{
			Name:   "merchant_address",
			Type:   pagewave.String,
			DBName: "m.address",
		},
		{
			Name:   "merchant_name",
			Type:   pagewave.String,
			DBName: "m.merchant_name",
		},
		{
			Name:   "business_name",
			Type:   pagewave.String,
			DBName: "m.name",
		},
		{
			Name:   "customer_full_name",
			Type:   pagewave.String,
			DBName: "c.full_name",
		},
		{
			Name:   "customer_phone_number",
			Type:   pagewave.String,
			DBName: "c.phone_number",
		},
		{
			Name: "customer_status",
			Type: pagewave.Enum,
			Values: []string{string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "c.status",
		},
		{
			Name:   "payment_method_id",
			Type:   pagewave.String,
			DBName: "pm.id",
		},
		{
			Name:   "payment_method_name",
			Type:   pagewave.String,
			DBName: "pm.name",
		},
		{
			Name:   "payment_method_label",
			Type:   pagewave.String,
			DBName: "pm.label",
		},
		{
			Name:   "payment_method_require_payment_initiation",
			Type:   pagewave.String,
			DBName: "pm.require_payment_initiation",
		},
		{
			Name:   "merchant_id",
			Type:   pagewave.String,
			DBName: "m.id",
		},
	}

	filter, err := param.ToFilterParams(params, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 10,
	})
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
		s.logger.Error(ctx, "invalid filed provided for filter param", zap.Error(err))

		return nil, nil, err
	}

	return s.userSubscriptionPersistence.GetListOfUserSubscriptions(ctx, filter)
}
func (s *userSubscription) ConfirmUserSubscriptionPaymentCallBack(
	ctx context.Context,
	sc dto.SubscriptionPaymentConfirmation,
	providerConfig any,
	custom bool) (*dto.PaymentIntent, error) {
	// Get user subscription
	us, err := s.userSubscriptionPersistence.GetUserSubscriptionsByMethodID(ctx,
		sc.Payment.UserSubscriptionMethodID)
	if err != nil {
		return nil, err
	}

	uspm, err := s.userSubscriptionPersistence.
		GetUserSubscriptionPaymentMethodByID(ctx, sc.Payment.UserSubscriptionMethodID)
	if err != nil {
		return nil, err
	}

	pm, err := s.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, sc.PaymentMethodName)
	if err != nil {
		return &sc.Payment, err
	}

	//check if transaction already exist
	exist, err := s.paymentIntent.CheckTransactionExists(ctx, sc.UniqueRefNo, pm.ID)
	if err != nil {
		return nil, err
	}

	if exist {
		err := errors.ErrBadRequest.New("transaction already exist by the given bill reference number")
		s.logger.Error(ctx,
			"transaction already exist",
			zap.Error(err),
			zap.String("user_subscription_id", us.ID.String()),
			zap.String("user_subscription_payment_method_id", uspm.ID.String()),

			zap.String("bill_ref_no", sc.UniqueRefNo),
		)

		return nil, err
	}

	// failure payment path
	if sc.PaymentSucceeded != constant.StatusBoolYes { //nolint:nestif
		p, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:           sc.Payment.ID,
			Status:       constant.StatusFailed,
			ReasonFailed: sc.ReasonFailed,
		})
		if err != nil {
			return nil, err
		}

		if uspm.TotalCyclesPaid == 0 {
			if err = s.RevertUserSubscriptionStatus(ctx,
				sc.Payment.UserSubscriptionMethodID,
				*us, sc.ReasonFailed,
				sc.PaymentMethodName,
				uspm.PaymentMethodID,
				us.Customer.MerchantID,
				us.Customer.PhoneNumber,
			); err != nil {
				return nil, err
			}
		}

		if pm.RequirePaymentInitiation == constant.StatusBoolYes {
			if err := s.updateRetryMechanismAfterFailure(ctx, uspm.FailedAttempts, uspm.ID, sc.ReasonFailed); err != nil {
				return nil, err
			}
		}

		// Todo: send failed callback
		return p, nil
	}

	// check if the customer have active subscription with the same productID
	existingSubscription, ok, err := s.userSubscriptionPersistence.CheckIfCustomerHaveSubscription(ctx,
		dto.GetUserSubscriptionByCustomerIDandProductIDParams{
			CustomerID: us.Customer.ID,
			ProductID:  us.Price.ProductID,
			PriceID:    us.Price.ID,
		})
	if err != nil {
		return nil, err
	}

	if ok {
		_, err := s.CancelUserSubscriptionByID(ctx, *existingSubscription, dto.FeedBack{
			Feedback: "request a subscription modification",
			Reason:   "upgrade or downgrade user subscription",
		})
		if err != nil {
			_, err := s.userSubscriptionPersistence.UpdateUserSubscription(ctx, dto.UserSubscription{
				ID:          existingSubscription.ID,
				Status:      constant.StatusCancelling,
				CancelledAt: time.Now(),
			})
			if err != nil {
				s.logger.Error(ctx, "error updating user subscription",
					zap.Error(err), zap.String("user-subscription-id",
						existingSubscription.ID.String()))

				return nil, err
			}

			s.logger.Error(ctx,
				"cancel user subscription for upgrade or downgrade failed",
				zap.String("existing-subscription", existingSubscription.ID.String()),
			)
		}
	}

	intent, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:              sc.Payment.ID,
		Status:          constant.StatusAccountingTransactionPending,
		ProviderTransID: sc.UniqueRefNo,
		PaymentMethodID: uspm.PaymentMethodID,
		TransTime:       sc.TransTime,
	})
	if err != nil {
		return nil, err
	}

	if us.TotalCyclesPaid != 0 {
		s.cancelDuplicatedSubscriptions(ctx, *us, *uspm, providerConfig)
	}

	// Update user SubscriptionMethod to Active After first payment
	failedAttempts := int32(0)
	failureReason := ""
	nextRetryAt := time.Time{}

	if _, err := s.userSubscriptionPersistence.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:              intent.UserSubscriptionMethodID,
			Status:          constant.StatusActive,
			TotalCyclesPaid: uspm.TotalCyclesPaid + 1,
			FailedAttempts:  &failedAttempts,
			FailureReason:   &failureReason,
			NextRetryAt:     &nextRetryAt,
		}); err != nil {
		return nil, err
	}

	updateSubscriptionParam := dto.UserSubscription{
		ID:                 us.ID,
		TotalCyclesPaid:    us.TotalCyclesPaid + 1,
		Status:             constant.StatusActive,
		LastPaid:           time.Now(),
		CurrentPeriodStart: time.Now(),
		CurrentPeriodEnd: time.Now().Add(utils.CalculateDuration(
			us.Price.Frequency, us.Price.FrequencyInterval)),
	}

	updateSubscriptionParam.NextPaymentExpected = time.Now().Add(utils.CalculateDuration(
		us.Price.Frequency, us.Price.FrequencyInterval))

	if us.TotalCyclesPaid != 0 && time.Since(us.NextPaymentExpected).Hours() < 24 {
		updateSubscriptionParam.NextPaymentExpected = us.NextPaymentExpected.Add(utils.CalculateDuration(
			us.Price.Frequency, us.Price.FrequencyInterval))
	}

	product, err := s.productPersistence.GetProductByID(ctx, us.Price.ProductID, us.Customer.MerchantID)
	if err != nil {
		return nil, err
	}

	if product.UpgradePolicy == constant.UpgradePolicyAdded && ok &&
		existingSubscription.Status == constant.StatusActive {
		updateSubscriptionParam.CurrentPeriodEnd = time.Now().Add(utils.CalculateDuration(
			us.Price.Frequency, us.Price.FrequencyInterval)).
			Add(time.Until(existingSubscription.CurrentPeriodEnd))
		updateSubscriptionParam.NextPaymentExpected = time.Now().Add(utils.CalculateDuration(
			us.Price.Frequency, us.Price.FrequencyInterval)).
			Add(time.Until(existingSubscription.NextPaymentExpected))
	}

	if sc.PaymentMethodName == constant.EnatBank {
		updateSubscriptionParam.NextPaymentExpected = time.Date(
			updateSubscriptionParam.NextPaymentExpected.Year(),
			updateSubscriptionParam.NextPaymentExpected.Month(),
			updateSubscriptionParam.NextPaymentExpected.Day(),
			s.enatBankParams.CallBackNotificationHour,
			s.enatBankParams.CallBackNotificationMinute,
			updateSubscriptionParam.NextPaymentExpected.Second(),
			updateSubscriptionParam.NextPaymentExpected.Nanosecond(),
			updateSubscriptionParam.NextPaymentExpected.Location(),
		)
	}

	//Update User subscription status
	_, err = s.userSubscriptionPersistence.UpdateUserSubscription(ctx, updateSubscriptionParam)
	if err != nil {
		return nil, err
	}

	us, err = s.userSubscriptionPersistence.GetUserSubscriptionsByMethodID(ctx,
		sc.Payment.UserSubscriptionMethodID)
	if err != nil {
		return nil, err
	}

	if uspm.TotalCyclesPaid == 0 {
		err = s.WsMessage(ctx, updateSubscriptionParam)
		if err != nil {
			s.logger.Warn(ctx, "error Sending websocket message",
				zap.String("subscription-id", us.ID.String()))
		}
	}

	merchant, err := s.merchantPersistence.GetMerchantByID(ctx, product.MerchantID)
	if err != nil {
		return nil, err
	}

	config, err := s.config.GetConfigByVersion(ctx, intent.ConfigVersion)
	if err != nil {
		return nil, err
	}

	discountValue := decimal.NewFromInt(0)

	if us.DiscountID != uuid.Nil {
		discount, err := s.Discount.GetDiscountByPriceID(ctx, us.Customer.MerchantID, us.DiscountID, us.Price.ID)
		if err != nil {
			return nil, err
		}

		discountValue = discount.PlanDiscount.Amount
		if discount.DiscountType == constant.AmountTypePercentage {
			discountValue = us.Price.Amount.Mul(
				discount.PlanDiscount.Amount.Div(decimal.NewFromInt(100)))
		}
	}

	amount := intent.Amount.Sub(discountValue)

	// Calculate fee breakdown once and reuse for both ledgers and transaction details
	feeBreakdown, err := s.Compute(amount, *config, *merchant, intent.ProviderCut)
	if err != nil {
		return nil, err
	}

	var ledgers []accounting_client.Ledgers

	//Ledgers
	if !custom || sc.MerchantProviderAccount == sc.PaymentProviderAccount {
		ledgers, err = s.generateStandardLedgersWithBreakdown(ctx, amount, feeBreakdown, *merchant, sc)
	} else {
		ledgers, err = s.generateCustomLedgersWithBreakdown(ctx, amount, feeBreakdown, *merchant, sc)
	}

	if err != nil {
		return nil, err
	}

	accResp, err := s.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
		Transaction: accounting_client.Transaction{
			Type:                   accounting_client.TransactionTypeTransfer,
			ProductPaymentID:       intent.ID.String(),
			Note:                   us.Price.Description,
			PaymentReferenceNumber: sc.UniqueRefNo,
			Detail: map[string]interface{}{
				// Core identifiers
				"user_subscription_id":  us.ID,
				"payment_intent_id":     intent.ID,
				"type":                  constant.PaymentTypeRecurring,
				"detail_schema_version": "v2.0",

				// Customer information
				"customer_id":    us.Customer.ID,
				"customer_name":  us.Customer.FullName,
				"customer_phone": us.Customer.PhoneNumber,
				"customer_email": us.Customer.Email,

				// Merchant information
				"merchant_id":            merchant.ID,
				"merchant_name":          merchant.Name,
				"merchant_business_name": merchant.MerchantName,
				"merchant_phone":         merchant.PhoneNumber,
				"merchant_email":         merchant.Email,
				"merchant_logo":          merchant.Logo,

				// Subscription details
				"subscription_start_date":     us.CreatedAt,
				"current_period_start":        us.CurrentPeriodStart,
				"current_period_end":          us.CurrentPeriodEnd,
				"next_payment_expected":       us.NextPaymentExpected,
				"billing_cycle":               us.TotalCyclesPaid,
				"subscription_payment_method": uspm.ID,
				"cycles_paid":                 uspm.TotalCyclesPaid,

				// Product/Price information
				"product_id":        us.Price.ProductID,
				"price_id":          us.Price.ID,
				"price_name":        us.Price.Name,
				"price_description": us.Price.Description,
				"billing_frequency": us.Price.Frequency,
				"billing_interval":  us.Price.FrequencyInterval,

				// Financial details
				"amount":         intent.Amount.String(),
				"currency":       constant.ETB,
				"discount_value": discountValue.String(),
				"discount_id":    us.DiscountID,
				"net_amount":     feeBreakdown.NetToMerchant.String(),
				"vat_amount":     feeBreakdown.Vat.String(),
				"service_fee":    feeBreakdown.ServiceFee.String(),
				"provider_cut":   feeBreakdown.ProviderCut.String(),

				// Transaction metadata
				"created_at":       intent.CreatedAt,
				"updated_at":       intent.UpdatedAt,
				"transaction_time": intent.TransTime,

				// Transaction context
				"description":    intent.Description,
				"channel":        intent.Channel,
				"bill_ref_no":    sc.UniqueRefNo,
				"config_version": intent.ConfigVersion,

				"payment_method_id":    pm.ID,
				"payment_method_type":  pm.Name,
				"payment_method_logo":  pm.Logo,
				"payment_method_label": pm.Label,
			},
		},
		Ledgers: ledgers,
	})
	if err != nil {
		err = errors.ErrAccountingClientError.Wrap(err, "unable to make transaction on accounting system")
		s.logger.Error(ctx, "unable to make transaction on accounting system", zap.Error(err))

		return nil, err
	}

	intent, err = s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:               intent.ID,
		Status:           constant.StatusSucceeded,
		AccTransactionID: accResp.Data.Transaction.ID,
	})
	if err != nil {
		return nil, err
	}

	cbs := s.TranslateSubscriptionPaymentStatus(intent, us)
	if err := s.HandleSubscriptionCallback(ctx, dto.CreateCallbackParams{
		URL:                intent.CallBackURL,
		Method:             constant.MethodPost,
		PaymentType:        intent.PaymentType,
		Status:             constant.StatusProcessing,
		CallBackAction:     cbs.Type,
		Source:             cbs.Source,
		MerchantID:         intent.MerchantID,
		PaymentIntentID:    intent.ID,
		UserSubscriptionID: us.ID,
		PaymentProvider:    sc.PaymentMethodName,
		Locked:             constant.StatusBoolNO,
	}, intent); err != nil {
		return nil, err
	}

	return intent, nil
}

func (s *userSubscription) generateStandardLedgersWithBreakdown(ctx context.Context,
	amount decimal.Decimal,
	fb FeeBreakdown,
	merchant dto.Merchant,
	sc dto.SubscriptionPaymentConfirmation,
) ([]accounting_client.Ledgers, error) {
	cash := amount.Sub(fb.ProviderCut)
	Vat := fb.Vat
	serviceFee := fb.ServiceFee
	MerchantPayment := fb.NetToMerchant
	ProviderCut := fb.ProviderCut

	wallet, err := s.wallet.GetPrimaryWalletByMerchantID(ctx, merchant.ID)
	if err != nil {
		return nil, err
	}

	return []accounting_client.Ledgers{
		{
			AccountID:            sc.PaymentProviderAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeDebit,
			Amount:               cash,
		},
		{
			AccountID:            s.accountingParams.OperationalCost,
			CreditDebitIndicator: accounting_client.BalanceTypeDebit,
			Amount:               ProviderCut,
		},
		{
			AccountID:            wallet.WalletID,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               MerchantPayment,
		},
		{
			AccountID:            s.accountingParams.ServiceCharge,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               serviceFee,
		},
		{
			AccountID:            s.accountingParams.VatAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               Vat,
		},
	}, nil
}

func (s *userSubscription) generateCustomLedgersWithBreakdown(ctx context.Context,
	amount decimal.Decimal,
	fb FeeBreakdown,
	merchant dto.Merchant,
	sc dto.SubscriptionPaymentConfirmation,
) ([]accounting_client.Ledgers, error) {
	account, _, err := s.accounting.GetAccount(ctx, merchant.ID, "")
	if err != nil {
		return nil, err
	}

	Vat := fb.Vat
	serviceFee := fb.ServiceFee
	ProviderCut := fb.ProviderCut

	return []accounting_client.Ledgers{
		{
			AccountID:            sc.MerchantProviderAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeDebit,
			Amount:               amount.Sub(ProviderCut),
		},
		{
			AccountID:            account.MerchantRevenue,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               amount,
		},
		{
			AccountID:            account.OperationalCostAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeDebit,
			Amount:               serviceFee.Add(Vat).Add(ProviderCut),
		},
		{
			AccountID:            account.PgPayable,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               serviceFee.Add(Vat),
		},
		// PG Side
		{
			AccountID:            s.accountingParams.ReceivableAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeDebit,
			Amount:               serviceFee.Add(Vat),
		},
		{
			AccountID:            s.accountingParams.ServiceChargeCustom,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               serviceFee,
		},
		{
			AccountID:            s.accountingParams.VatAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               Vat,
		},
	}, nil
}

func (s *userSubscription) Compute(
	amount decimal.Decimal,
	cfg dto.Config,
	merchant dto.Merchant,
	providerCutPct decimal.Decimal,
) (FeeBreakdown, error) {
	serviceFeePct := cfg.ServiceFee
	if !merchant.ServiceFee.IsZero() {
		serviceFeePct = merchant.ServiceFee
	}

	providerCut := amount.Mul(providerCutPct.Div(decimal.NewFromFloat(100))).Round(4)
	vat := amount.Mul(serviceFeePct.Div(decimal.NewFromFloat(100))).Mul(cfg.Vat.Div(decimal.NewFromFloat(100))).Round(4)
	serviceFee := amount.Mul(serviceFeePct.Div(decimal.NewFromFloat(100))).Sub(vat).Round(4)
	netToMerchant := amount.Sub(serviceFee).Sub(vat)

	return FeeBreakdown{
		NetToMerchant: netToMerchant,
		ServiceFee:    serviceFee,
		Vat:           vat,
		ProviderCut:   providerCut,
	}, nil
}

// FeeBreakdown is a normalized breakdown of fees.
type FeeBreakdown struct {
	NetToMerchant decimal.Decimal
	ServiceFee    decimal.Decimal
	Vat           decimal.Decimal
	ProviderCut   decimal.Decimal
}

func (s *userSubscription) WsMessage(ctx context.Context, sc dto.UserSubscription) error {
	res := dto.PaymentVerificationRespnse{
		ID:          sc.ID.String(),
		PaymentType: constant.PaymentTypeRecurring,
		Status:      sc.Status,
	}

	data, err := json.Marshal(res)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err,
			"Error while marshaling payment verification response")
		s.logger.Error(ctx,
			"Error while marshaling payment verification response", zap.Error(err))

		return err
	}

	_, err = s.pubsub.SendMessage(ctx, dto.PubSubEvent{
		Type: string(constant.PubSubPaymentConfirmation),
		Data: data,
	})
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "Error while writing to redis server")
		s.logger.Error(ctx, "Error while writing to redis server",
			zap.Error(err))

		return err
	}

	return nil
}
func (s *userSubscription) RevertUserSubscriptionStatus(
	ctx context.Context,
	usmID uuid.UUID,
	us dto.UserSubscription,
	reasonFailed string,
	paymentProviderName constant.PaymentProvider,
	paymentProviderID,
	merchantID uuid.UUID,
	customerPhoneNumber string) error {
	if _, err := s.userSubscriptionPersistence.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:            usmID,
			Status:        constant.StatusFailed,
			FailureReason: &reasonFailed,
		}); err != nil {
		return err
	}

	if us.TotalCyclesPaid == 0 { //nolint:nestif
		if _, err := s.userSubscriptionPersistence.UpdateUserSubscription(ctx, dto.UserSubscription{
			ID:     us.ID,
			Status: constant.StatusPending,
		}); err != nil {
			return err
		}

		if paymentProviderName == constant.Telebirr || paymentProviderName == constant.EtSwitch {
			mandate, err := s.userSubscriptionPersistence.GetUserMandateBySubscriptionPaymnetMethodID(ctx, usmID)
			if err != nil && !errorx.IsOfType(err, errors.ErrNoRecordFound) {
				return err
			}

			if mandate != nil && mandate.Status == constant.StatusActive {
				if err := s.cancelMandate(ctx,
					paymentProviderName,
					paymentProviderID,
					usmID,
					merchantID,
					customerPhoneNumber); err != nil {
					return err
				}
			}
		}
	}

	us.Status = constant.StatusFailed

	err := s.WsMessage(ctx, us)
	if err != nil {
		s.logger.Warn(ctx, "error Sending websocket message",
			zap.String("subscription-id", us.ID.String()))
	}

	return nil
}

func (s *userSubscription) WritePaymentVerification(ctx context.Context, payload []byte) {
	res := dto.PaymentVerificationRespnse{}

	err := json.Unmarshal(payload, &res)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err,
			"Error while marshaling payment verification response")
		s.logger.Error(ctx,
			"Error while marshaling payment verification response", zap.Error(err))

		return
	}

	response.SendWsSuccessResponse(s.manager, res.ID,
		nexus.Message{
			ID:   uuid.Nil,
			Type: "checkout:payment_verifier",
			Data: payload,
		}, nil, uuid.Nil)
}

func (s *userSubscription) ValidateAutomaticSubscriptionDiscount(ctx context.Context,
	sub dto.UserSubscriptionDetail) (*dto.DiscountApplicationDetail, error) {
	autoDiscount, eligible, err := s.Discount.GetActiveAutomaticRecurringDiscount(ctx, dto.FetchActiveDiscountParams{
		MerchantID: sub.Customer.MerchantID,
		PriceID:    sub.Price.ID,
	})
	if err != nil {
		return nil, err
	}

	if !eligible {
		return &dto.DiscountApplicationDetail{
			Applied: constant.StatusBoolNO,
			Message: "Discount cannot be applied. It may be expired or has reached its usage limit.",
		}, nil
	}
	// Check if discount is valid for the current payment method
	if len(sub.PaymentMethodList) > 0 && len(autoDiscount.PaymentMethodIDs) > 0 {
		validPaymentMethodIDs := make([]uuid.UUID, 0)

		for _, pm := range autoDiscount.PaymentMethodIDs {
			if utils.Contains(pm, sub.PaymentMethodList) {
				validPaymentMethodIDs = append(validPaymentMethodIDs, pm)
			}
		}

		if len(validPaymentMethodIDs) == 0 {
			return &dto.DiscountApplicationDetail{
				Applied: constant.StatusBoolNO,
				Message: "This discount is not valid for the selected payment method.",
			}, nil
		}

		autoDiscount.PaymentMethodIDs = validPaymentMethodIDs
	}

	discountValue := autoDiscount.Amount
	if autoDiscount.DiscountType == constant.AmountTypePercentage {
		discountValue = sub.Price.Amount.Mul(autoDiscount.Amount.Div(decimal.NewFromInt(100)))
	}

	return &dto.DiscountApplicationDetail{
		Applied:   constant.StatusBoolYes,
		Message:   "Discount applied successfully",
		Discount:  *autoDiscount,
		OldAmount: sub.Price.Amount,
		DiscountedAmount: sub.Price.
			Amount.Sub(discountValue),
	}, nil
}

func AllowedPayemntMethods(pm []dto.PaymentMethod,
	us dto.UserSubscriptionDetail) []dto.PaymentMethod {
	if us.PaymentMethodList != nil {
		return FilterPaymentMethods(pm, us.PaymentMethodList)
	} else if us.Merchant.PaymentMethodList != nil {
		return FilterPaymentMethods(pm, us.Merchant.PaymentMethodList)
	}

	return pm
}

func FilterPaymentMethods(pm []dto.PaymentMethod, id []uuid.UUID) []dto.PaymentMethod {
	res := []dto.PaymentMethod{}

	for _, p := range pm {
		for _, i := range id {
			if p.ID == i {
				res = append(res, p)
				break
			}
		}
	}

	return res
}

func (s *userSubscription) TranslateSubscriptionPaymentStatus(
	p *dto.PaymentIntent,
	us *dto.UserSubscription) dto.StatusResult {
	sr := dto.StatusResult{}

	switch p.Status {
	case constant.StatusSucceeded:
		sr.Source = string(constant.ChargeSuccess)
	default:
		sr.Source = string(constant.ChargeFailed)
	}

	switch {
	case us.TotalCyclesPaid == 1 && constant.Status(p.Status) == constant.StatusSucceeded:
		sr.Type = string(constant.AddSubscriptionConfirmed)
	case us.TotalCyclesPaid > 1 && constant.Status(p.Status) == constant.StatusSucceeded:
		sr.Type = string(constant.SubscriptionRenewed)
	}

	return sr
}

func (s *userSubscription) TranslateSubscriptionStatus(
	us *dto.UserSubscription) dto.StatusResult {
	sr := dto.StatusResult{}

	switch us.Status {
	case constant.StatusPassDue:
		sr.Type = string(constant.FailedToRenewSubscription)
		sr.Source = string(constant.SubscriptionSuspended)
	case constant.StatusCanceled:
		sr.Type = string(constant.UserSubscriptionCancelled)
		sr.Source = string(constant.SubscriptionCancelled)
	}

	return sr
}

func (s *userSubscription) HandleSubscriptionCallback(ctx context.Context,
	callback dto.CreateCallbackParams, pi *dto.PaymentIntent) error {
	if err := callback.Validate(pi); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		s.logger.Error(ctx, "invalid input", zap.Error(err))

		return err
	}

	cb, err := s.callBack.AddCallBack(ctx, callback)
	if err != nil {
		return err
	}

	// publish callback id
	_, err = s.pubsub.SendMessage(ctx, dto.PubSubEvent{
		Type: string(constant.PubSubCallbackNotify),
		Data: []byte(cb.ID.String()),
	})
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "Error while writing to redis server")
		s.logger.Error(ctx, "Error while writing to redis server",
			zap.Error(err),
			zap.String("channel", string(constant.PubSubCallbackNotify)),
			zap.String("callback-id", cb.ID.String()))

		return err
	}

	return nil
}

func (s *userSubscription) CreateInAppSubscription(ctx context.Context,
	param dto.CreateInAppSubscription) (*dto.UserSubscription, error) {
	if err := param.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		s.logger.Error(ctx,
			"Invalid Input", zap.Any("Create User Subscription", "Validation"), zap.Error(err))

		return nil, err
	}

	merchant, err := s.merchantPersistence.GetMerchantByID(ctx, param.MerchantID)
	if err != nil {
		return nil, err
	}

	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		s.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	//check it the price exist and its status
	price, err := s.pricePersistence.GetPriceByID(ctx, dto.GetPriceParams{
		ID:         param.PriceID,
		MerchantID: merchant.ID,
	})
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to get price")
		s.logger.Error(ctx, "unable to get price", zap.Error(err))

		return nil, err
	}

	if price.Status != constant.StatusActive {
		err = errors.ErrBadRequest.Wrap(err, "the selected subscription plan is not active")
		s.logger.Error(ctx,
			"the selected subscription plan is not active", zap.Error(err))

		return nil, err
	}

	if price.ServiceID != "" {
		err = errors.ErrBadRequest.Wrap(err,
			"the plan selected is airtime plan, use message app to subscribe")
		s.logger.Error(ctx,
			"the plan selected is airtime plan, use message app to subscribe",
			zap.Error(err))

		return nil, err
	}

	if param.ReturnURL == "" {
		param.ReturnURL = merchant.ReturnURL
	}

	//check if the customer exist this function make update or insert
	user.Phone = phonenumber.Parse(user.Phone, "ET")
	parts := []string{user.FirstName, user.MiddleName, user.LastName}
	fullName := strings.Join(utils.FilterEmpty(parts), " ")

	customer, err := s.customerPersistence.CreateCustomer(ctx, dto.Customer{
		MerchantID:  param.MerchantID,
		FullName:    fullName,
		PhoneNumber: user.Phone,
		Email:       user.Email,
	})
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to create customer")
		s.logger.Error(ctx,
			"unable to create customer", zap.Error(err))

		return nil, err
	}
	//check if there is existing subscripition
	exisrtst, err := s.userSubscriptionPersistence.CheckIfCustomerHaveInProcessSubscriptions(ctx, customer.ID)
	if err != nil {
		return nil, err
	}

	if exisrtst {
		err := errors.ErrBadRequest.New("you have subscription in progres")
		s.logger.Error(ctx, "userSubscription is on process",
			zap.Any("customer-id", customer.ID), zap.Error(err))

		return nil, err
	}

	sub, err := s.userSubscriptionPersistence.CreateUserSubscription(ctx, dto.CreateUserSubscription{
		Customer:          *customer,
		PriceID:           param.PriceID,
		ThirdPartyID:      string(constant.PaymentReasonSUBSCRIPTION),
		ReturnURL:         param.ReturnURL,
		CallBackURL:       merchant.CallbackURL,
		Extra:             param.Extra,
		PaymentMethodList: merchant.PaymentMethodList,
	})
	if err != nil {
		return nil, err
	}

	sub.TopayURL = fmt.Sprintf(s.topayURL, sub.ID.String())

	return sub, nil
}
