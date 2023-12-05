package usersubscription

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"time"

	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (s *userSubscription) ConfirmCreateDDMCallback(ctx context.Context, cDDM telebirr.Result) error {
	ddmID, err := uuid.Parse(cDDM.Header.OriginatorConversationID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "error parsing Originator ConversationID")
		s.logger.Error(ctx, "error parsing Originator ConversationID", zap.Any("OriginatorConversation_id",
			cDDM.Header.OriginatorConversationID), zap.Error(err))
		return err
	}
	//nolint:nestif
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
		us, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx, dto.GetUserSubscriptionByIDParams{
			ThirdPartyID: "",
			ID:           updateUserSubPaymentMethod.UserSubscriptionID,
		})
		if err != nil {
			return err
		}
		if us.Status != constant.StatusActive {
			if _, err = s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
				ID:     updateUserSubPaymentMethod.UserSubscriptionID,
				Status: constant.StatusPending,
			}); err != nil {
				return err
			}
		}
		err = errors.ErrTelebirrError.New(cDDM.Body.ResultDesc)
		s.logger.Error(ctx,
			cDDM.Body.ResultDesc,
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
	if mandate.Status == constant.StatusActive {
		s.logger.Warn(ctx, "received create DDM notification for active user mandate",
			zap.String("mandate_id", mandate.ID.String()))
		return nil
	}
	// Get Subscription By subscriptionMethodID
	userSub, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx, mandate.PaymentMethodID)
	if err != nil {
		return err
	}

	getprice, err := s.pricePersistance.GetPriceByID(ctx, userSub.Price.ID, userSub.Customer.MerchantID)
	if err != nil {
		return err
	}

	//Create payment intent with pending status
	paymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ThirdPartyPaymentID:      userSub.ThirdPartyID,
		UserSubscriptionMethodID: mandate.PaymentMethodID,
		PaymentType:              constant.PaymentTypeRecurring,
		Amount:                   getprice.Amount,
		CallBackURL:              userSub.CallBackURL,
		ReturnURL:                userSub.ReturnURL,
		CurrencyID:               getprice.Currency.ID,
		Status:                   constant.StatusProcessing,
		BranchID:                 getprice.Product.BranchID,
		CustomerID:               userSub.Customer.ID,
		SplitBill:                constant.StatusBoolNO,
		Extra:                    userSub.Extra,
		MerchantID:               getprice.Product.MerchantID,
	})
	if err != nil {
		return err
	}
	discountvalue := decimal.NewFromInt(0)
	if userSub.DiscountID != uuid.Nil {
		discount, err := s.Discount.GetDiscountByID(ctx, getprice.Product.MerchantID, userSub.DiscountID)
		if err != nil {
			return err
		}
		discountvalue = discount.Amount
		if discount.DiscountType == constant.DiscountTypePERCENT {
			discountvalue = userSub.Price.Amount.Mul(
				discount.Amount.Div(decimal.NewFromInt(100)))
		}
	}
	//Send InitTransaction request to telebirr
	//nolint:nestif
	if _, errT := s.telebirrPlatform.InitTransDDMRequest(ctx, telebirr.DDMInitTransDDMRequest{
		ID:         paymentIntent.ID,                   // make this payment intent ID
		PayerRefNo: mandate.PayerRefID.String(),        // mandate payerRefNumber
		Amount:     getprice.Amount.Sub(discountvalue), // user subscription amount
		Remark:     "test payment",                     // user subscription remark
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
			Status:       constant.StatusFailed,
			ReasonFailed: errT.Error(),
		}); err != nil {
			return err
		}
		us, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx, dto.GetUserSubscriptionByIDParams{
			ThirdPartyID: "",
			ID:           updateUserSubPaymentMethod.UserSubscriptionID,
		})
		if err != nil {
			return err
		}
		if us.Status != constant.StatusActive {
			if _, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
				ID:     updateUserSubPaymentMethod.UserSubscriptionID,
				Status: constant.StatusPending,
			}); err != nil {
				return err
			}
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
	promise.PushJobWithLimitedCount[*telebirr.Response](ctx, s.logger, promise.RetryParams{
		InitialInterval:     time.Second * 2,
		RandomizationFactor: 0,
		Multiplier:          5,
		MaxInterval:         time.Hour * 1,
		MaxElapsedTime:      time.Hour * 24,
	},
		promise.Job[*telebirr.Response]{
			Name: fmt.Sprintf("send-DDM-query-request:%v", req.ID),
			Operation: func(ctx context.Context) (*telebirr.Response, error) {
				return s.telebirrPlatform.QueryDDMSubscription(ctx, req)
			},
			OnSuccess: func(ctx context.Context, result *telebirr.Response) error {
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

	pi, err := s.paymentIntent.GetPaymentIntentDetail(ctx, paymentIntentID, uuid.Nil)
	if err != nil {
		return err
	}

	sc := dto.SubscriptionPaymentConfirmation{
		Payment:                *pi,
		PaymentMethodName:      constant.Telebirr,
		UniqueRefNo:            res.Body.TransactionResult.TransactionID,
		PaymentProviderAccount: s.accountingParams.TelebirrCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}

	if res.Body.ResultCode != "0" {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = res.Body.ResultDesc
	}

	_, err = s.ConfirmUserSubscriptionPaymentCallBack(ctx, sc)
	if err != nil {
		return err
	}

	return nil
}

func (s *userSubscription) ConfirmCancelDDMCallback(ctx context.Context, req telebirr.Result) (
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
