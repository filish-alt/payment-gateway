package usersubscription

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/dongri/phonenumber"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (s *userSubscription) CreateUserSubscription(ctx context.Context,
	param dto.CreateUserSubscription) (*dto.UserSubscription, error) {

	if err := param.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		s.logger.Error(ctx,
			"Invalid Input", zap.Any("Create User Subscription", "Validation"), zap.Error(err))
		return nil, err
	}

	//check it the price exist and its status
	s.logger.Info(ctx, "PriceID:", zap.Any("PriceID", param.PriceID))
	price, err := s.pricePersistance.GetPriceByID(ctx, param.PriceID)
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

	param.Customer.MerchantID = price.Product.MerchantID
	//parse phone number before save to the database
	phone := phonenumber.Parse(param.Customer.PhoneNumber, "ET")
	if phone == "" {
		err := errors.ErrInvalidUserInput.New("invalid phone number")
		s.logger.Error(ctx, "invalid phone number", zap.String("user-phone", phone))
		return nil, err
	}
	param.Customer.PhoneNumber = phone

	//check if the customer exist this function make update or insert
	customer, err := s.customerPersistance.CreateCustomer(ctx, param.Customer)
	if err != nil {
		err = errors.ErrBadRequest.Wrap(err, "unable to create customer")
		s.logger.Error(ctx,
			"unable to create customer", zap.Error(err))
		return nil, err
	}
	param.Customer.ID = customer.ID
	return s.userSubscriptionPersistance.CreateUserSubscription(ctx, param)
}
func (s *userSubscription) CheckoutSubscription(ctx context.Context,
	id string, param dto.CheckoutSubscription) (interface{}, error) {
	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid checkout subscription data")
		s.logger.Info(ctx, "invalid checkout subscription data", zap.Any("checkout subscription data", param), zap.Error(err))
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

	userSubscription, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx, dto.GetUserSubscriptionByIDParams{
		ID: sID,
	})
	if err != nil {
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
			"the payment method is not active", zap.String("method status", string(paymentMethod.Status)), zap.Error(err))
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
	) (interface{}, error){
		"ENAT_BANK": s.enatBankCheckout,
		"TELEBIRR":  s.telebirrCheckout,
	}
	py, ok := method[paymentMethod.Name]
	if !ok {
		err := errors.ErrBadRequest.New("unsupported payment method provided")
		s.logger.Error(ctx,
			"unsupported payment method provided", zap.Error(err))
		return nil, err
	}
	return py(ctx, *userSubscriptionPaymentMethod, *userSubscription)
}

func (s *userSubscription) enatBankCheckout(
	ctx context.Context,
	subscriptionMethod dto.UserSubscriptionPaymentMethod,
	subscription dto.UserSubscription,
) (interface{}, error) {

	s.logger.Info(ctx, "Checkout subscription with enat bank",
		zap.Any("Subscription Data:", subscription))
	// get price config
	price, err := s.pricePersistance.GetPriceByID(ctx, subscription.Price.ID)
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

	result, err := s.enatbank.CreateMandate(ctx, enatbank.SubscriptionRequest{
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
	})
	if err != nil {
		if _, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:     subscriptionMethod.ID,
				Status: constant.StatusFailed,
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
) (interface{}, error) {
	if subscription.Price.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("subscription plan status is not active")
		s.logger.Error(ctx, "error subscription status is not active",
			zap.Any("price_id", subscription.Price.ID))
		return nil, err
	}
	//update UserSubscription status to processing
	if _, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:     subscription.ID,
		Status: constant.StatusProcessing,
	}); err != nil {
		return nil, err
	}

	//Create mandate
	mandate, err := s.userSubscriptionPersistance.CreateUserMandate(ctx, subscriptionMethod.ID)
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
				ID:     subscriptionMethod.ID,
				Status: constant.StatusFailed,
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
func (s *userSubscription) CancelUserSubscriptionByThirdPartyID(ctx context.Context,
	req dto.GetUserSubscriptionsByID, id string) (
	interface{}, error) {
	var err error
	if err := req.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid Cancel subscription request data")
		s.logger.Info(ctx, "invalid Cancel subscription request data", zap.Any("Cancel subscription request data",
			req), zap.Error(err))
		return nil, err
	}
	param := dto.GetUserSubscriptionByIDParams{}
	if req.PaymentType == dto.PaymentTypeSubscriptionID {
		param.ID, err = uuid.Parse(id)
		if err != nil {
			err = errors.ErrParsingError.Wrap(err, "invalid user subscription-id")
			s.logger.Error(ctx, "invalid user subscription_id", zap.Error(err))
			return nil, err
		}
	} else {
		param.ThirdPartyID = id
	}
	userSubscriptionDetail, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx,
		param)
	if err != nil {
		return nil, err
	}
	userPaymentMethod, err := s.userSubscriptionPersistance.GetUserSubscriptionMethodByUserSubIDandStatus(ctx,
		dto.GetusersubscriptionMethodsParams{
			UserSubscriptionID: userSubscriptionDetail.ID,
			Status:             constant.StatusActive,
		})
	if err != nil {
		return nil, err
	}
	paymentMethod, err := s.paymentMethodPersistance.GetPaymentMethodByID(ctx,
		userPaymentMethod.PaymentMethodID)
	if err != nil {
		return nil, err
	}
	// receive termination remark from user
	if paymentMethod.Name == "TELEBIRR" {
		userMandate, err := s.userSubscriptionPersistance.GetUserMandateBySubscriptionPaymnetMethodID(ctx,
			userPaymentMethod.ID)
		if err != nil {
			return nil, err
		}
		if userMandate.PaymentProviderMandateID == "" {
			s.logger.Error(ctx, "unable to cancel user subscription", zap.Any("user-mandate-id", userMandate.ID))
			return nil, errors.ErrUnableToGet.New("unable to cancel user subscription")

		}
		_, err = s.telebirrPlatform.CancelDDMSubscription(ctx, telebirr.CancelDDMRequest{
			ID:            userPaymentMethod.ID,
			ReceiverParty: userSubscriptionDetail.Customer.PhoneNumber,
			MandateID:     userMandate.PaymentProviderMandateID,
		})
		if err != nil {
			return nil, err
		}
	}
	if paymentMethod.Name == "ENAT BANK" {
		_, err = s.enatBankPlatform.CancelSubscriptionEnatBank(ctx, enatbank.EBcancelSubscriptionRequest{
			PhoneNumber:       userSubscriptionDetail.Customer.PhoneNumber,
			SubscriptionID:    userPaymentMethod.ID.String(),
			ConversationID:    userPaymentMethod.ID.String(),
			TerminationRemark: userSubscriptionDetail.Remark,
			TerminationDate:   time.Now(),
		})
		if err != nil {
			return nil, err
		}
	}

	if userSubscriptionDetail.Price.ImmediateCancelRequire == constant.StatusBoolNO {
		_, err = s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:     userPaymentMethod.ID,
				Status: constant.StatusCancelled,
			})
		if err != nil {
			return nil, err
		}
		return s.userSubscriptionPersistance.UpdateUserSubscription(ctx,
			dto.UserSubscription{
				ID:                userSubscriptionDetail.ID,
				CancelAtPeriodEnd: constant.StatusBoolYes,
				CancelledAt:       time.Now(),
			})
	}
	_, err = s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:     userPaymentMethod.ID,
			Status: constant.StatusCancelled,
		})
	if err != nil {
		return nil, err
	}
	return s.userSubscriptionPersistance.UpdateUserSubscription(ctx,
		dto.UserSubscription{
			ID:          userSubscriptionDetail.ID,
			Status:      constant.StatusCancelled,
			CancelledAt: time.Now(),
		})
	// TODO: send cancel webhook request for merchant
}
func (s *userSubscription) GetUserSubscription(ctx context.Context, id string) (*dto.UserSubscriptionDetail, error) {
	userSubsID, err := uuid.Parse(id)
	if err != nil {
		err = errors.ErrParsingError.Wrap(err, "invalid user-subscription-id")
		s.logger.Error(ctx, "invalid user-subscription-id", zap.Error(err))
		return nil, err
	}
	return s.userSubscriptionPersistance.GetUserSubscriptionDetailByID(ctx, userSubsID)
}

func (s *userSubscription) InitiateRecurringPayment(ctx context.Context) {
	usersubscriptions, err := s.userSubscriptionPersistance.GetActiveUserSubscriptions(ctx)
	if err != nil {
		s.logger.Warn(ctx, "Recurring Payment Not proceeding")
	}
	for i := 0; i < len(usersubscriptions); i++ {
		currentGraceperiodInterval := time.Since(usersubscriptions[i].NextPaymentExpected).Hours()
		expectedGracePeriodInterval, err := utils.ParseMixedDuration(usersubscriptions[i].Price.GracePeriod)
		if err != nil {
			s.logger.Warn(ctx, "failed to parse grace period")
			continue
		}
		if currentGraceperiodInterval > expectedGracePeriodInterval.Hours() &&
			usersubscriptions[i].Status == constant.StatusActive {
			_, err = s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
				ID:     usersubscriptions[i].ID,
				Status: constant.StatusPassDue,
			})
			if err != nil {
				continue
			}
			// TODO: send WebHook notification to merchant
		}
		if usersubscriptions[i].CancelAtPeriodEnd == constant.StatusBoolYes {
			_, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
				ID:     usersubscriptions[i].ID,
				Status: constant.StatusCancelled,
			})
			if err != nil {
				continue
			}
			continue
			// TODO: send WebHook notification to merchant
		}
		userSubscriptionMethod, err := s.userSubscriptionPersistance.GetUserSubscriptionMethodByUserSubIDandStatus(ctx,
			dto.GetusersubscriptionMethodsParams{
				UserSubscriptionID: usersubscriptions[i].ID,
				Status:             constant.StatusActive,
			})
		if err != nil {
			continue
		}
		paymentMethods, err := s.paymentMethodPersistance.GetPaymentMethodByID(
			ctx, userSubscriptionMethod.PaymentMethodID)
		if err != nil {
			continue
		}

		// TODO: check if paymentInitiation require is true
		if paymentMethods.RequirePaymentInitiation != constant.StatusBoolYes {
			s.logger.Info(ctx, "it does not require paymentInitiation")
			continue
		}
		product, err := s.productPersistance.GetProductByID(ctx, usersubscriptions[i].Price.ProductID)
		if err != nil {
			continue
		}
		merchant, err := s.merchantPersistance.GetMerchantByID(ctx, usersubscriptions[i].Customer.MerchantID)
		if err != nil {
			continue
		}
		paymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ThirdPartyPaymentID:      usersubscriptions[i].ThirdPartyID,
			UserSubscriptionMethodID: userSubscriptionMethod.ID,
			PaymentType:              "recurring",
			Amount:                   usersubscriptions[i].Price.Amount,
			CurrencyID:               usersubscriptions[i].Price.CurrencyID,
			CallBackURL:              merchant.CallbackURL,
			ReturnURL:                "",
			BranchID:                 product.BranchID,
			CustomerID:               usersubscriptions[i].Customer.ID,
			BillRefNO:                "",
			SplitBill:                constant.StatusBoolNO,
			StatusCode:               string(constant.StatusProcessing),
			Description:              "recurring payment",
		})
		if err != nil {
			continue
		}
		mandate, err := s.userSubscriptionPersistance.GetUserMandateBySubscriptionPaymnetMethodID(ctx,
			userSubscriptionMethod.ID)
		if err != nil {
			continue
		}
		if paymentMethods.Name == "TELEBIRR" {
			promise.ExecuteRoutine(ctx, promise.Routine{
				Name: paymentIntent.ID.String(),
				Operation: func(ctx context.Context, log logit.Logger) {
					_, err = s.telebirrPlatform.InitTransDDMRequest(ctx, telebirr.DDMInitTransDDMRequest{
						ID:         paymentIntent.ID,                  // make this payment intent ID
						PayerRefNo: mandate.PayerRefID.String(),       // mandate payerRefNumber
						Amount:     usersubscriptions[i].Price.Amount, // user subscription amount
						Remark:     usersubscriptions[i].Remark,       // user subscription remark
					})
					if err != nil {
						_, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
							ID:         paymentIntent.ID,
							StatusCode: string(constant.StatusFailed),
						})
						if err != nil {
							log.Error(ctx, "unsuccessful update of payment intent")
						}
						log.Error(ctx, "unsuccessful sending inittransaction to telebirr")
					}
				},
				OnCancelled: func(ctx context.Context, log logit.Logger) {
					_, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
						ID:         paymentIntent.ID,
						StatusCode: string(constant.StatusFailed),
					})
					if err != nil {
						log.Error(ctx, "unsuccessful update of payment intent")
					}
				},
			}, s.logger)

		}
	}
}
func (s *userSubscription) GetListOfUserSubscriptions(ctx context.Context,
	param pagewave.PgnFltQueryParams) ([]dto.UserSubscriptionDetail, *response.MetaData, error) {
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{string(constant.ACTIVE),
				string(constant.StatusInactive),
				string(constant.StatusPending),
				string(constant.StatusProcessing),
				string(constant.StatusCancelled),
			},
			DBName: "us.status",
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
			Values: []string{string(constant.ACTIVE),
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
			Values: []string{string(constant.ACTIVE),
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
			Name:   "merchant_id",
			Type:   pagewave.Date,
			DBName: "m.id",
		},
		{
			Name:   "merchant_name",
			Type:   pagewave.String,
			DBName: "m.name",
		},
		{
			Name: "merchant_status",
			Type: pagewave.Enum,
			Values: []string{string(constant.ACTIVE),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "m.status",
		},
		{
			Name:   "merchant_phone_number",
			Type:   pagewave.String,
			DBName: "m.phone_number",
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
			Name:   "license_number",
			Type:   pagewave.String,
			DBName: "m.license_number",
		},
		{
			Name:   "tin_number",
			Type:   pagewave.String,
			DBName: "m.tin_number",
		},
		{
			Name:   "secret",
			Type:   pagewave.String,
			DBName: "m.secret",
		},
		{
			Name:   "merchant_created_at",
			Type:   pagewave.Date,
			DBName: "m.created_at",
		},
		{
			Name:   "merchant_updated_at",
			Type:   pagewave.Date,
			DBName: "m.updated_at",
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
			Values: []string{string(constant.ACTIVE),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "c.status",
		},
		{
			Name:   "customer_created_at",
			Type:   pagewave.Date,
			DBName: "c.created_at",
		},
		{
			Name:   "customer_updated_at",
			Type:   pagewave.Date,
			DBName: "c.updated_at",
		},
	}, pagewave.Defaults{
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
		s.logger.Info(ctx, "invalid filed provided for filter param", zap.Error(err))
		return nil, nil, err
	}
	return s.userSubscriptionPersistance.GetListOfUserSubscriptions(ctx, filter)
}
