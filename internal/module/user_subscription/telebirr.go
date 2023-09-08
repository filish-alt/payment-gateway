package usersubscription

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (s *userSubscription) ConfirmCreateDDMCallback(ctx context.Context, cDDM telebirr.CreateDDMResult) error {
	ddmID, err := uuid.Parse(cDDM.Header.OriginatorConversationID)
	if err != nil {
		err = errors.ErrParsingError.Wrap(err, "error parsing Originator ConversationID")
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
				ID:     mandate.PaymentMethodID,
				Status: constant.StatusFailed,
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
		err = errors.ErrrTelebirrError.New("error completing user mandate")
		s.logger.Error(ctx, "error completing user mandate")
		return err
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

	merchant, err := s.merchantPersistance.GetMerchantByID(ctx, getprice.Product.MerchantID)
	if err != nil {
		return err
	}
	// Generate BillReference numenr
	ref, err := utils.GenerateHash(mandate.PaymentMethodID.String(), 8)
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "error generating BillReference")
		s.logger.Error(ctx, "error generating bill reference number", zap.Error(err))
		return err
	}
	//Create payment intent with pending status
	paymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ThirdPartyPaymentID:      userSub.ThirdPartyID,
		UserSubscriptionMethodID: mandate.PaymentMethodID,
		PaymentType:              "recurring",
		Amount:                   getprice.Amount,
		CallBackURL:              merchant.CallbackURL,
		CurrencyID:               getprice.Currency.ID,
		StatusCode:               string(constant.StatusProcessing),
		BranchID:                 getprice.Product.BranchID,
		BillRefNO:                ref,
		CustomerID:               userSub.Customer.ID,
		SplitBill:                constant.StatusBoolNO,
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
				ID:     mandate.PaymentMethodID,
				Status: constant.StatusFailed,
			})
		if err != nil {
			return err
		}
		if _, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:         paymentIntent.ID,
			StatusCode: string(constant.StatusFailed),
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
		InitialInterval: 10 * time.Minute,
	},
		promise.Job[*telebirr.QueryResponse]{
			Name: fmt.Sprintf("send-DDM-query-qequest:%v", req.ID),
			Operation: func(ctx context.Context) (*telebirr.QueryResponse, error) {
				return s.telebirrPlatform.QueryDDMSubscription(ctx, req)
			},
		}, 3)

	return nil
}
func (s *userSubscription) ConfirmInitTransDDMCallback(ctx context.Context, res *telebirr.InitTransactionResult) error {
	paymentIntentID, err := uuid.Parse(res.Header.OriginatorConversationID)
	if err != nil {
		err = errors.ErrParsingError.Wrap(err, "error parsing Originator ConversationID")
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
			ID:         paymentIntentID,
			StatusCode: string(constant.StatusFailed),
		})
		if err != nil {
			return err
		}
		userSubscription, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx,
			paymentIntent.UserSubscriptionMethodID)
		if err != nil {
			return err
		}
		if userSubscription.TotalCyclesPaid != 0 {
			return nil
		}
		updateUserSubPaymentMethod, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:     paymentIntent.UserSubscriptionMethodID,
				Status: constant.StatusFailed,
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
		err = errors.ErrrTelebirrError.New("error completing payment")
		s.logger.Error(ctx, "error completing payment")
		return err
	}

	/*****************************************************************
	When payment completed successfully
	******************************************************************
	*/
	//Update Payment intent status to succeeded
	paymentIntent, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:         paymentIntentID,
		StatusCode: string(constant.StatusSucceeded),
	})
	if err != nil {
		return err
	}
	userSubscription, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx,
		paymentIntent.UserSubscriptionMethodID)
	if err != nil {
		return err
	}
	if userSubscription.TotalCyclesPaid != 0 {
		updateSubscriptionParam := dto.UserSubscription{
			ID:                 userSubscription.ID,
			TotalCyclesPaid:    userSubscription.TotalCyclesPaid + 1,
			Status:             constant.StatusActive,
			LastPaid:           time.Now(),
			CurrentPeriodStart: time.Now(),
			CurrentPeriodEnd: userSubscription.NextPaymentExpected.Add(CalculateDurationInHour(
				userSubscription.Price.Frequency, userSubscription.Price.FrequencyInterval)),
		}
		//userSubscription.NextPaymentExpected.
		if time.Since(userSubscription.NextPaymentExpected).Hours() < 24 {
			updateSubscriptionParam.NextPaymentExpected = userSubscription.NextPaymentExpected.Add(CalculateDurationInHour(
				userSubscription.Price.Frequency, userSubscription.Price.FrequencyInterval))
		} else {
			updateSubscriptionParam.NextPaymentExpected = time.Now().Add(CalculateDurationInHour(
				userSubscription.Price.Frequency, userSubscription.Price.FrequencyInterval))
		}
		//Update User subscription status to Active
		_, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, updateSubscriptionParam)
		if err != nil {
			return err
		}
		return nil
	}
	//check if there is active payment method
	if _, err := s.userSubscriptionPersistance.CancelActiveUserSubscriptionMethods(ctx,
		dto.UserSubscriptionPaymentMethod{
			ID:                 paymentIntent.UserSubscriptionMethodID,
			UserSubscriptionID: userSubscription.ID,
			Status:             constant.StatusCancelling,
		}); err != nil {
		return err
	}

	updateSubscriptionParam := dto.UserSubscription{
		ID:                 userSubscription.ID,
		TotalCyclesPaid:    userSubscription.TotalCyclesPaid + 1,
		Status:             constant.StatusActive,
		LastPaid:           time.Now(),
		CurrentPeriodStart: time.Now(),
		CurrentPeriodEnd: userSubscription.NextPaymentExpected.Add(CalculateDurationInHour(
			userSubscription.Price.Frequency, userSubscription.Price.FrequencyInterval)),
	}

	updateSubscriptionParam.NextPaymentExpected = time.Now().Add(CalculateDurationInHour(
		userSubscription.Price.Frequency, userSubscription.Price.FrequencyInterval))

	if userSubscription.TotalCyclesPaid != 0 && time.Since(userSubscription.NextPaymentExpected).Hours() < 24 {
		updateSubscriptionParam.NextPaymentExpected = userSubscription.NextPaymentExpected.Add(CalculateDurationInHour(
			userSubscription.Price.Frequency, userSubscription.Price.FrequencyInterval))
	}

	//Update User subscription status to Active
	_, err = s.userSubscriptionPersistance.UpdateUserSubscription(ctx, updateSubscriptionParam)
	if err != nil {
		return err
	}

	if userSubscription.TotalCyclesPaid != 0 {
		s.cancel(ctx, *userSubscription, constant.Telebirr)
	}

	// Update user SubscriptionMethod to Active After first payment
	if _, err = s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:     paymentIntent.UserSubscriptionMethodID,
			Status: constant.StatusActive,
		}); err != nil {
		return err
	}

	return nil
}

func (s *userSubscription) ConfirmCancelDDMCallback(ctx context.Context, req telebirr.DDMCancelResult) (
	interface{}, error) {
	subscriptionPaymentMethodID, err := uuid.Parse(req.Header.OriginatorConversationID)
	if err != nil {
		err = errors.ErrParsingError.Wrap(err, "error parsing Originator ConversationID")
		s.logger.Error(ctx, "error parsing Originator ConversationID", zap.Any("OriginatorConversation_id",
			req.Header.OriginatorConversationID), zap.Error(err))
		return nil, err
	}
	// TODO: What We should do if cancel request is failed
	if req.Body.ResultCode != "0" {
		err := errors.ErrTelebirrConn.New("canceled subscription request failed")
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
		err = errors.ErrParsingError.Wrap(err, "error parsing Originator ConversationID")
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
