package usersubscription

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (s *userSubscription) ConfirmCreateDDMCallback(ctx context.Context, cDDM telebirr.CreateDDMResult) error {
	ddmID, err := uuid.Parse(cDDM.Header.OriginatorConversationID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "error parsing Originator ConversationID")
		s.logger.Error(ctx, "error parsing Originator ConversationID", zap.Any("OriginatorConversation_id",
			cDDM.Header.OriginatorConversationID), zap.Error(err))
		return err
	}

	if cDDM.Body.ResultCode != "0" {
		/*
			************************************************************************************************
			When create DDM callBack notification from telebirr failed
			************************************************************************************************
		*/
		mandate, err := s.userSubscriptionPersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
			ID:     ddmID,
			Status: constant.StatusFailed,
		})
		if err != nil {
			return err
		}
		updateUserSubPaymentMethod, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:           mandate.PaymentMethodID,
				Status:       constant.StatusFailed,
				ReasonFailed: cDDM.Body.ResultDesc,
			})
		if err != nil {
			return err
		}
		if _, err = s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
			ID:     updateUserSubPaymentMethod.UserSubscriptionID,
			Status: constant.StatusPending,
		}); err != nil {
			return err
		}

		err = errors.ErrAccountingClientError.Wrap(err, cDDM.Body.ResultDesc)
		s.logger.Error(ctx, cDDM.Body.ResultDesc,
			zap.Error(err),
			zap.String("subscription-method-id", updateUserSubPaymentMethod.ID.String()))
		return nil
	}
	/*
		************************************************************************************************
		When create DDM callBack notification from telebirr sent successfully
		************************************************************************************************
	*/
	// Get mandate by id
	mandate, err := s.userSubscriptionPersistance.GetUserMandateByID(ctx, ddmID)
	if err != nil {
		return err
	}
	// Get Subscription By subscriptionMethodID
	userSub, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx, mandate.PaymentMethodID)
	if err != nil {
		return err
	}

	getprice, err := s.pricePersistance.GetPriceByID(ctx, userSub.Price.ID)
	if err != nil {
		return err
	}

	//Create payment intent with pending status
	paymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ThirdPartyPaymentID:      userSub.ThirdPartyID,
		UserSubscriptionMethodID: mandate.PaymentMethodID,
		PaymentType:              string(constant.PaymentTypeRecurring),
		Amount:                   getprice.Amount,
		CallBackURL:              userSub.CallBackURL,
		ReturnURL:                userSub.ReturnURL,
		CurrencyID:               getprice.Currency.ID,
		StatusCode:               string(constant.StatusProcessing),
		BranchID:                 getprice.Product.BranchID,
		CustomerID:               userSub.Customer.ID,
		SplitBill:                constant.StatusBoolNO,
		Extra:                    userSub.Extra,
	})
	if err != nil {
		return err
	}
	//Send InitTransaction request to telebirr
	if _, errT := s.telebirrPlatform.InitTransDDMRequest(ctx, telebirr.DDMInitTransDDMRequest{
		ID:         paymentIntent.ID,            // make this payment intent ID
		PayerRefNo: mandate.PayerRefID.String(), // mandate payerRefNumber
		Amount:     getprice.Amount,             // user subscription amount
		Remark:     "test payment",              // user subscription remark
	}); errT != nil {

		if _, err := s.userSubscriptionPersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
			ID:     ddmID,
			Status: constant.StatusFailed,
		}); err != nil {
			return err
		}

		updateUserSubPaymentMethod, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:           mandate.PaymentMethodID,
				Status:       constant.StatusFailed,
				ReasonFailed: errT.Error(),
			})
		if err != nil {
			return err
		}
		if _, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:           paymentIntent.ID,
			StatusCode:   string(constant.StatusFailed),
			ReasonFailed: errT.Error(),
		}); err != nil {
			return err
		}
		if _, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
			ID:     updateUserSubPaymentMethod.UserSubscriptionID,
			Status: constant.StatusPending,
		}); err != nil {
			return err
		}

		return errT
	}

	if _, err = s.userSubscriptionPersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
		ID:     ddmID,
		Status: constant.StatusActive,
	}); err != nil {
		return err
	}
	req := telebirr.QueryDDMRequest{
		ID:            ddmID,                        // make this payment intent ID
		ReceiverParty: userSub.Customer.PhoneNumber, // customer phone Number
	}
	promise.PushJobWithLimitedCount[*telebirr.QueryResponse](ctx, s.logger, promise.RetryParams{
		InitialInterval:     time.Second * 2,
		RandomizationFactor: 0,
		Multiplier:          5,
		MaxInterval:         time.Hour * 1,
		MaxElapsedTime:      time.Hour * 24,
	},
		promise.Job[*telebirr.QueryResponse]{
			Name: fmt.Sprintf("send-DDM-query-request:%v", req.ID),
			Operation: func(ctx context.Context) (*telebirr.QueryResponse, error) {
				return s.telebirrPlatform.QueryDDMSubscription(ctx, req)
			},
			OnSuccess: func(ctx context.Context, result *telebirr.QueryResponse) error {
				return nil
			},
		}, 3)

	return nil
}
func (s *userSubscription) ConfirmInitTransDDMCallback(ctx context.Context, res *telebirr.InitTransactionResult) error {
	paymentIntentID, err := uuid.Parse(res.Header.OriginatorConversationID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "error parsing Originator ConversationID")
		s.logger.Error(ctx, "error parsing Originator ConversationID", zap.Any("OriginatorConversation_id",
			res.Header.OriginatorConversationID), zap.Error(err))
		return err
	}

	//nolint:nestif
	if res.Body.ResultCode != "0" {
		/*
			************************************************************************************************
			When initiated transaction callBack notification from telebirr failed
			************************************************************************************************
		*/
		paymentIntent, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:           paymentIntentID,
			StatusCode:   string(constant.StatusFailed),
			ReasonFailed: res.Body.ResultDesc,
		})
		if err != nil {
			return err
		}

		userSubscription, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx,
			paymentIntent.UserSubscriptionMethodID)
		if err != nil {
			return err
		}

		if userSubscription.TotalCyclesPaid == 0 {
			updateUserSubPaymentMethod, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
				dto.UpdateUserSubscriptionMethodsParams{
					ID:           paymentIntent.UserSubscriptionMethodID,
					Status:       constant.StatusFailed,
					ReasonFailed: res.Body.ResultDesc,
				})
			if err != nil {
				return err
			}

			if _, err = s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
				ID:     updateUserSubPaymentMethod.UserSubscriptionID,
				Status: constant.StatusPending,
			}); err != nil {
				return err
			}
		}

		err = errors.ErrTelebirrError.New(res.Body.ResultDesc)
		s.logger.Error(ctx, res.Body.ResultDesc,
			zap.Error(err),
			zap.String("subscription-method-id", paymentIntent.UserSubscriptionMethodID.String()))
		return nil
	}

	/*****************************************************************
	When payment completed successfully
	******************************************************************
	*/
	paymentIntent, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:         paymentIntentID,
		StatusCode: string(constant.StatusAccountingTransactionPending),
	})
	if err != nil {
		return err
	}

	userSubscription, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx,
		paymentIntent.UserSubscriptionMethodID)
	if err != nil {
		return err
	}

	// check if the customer have active subscription with the same productID
	existingSubscription, ok, err := s.userSubscriptionPersistance.CheckIfCustomerHaveActiveSubscription(ctx,
		dto.GetUserSubscriptionByCustomerIDandProductIDParams{
			CustomerID: userSubscription.Customer.ID,
			ProductID:  userSubscription.Price.ProductID,
			PriceID:    userSubscription.Price.ID,
		})
	if err != nil {
		return err
	}

	if ok {
		_, err := s.CancelUserSubscriptionByID(ctx, *existingSubscription, dto.CancellationDetailsFromUser{
			Feedback: "request a subscription modification",
			Reason:   "upgrade or downgrade user subscription",
		})
		if err != nil {
			s.logger.Error(ctx,
				"cancel user subscription for upgrade or downgrade failed",
				zap.String("existing-subscription", existingSubscription.ID.String()),
			)
		}
	}

	if userSubscription.TotalCyclesPaid != 0 {
		s.cancelDuplicatedSubscriptions(ctx, *userSubscription, constant.Telebirr)
	}

	// Update user SubscriptionMethod to Active After first payment
	updateUserSubPaymentMethod, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:     paymentIntent.UserSubscriptionMethodID,
			Status: constant.StatusActive,
		})
	if err != nil {
		return err
	}
	updateSubscriptionParam := dto.UserSubscription{
		ID:                 userSubscription.ID,
		TotalCyclesPaid:    userSubscription.TotalCyclesPaid + 1,
		Status:             constant.StatusActive,
		LastPaid:           time.Now(),
		CurrentPeriodStart: time.Now(),
		CurrentPeriodEnd: time.Now().Add(CalculateDurationInHour(
			userSubscription.Price.Frequency, userSubscription.Price.FrequencyInterval)),
	}

	updateSubscriptionParam.NextPaymentExpected = time.Now().Add(CalculateDurationInHour(
		userSubscription.Price.Frequency, userSubscription.Price.FrequencyInterval))

	if userSubscription.TotalCyclesPaid != 0 && time.Since(userSubscription.NextPaymentExpected).Hours() < 24 {
		updateSubscriptionParam.NextPaymentExpected = userSubscription.NextPaymentExpected.Add(CalculateDurationInHour(
			userSubscription.Price.Frequency, userSubscription.Price.FrequencyInterval))
	}

	product, err := s.productPersistance.GetProductByID(ctx, userSubscription.Price.ProductID)
	if err != nil {
		return err
	}

	if product.UpgradePolicy == constant.UpgradePolicyAdded && ok {
		updateSubscriptionParam.CurrentPeriodEnd = time.Now().Add(CalculateDurationInHour(
			userSubscription.Price.Frequency, userSubscription.Price.FrequencyInterval)).
			Add(time.Until(existingSubscription.CurrentPeriodEnd))
		updateSubscriptionParam.NextPaymentExpected = time.Now().Add(CalculateDurationInHour(
			userSubscription.Price.Frequency, userSubscription.Price.FrequencyInterval)).
			Add(time.Until(existingSubscription.NextPaymentExpected))
	}

	//Update User subscription status to Active
	if _, err = s.userSubscriptionPersistance.UpdateUserSubscription(ctx, updateSubscriptionParam); err != nil {
		return err
	}

	merchant, err := s.merchantPersistance.GetMerchantByID(ctx, product.MerchantID)
	if err != nil {
		return err
	}

	// make transaction
	accTransaction, err := s.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
		Transaction: accounting_client.Transaction{
			Type:                   accounting_client.TransactionTypeTransfer,
			ProductPaymentID:       paymentIntent.ID.String(),
			Note:                   userSubscription.Price.Description,
			PaymentReferenceNumber: res.Body.TransactionResult.TransactionID,
			Detail: map[string]interface{}{
				"customer_id":          userSubscription.Customer.ID,
				"customer_phone":       userSubscription.Customer.PhoneNumber,
				"user_subscription_id": userSubscription.ID,
				"merchant_id":          merchant.ID,
				"amount":               paymentIntent.Amount,
				"payment_method":       updateUserSubPaymentMethod.ID,
			},
		},
		Ledgers: []accounting_client.Ledgers{
			{
				AccountID:            merchant.WalletID,
				CreditDebitIndicator: accounting_client.BalanceTypeCredit,
				Amount:               paymentIntent.Amount,
			},
			{
				AccountID:            s.accountingParams.TelebirrCashInAccount,
				CreditDebitIndicator: accounting_client.BalanceTypeDebit,
				Amount:               paymentIntent.Amount,
			},
		},
	})
	if err != nil {
		err = errors.ErrAccountingClientError.Wrap(err, err.Error())
		s.logger.Error(ctx, err.Error(), zap.Error(err))
		return err
	}

	//update local the transaction
	if _, err = s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:                      paymentIntent.ID,
		StatusCode:              string(constant.StatusSucceeded),
		AccountingTransactionID: accTransaction.Data.Transaction.ID,
	}); err != nil {
		return err
	}

	//make local the transaction
	_, err = s.paymentIntent.CreateTransaction(ctx, dto.CreateTransaction{
		ProviderTransID: userSubscription.ThirdPartyID,
		Amount:          paymentIntent.Amount,
		CustomerID:      userSubscription.Customer.ID,
		PaymentID:       paymentIntent.ID,
		PaymentMethod:   updateUserSubPaymentMethod.PaymentMethodID,
		TransTime:       time.Now().String(),
		Status:          constant.StatusAccountingTransactionPending,
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *userSubscription) ConfirmCancelDDMCallback(ctx context.Context, req telebirr.DDMCancelResult) (
	interface{}, error) {
	subscriptionPaymentMethodID, err := uuid.Parse(req.Header.OriginatorConversationID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "error parsing Originator ConversationID")
		s.logger.Error(ctx, "error parsing Originator ConversationID", zap.Any("OriginatorConversation_id",
			req.Header.OriginatorConversationID), zap.Error(err))
		return nil, err
	}
	// TODO: What We should do if cancel request is failed
	if req.Body.ResultCode != "0" {
		err := errors.ErrTelebirrError.New("canceled subscription request failed")
		s.logger.Error(ctx, "canceled subscription request failed", zap.Error(err))
		return nil, err
	}
	mandate, err := s.userSubscriptionPersistance.GetUserMandateBySubscriptionPaymnetMethodID(ctx,
		subscriptionPaymentMethodID)
	if err != nil {
		return nil, err
	}

	if _, err = s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:     subscriptionPaymentMethodID,
			Status: constant.StatusCancelled,
		}); err != nil {
		return nil, err
	}

	_, err = s.userSubscriptionPersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
		ID:     mandate.ID,
		Status: constant.StatusCancelled,
	})
	if err != nil {
		return nil, err
	}
	return mandate, nil
}
func (s *userSubscription) ConfirmQueryDDMCallBack(ctx context.Context, req telebirr.DDMQueryResult) error {
	mandateID, err := uuid.Parse(req.Header.OriginatorConversationID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "error parsing Originator ConversationID")
		s.logger.Error(ctx, "error parsing Originator ConversationID", zap.Any("OriginatorConversation_id",
			req.Header.OriginatorConversationID), zap.Error(err))
		return err
	}
	var ddms []telebirr.DDMDirectDebitMandates
	if req.Body != nil && req.Body.QueryDirectDebitMandateResult != nil {
		ddms = req.Body.QueryDirectDebitMandateResult.DirectDebitMandateInfo
	} else {
		s.logger.Error(ctx, "invalid ddm query request received", zap.Any("payload", req))
	}
	mandate, err := s.userSubscriptionPersistance.GetUserMandateByID(ctx, mandateID)
	if err != nil {
		return err
	}
	payeeName := s.teleBirrConfig.Payee.PayeeName

	for i := 0; i < len(ddms); i++ {
		if ddms[i].PayeeName == payeeName {
			payerRefID, err := uuid.Parse(ddms[i].DirectDebitMandateInfo.PayerReferenceNumber)
			if err != nil {
				s.logger.Error(ctx, "unable to parse uuid for telebirr ddm query callback", zap.Error(err))
				continue
			}
			if mandate.PayerRefID == payerRefID {
				_, err := s.userSubscriptionPersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
					ID:                       mandate.ID,
					PaymentProviderMandateID: ddms[i].DirectDebitMandateInfo.MandateID,
				})
				if err != nil {
					return err
				}
			}
		}
	}
	return nil
}
