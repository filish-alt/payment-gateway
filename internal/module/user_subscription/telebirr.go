package usersubscription

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/platform/utils"
	"strconv"
	"time"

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
	// Get mandate by id
	mandate, err := s.userSubscriptionPersistance.GetUserMandateByID(ctx, ddmID)
	if err != nil {
		return err
	}
	if mandate.Status != dto.SubscriptionStatusProcessing {
		err = errors.ErrBadRequest.New("mandate status should be processing")
		s.logger.Error(ctx, "mandate status should be processing", zap.Error(err))
		return err
	}
	//TODO: check status and failed mandate and return error
	statusCode, err := strconv.Atoi(cDDM.Body.ResultCode)
	if err != nil {
		err = errors.ErrBadRequest.New("error parsing create ddm result code")
		s.logger.Error(ctx, "error parsing create ddm result code", zap.Any("result_code",
			cDDM.Body.ResultCode), zap.Error(err))
		return err
	}
	if statusCode != 0 {
		/*
			************************************************************************************************
			When create DDM callBack notification from telebirr failed
			************************************************************************************************
		*/
		//Update mandate status to FAILED
		mandate, err := s.userSubscriptionPersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
			ID:     ddmID,
			Status: dto.SubscriptionStatusFAILED,
		})
		if err != nil {
			return err
		}
		_, err = s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:     mandate.PaymentMethodID,
				Status: dto.SubscriptionStatusFAILED,
			})
		if err != nil {
			return err
		}
		err = errors.ErrrTelebirrError.New("error completing user mandate")
		s.logger.Error(ctx, "error completing user mandate", zap.Error(err))
		return err
	}
	/*
		************************************************************************************************
		When create DDM callBack notification from telebirr sent successfully
		************************************************************************************************
	*/
	//Update mandate status to Active
	userSub, err := s.userSubscriptionPersistance.GetUserSubscriptionsByUserMethodID(ctx, mandate.PaymentMethodID)
	if err != nil {
		return err
	}
	userSubscription, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx,
		userSub.ID)
	if err != nil {
		return err
	}
	getprice, err := s.pricePersistance.GetPriceByID(ctx, userSub.PriceID)
	if err != nil {
		return err
	}
	if getprice.Status != dto.StatusActive {
		err = errors.ErrBadRequest.New("subscription plan status is not active")
		s.logger.Error(ctx, "error subscription status is not active",
			zap.Any("price_id", getprice.ID))
		return err
	}
	if getprice.Currency.Status != dto.StatusActive {
		err = errors.ErrBadRequest.New("Currency status is not active")
		s.logger.Error(ctx, "error Currency status is not active",
			zap.Any("currency_id", getprice.Currency.ID))
		return err
	}
	mandate, err = s.userSubscriptionPersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
		ID:     ddmID,
		Status: dto.SubscriptionStatusActive,
	})
	if err != nil {
		return err
	}
	// Generate BillReference numenr
	ref, err := utils.GenerateHash(mandate.PaymentMethodID.String(), 8)
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "Error generating BillReference")
		return err
	}
	//Create payment intent with pending status
	paymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.PaymentIntent{
		ThirdPartyPaymentID:      uuid.New().String(),
		UserSubscriptionMethodID: mandate.PaymentMethodID,
		PaymentType:              "recurring",
		Amount:                   getprice.Amount,
		CallBackURL:              getprice.Merchant.CallbackURL,
		CurrencyID:               getprice.Currency.ID,
		StatusCode:               "200",
		RecurringCycle:           6,
		BranchID:                 getprice.Branch.ID,
		BillRefNO:                ref,
		Customer: &dto.Customer{
			PhoneNumber: userSubscription.Customer.PhoneNumber,
		},
		SplitBill: dto.StatusBoolNO,
	})
	if err != nil {
		return err
	}
	//Send InitTransaction request to telebirr
	res, err := s.telebirrPlatform.InitTransDDMRequest(ctx, telebirr.DDMInitTransDDMRequest{
		ID:         paymentIntent.ID,            // make this payment intent ID
		PayerRefNo: mandate.PayerRefID.String(), // mandate payerRefNumber
		Amount:     getprice.Amount,             // user subscription amount
		Remark:     "test payment",              // user subscription remark
	})
	if err != nil {
		s.logger.Error(ctx, "Error sending init transaction request to telebirr", zap.Error(err))
		return err
	}
	statusCode, err = strconv.Atoi(res.Body.ResponseCode)
	if err != nil {
		s.logger.Error(ctx, fmt.Sprintf("error parsing create ddm response code. error %s", err.Error()))
		return err
	}
	if statusCode != 0 {
		/*
			************************************************************************************************
			When init transaction request sent to telebirr failed
			************************************************************************************************
		*/
		mandate, err := s.userSubscriptionPersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
			ID:     ddmID,
			Status: dto.SubscriptionStatusFAILED,
		})
		if err != nil {
			return err
		}
		_, err = s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:     mandate.PaymentMethodID,
				Status: dto.SubscriptionStatusFAILED,
			})
		if err != nil {
			return err
		}
		//update payment intent status to failed
		_, err = s.paymentIntent.UpdatePaymentIntent(ctx, dto.PaymentIntent{
			ID:     paymentIntent.ID,
			Status: dto.PaymentStatusFAILED,
		})
		if err != nil {
			return err
		}
		err = errors.ErrrTelebirrError.New("Error sending init transaction request to telebirr")
		s.logger.Error(ctx, "error sending init transaction request to telebirr", zap.Error(err))
		return err
	}
	/*
		************************************************************************************************
		When init transaction request sent to telebirr successfully
		************************************************************************************************
	*/
	_, err = s.paymentIntent.UpdatePaymentIntent(ctx, dto.PaymentIntent{
		ID:       paymentIntent.ID,
		Status:   dto.PaymentStatusPROCESSING,
		Customer: &dto.Customer{},
	})
	if err != nil {
		return err
	}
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

	statusCode, err := strconv.Atoi(res.Body.ResultCode)
	if err != nil {
		err = errors.ErrParsingError.Wrap(err, "error parsing result code")
		s.logger.Error(ctx, "error parsing confirm init transaction result code", zap.Error(err))
		return err
	}
	if statusCode != 0 {
		/*
			************************************************************************************************
			When initiated transaction callBack notification from telebirr failed
			************************************************************************************************
		*/
		paymentIntent, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.PaymentIntent{
			ID:     paymentIntentID,
			Status: dto.PaymentStatusFAILED,
		})
		if err != nil {
			return err
		}
		_, err = s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
			dto.UpdateUserSubscriptionMethodsParams{
				ID:     paymentIntent.UserSubscriptionMethodID,
				Status: dto.SubscriptionStatusFAILED,
			})
		if err != nil {
			return err
		}
		err = errors.ErrrTelebirrError.New("error completing payment")
		s.logger.Error(ctx, "error completing payment", zap.Error(err))
		return err
	}
	/*****************************************************************
	When payment completed successfully
	******************************************************************
	*/
	//Update Payment intent status to succeeded
	paymentIntent, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.PaymentIntent{
		ID:       paymentIntentID,
		Status:   dto.PaymentStatusSUCCEEDED,
		Customer: &dto.Customer{},
	})
	if err != nil {
		return err
	}
	// Update user SubscriptionMethod to Active After first payment
	subscriptionMethod, err := s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:     paymentIntent.UserSubscriptionMethodID,
			Status: dto.SubscriptionStatusActive,
		})
	if err != nil {
		return err
	}
	userSubscription, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx,
		subscriptionMethod.UserSubscriptionID)
	if err != nil {
		return err
	}
	//Update User subscription status to Active
	_, err = s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:              userSubscription.ID,
		Status:          dto.SubscriptionStatusActive,
		TotalCyclesPaid: userSubscription.TotalCyclesPaid + 1,
		NextPaymentExpected: userSubscription.NextPaymentExpected.Add(CalculateDurationInHour(
			userSubscription.Subscription.Frequency, userSubscription.Subscription.FrequencyInterval)),
		LastPaid: time.Now(),
	})
	if err != nil {
		return err
	}
	//Todo: Update Transaction status to succeeded
	//Todo: Send Successful payment completion message to Merchant website
	return nil
}
