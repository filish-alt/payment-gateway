package usersubscription

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"strconv"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (s *userSubscription) ConfirmCreateDDMCallback(ctx context.Context, cDDM telebirr.CreateDDMResult) error {
	ddmID, err := uuid.Parse(cDDM.Header.OriginatorConversationID)
	if err != nil {
		err = errors.ErrParsingError.Wrap(err, "error parsing Originator ConversationID")
		s.logger.Error(ctx, "error parsing Originator ConversationID", zap.Error(err))
		return err
	}
	//TODO: Update mandate status to Active
	mandate, err := s.mandatePersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
		ID:     ddmID,
		Status: dto.SubscriptionStatusActive,
	})
	if err != nil {
		s.logger.Error(ctx, "unable to Update Mandate Status to Active", zap.Error(err))
		return err
	}
	//TODO: Update user subscription payment Method status to Active
	userSubscriptionmethod, err := s.userSubscriptionPaymentMethodPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:     mandate.PaymentMethodID,
			Status: dto.SubscriptionStatusActive,
		})
	if err != nil {
		s.logger.Error(ctx, "unable to Update user subscription payment method Status to Active", zap.Error(err))
		return err
	}
	userSubscription, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx,
		userSubscriptionmethod.UserSubscriptionID)
	if err != nil {
		s.logger.Error(ctx, "unable to Get user subscription Subscription", zap.Error(err))
		return err
	}
	getprice, err := s.pricePersistance.GetPriceByID(ctx, userSubscription.Subscription.ID)
	if err != nil {
		s.logger.Error(ctx, "unable to Get price By ID", zap.Error(err))
		return err
	}
	if getprice.Status != dto.StatusActive {
		err = errors.ErrBadRequest.Wrap(fmt.Errorf("Error Subscription(priceConfig) status is not Active:%v", getprice.ID),
			"Subscription plan status is not active")
		s.logger.Error(ctx, "Error Subscription(priceConfig) status is not Active",
			zap.Any("subscriptionID", getprice.ID))
		return err
	}
	if getprice.Currency.Status != dto.StatusActive {
		err = errors.ErrBadRequest.Wrap(fmt.Errorf("Error Currency status is not Active:%v", getprice.Currency.ID),
			"Currency status is not active")
		s.logger.Error(ctx, "Error Currency status is not Active",
			zap.Any("CurrencyID", getprice.Currency.ID))
		return err
	}
	//TODO:GetCustomerByID
	//TODO: Create payment intent with pending status
	paymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.PaymentIntent{
		ThirdPartyPaymentID: uuid.New().String(),
		UserSubscriptionID:  userSubscription.ID,
		PaymentType:         "recurring",
		Amount:              getprice.Amount,
		CallBackURL:         getprice.Merchant.CallbackURL,
		CurrencyID:          getprice.Currency.ID,
		StatusCode:          "200",
		RecurringCycle:      6,
		BranchID:            getprice.Branch.ID,
		BillRefNO:           uuid.NewString(),
		Customer: &dto.Customer{
			PhoneNumber: userSubscription.Customer.PhoneNumber,
		},
		SplitBill: dto.StatusBoolNO,
	})
	if err != nil {
		s.logger.Error(ctx, "unable to Create payment Intent", zap.Error(err))
		return err
	}
	//TODO: Send InitTransaction request to telebirr
	res, err := s.telebirrPlatform.InitTransDDMRequest(ctx, telebirr.DDMInitTransDDMRequest{
		ID:         paymentIntent.ID,            // TODO: make this payment intent ID
		PayerRefNo: mandate.PayerRefID.String(), // TODO: mandate payerRefNumber
		Amount:     getprice.Amount,             // TODO: user subscription amount
		Remark:     "test payment",              // TODO: user subscription remark
	})
	if err != nil {
		err := errors.ErrTelebirrConn.Wrap(err, "Error in sending init transaction request to telebirr")
		s.logger.Error(ctx, "Error sending init transaction request to telebirr", zap.Error(err))
		return err
	}
	statusCode, err := strconv.Atoi(res.Body.ResponseCode)
	if err != nil {
		s.logger.Error(ctx, fmt.Sprintf("error parsing create ddm response code. error %s", err.Error()))
		return err
	}
	if statusCode != 0 {
		err := errors.ErrTelebirrConn.Wrap(fmt.Errorf("init transaction Error:%v", statusCode),
			"Error sending init transaction request to telebirr")
		s.logger.Error(ctx, "error sending init transaction request to telebirr", zap.Error(err))
		// TODO:update payment intent status to failed
		_, errupdate := s.paymentIntent.UpdatePaymentIntent(ctx, dto.PaymentIntent{
			ID:     paymentIntent.ID,
			Status: dto.PaymentStatusFAILED,
		})
		if errupdate != nil {
			err := errors.ErrTelebirrConn.Wrap(fmt.Errorf("Error update payment intent on init transaction Error:%v",
				statusCode),
				"Error update payment intent")
			s.logger.Error(ctx, "error sending init transaction request to telebirr", zap.Error(err))
		}
		return err
	}
	return nil
}
func (s *userSubscription) ConfirmInitTransDDMCallback(ctx context.Context, res *telebirr.InitTransactionResult) error {
	paymentIntentID, err := uuid.Parse(res.Header.OriginatorConversationID)
	if err != nil {
		err = errors.ErrParsingError.Wrap(err, "error parsing Originator ConversationID")
		s.logger.Error(ctx, "error parsing Originator ConversationID", zap.Error(err))
		return err
	}
	statusCode, err := strconv.Atoi(res.Body.ResultCode)
	if err != nil {
		s.logger.Error(ctx, fmt.Sprintf("error parsing create ddm response code. error %s", err.Error()))
		return err
	}
	if statusCode != 0 {
		paymentIntent, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.PaymentIntent{
			ID:     paymentIntentID,
			Status: dto.PaymentStatusFAILED,
		})
		if err != nil {
			s.logger.Error(ctx, "error updating payment Intent to Active", zap.Error(err))
			return err
		}
		// userSubscription, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx,
		// paymentIntent.UserSubscriptionID)
		// if err != nil {
		// 	s.logger.Error(ctx, "unable to Get User Subscription", zap.Error(err))
		// 	return err
		// }
		_, err = s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
			ID:     paymentIntent.UserSubscriptionID,
			Status: dto.SubscriptionStatusFAILED,
		})
		if err != nil {
			s.logger.Error(ctx, "error updating User Subscription to Active", zap.Error(err))
			return err
		}
	}
	/*****************************************************************
	When payment completed successfully
	******************************************************************
	*/
	paymentIntent, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.PaymentIntent{
		ID:     paymentIntentID,
		Status: dto.PaymentStatusSUCCEEDED,
	})
	if err != nil {
		s.logger.Error(ctx, "error updating payment Intent to Active", zap.Error(err))
		return err
	}
	userSubscription, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx, paymentIntent.UserSubscriptionID)
	if err != nil {
		s.logger.Error(ctx, "unable to Get User Subscription", zap.Error(err))
		return err
	}
	_, err = s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:              userSubscription.ID,
		Status:          dto.SubscriptionStatusActive,
		TotalCyclesPaid: userSubscription.TotalCyclesPaid + 1,
	})
	if err != nil {
		s.logger.Error(ctx, "error updating User Subscription to Active", zap.Error(err))
		return err
	}
	//Todo: Update User subscription status to Active
	//Todo: Update Transaction status to succeeded
	//TODO: Update Payment intent status to succeeded
	//Todo: Send Successful payment completion message to Merchant website
	return nil
}
