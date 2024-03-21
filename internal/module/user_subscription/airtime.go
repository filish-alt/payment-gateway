package usersubscription

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/airtime"
	"paymentgateway/internal/constant/state"
	"time"

	"github.com/dongri/phonenumber"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (s *userSubscription) AirtimeDataSync(ctx context.Context,
	req airtime.Envelope) error {
	// get price using the serviceID

	//check if it is subscription or unsubscription
	if req.Body.SyncOrderRelation.UpdateType == 1 {
		//subscription
		return s.AirtimeSubscribe(ctx, req)
	} else if req.Body.SyncOrderRelation.UpdateType == 2 {
		//unsubscription
		return s.AirtimeUnsubscribe(ctx, req)
	}
	return fmt.Errorf("not implemented")
}
func (s *userSubscription) AirtimeSubscribe(ctx context.Context,
	req airtime.Envelope) error {
	//Todo: get price using its serviceID
	pr, err := s.pricePersistance.GetPriceByID(ctx, dto.GetPriceParams{
		ServiceID: req.Body.SyncOrderRelation.ServiceID,
	})
	if err != nil {
		return err
	}
	cu := dto.Customer{}
	cu.MerchantID = pr.Product.MerchantID
	if req.Body.SyncOrderRelation.UserID.Type == 0 {
		phoneNum := phonenumber.Parse(req.Body.SyncOrderRelation.UserID.ID, "ET")
		if phoneNum == "" {
			return errors.ErrInvalidUserInput.New("Please provide a valid phone number")
		}
		cu.PhoneNumber = phoneNum
	} else if req.Body.SyncOrderRelation.UserID.Type == 11 {
		cu.Email = req.Body.SyncOrderRelation.UserID.ID
	}
	cust, err := s.customerPersistance.CreateCustomer(ctx, cu)
	if err != nil {
		return err
	}
	merchant, err := s.merchantPersistance.GetMerchantByID(ctx, pr.Product.MerchantID)
	if err != nil {
		return err
	}
	us, err := s.userSubscriptionPersistance.CreateUserSubscription(ctx,
		dto.CreateUserSubscription{
			Customer:     *cust,
			PriceID:      pr.ID,
			ThirdPartyID: uuid.NewString(),
			ReturnURL:    merchant.ReturnURL,
			CallBackURL:  merchant.CallbackURL,
		})
	if err != nil {
		return err
	}
	paymentMethod, err := s.paymentMethodPersistance.GetPaymentMethodByDetail(ctx, constant.Airtime)
	if err != nil {
		return err
	}
	paymentProviderConfig, ok, err := s.paymentProvider.CheckPaymentProvider(ctx,
		dto.CheckMerchantProviderConfig{
			MerchantID:        merchant.ID,
			PaymentMethodID:   paymentMethod.ID,
			PaymentMethodName: paymentMethod.Name,
		})
	if err != nil {
		return err
	}
	providerConfig := &s.airtimeConfig
	if ok {
		providerConfig, ok = paymentProviderConfig.Config.(*state.AirtimeConfig)
		if !ok {
			err = errors.ErrBadRequest.New(
				"invalid payment provider configuration")
			s.logger.Error(ctx,
				"invalid payment provider configuration",
				zap.String("payment_method", string(constant.Telebirr)),
				zap.String("merchant_id", us.Customer.MerchantID.String()),
				zap.Error(err),
			)
			return err
		}
	}
	uspm, err := s.userSubscriptionPersistance.CreateUserSubscriptionPaymentMethod(ctx,
		dto.CreateUserSubscriptionMethodsParams{
			UserSubscriptionID: us.ID,
			PaymentMethodID:    paymentMethod.ID,
			Status:             constant.StatusProcessing,
		})
	if err != nil {
		return err
	}
	config, err := s.config.GetConfig(ctx)
	if err != nil {
		return err
	}
	serviceFee := config.ServiceFee
	if !merchant.ServiceFee.IsZero() {
		serviceFee = merchant.ServiceFee
	}
	surCharge := decimal.Zero
	if us.Price.SurchargeMerchant == constant.StatusBoolNO {
		surCharge = us.Price.Amount.Mul(
			serviceFee.Div(decimal.NewFromInt(100)),
		)
	}
	//Create payment intent with pending status
	paymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx,
		dto.CreatePaymentIntent{
			ThirdPartyPaymentID:      us.ThirdPartyID,
			UserSubscriptionMethodID: uspm.ID,
			PaymentType:              constant.PaymentTypeRecurring,
			Amount:                   us.Price.Amount.Add(surCharge),
			CallBackURL:              us.CallBackURL,
			ReturnURL:                us.ReturnURL,
			CurrencyID:               us.Price.CurrencyID,
			Status:                   constant.StatusProcessing,
			CustomerID:               us.Customer.ID,
			SplitBill:                constant.StatusBoolNO,
			Extra:                    us.Extra,
			MerchantID:               us.Customer.MerchantID,
			Description:              us.Price.Description,
			ProviderCut:              decimal.NewFromInt(providerConfig.RecurringCut),
			ConfigVersion:            config.Version,
		})
	if err != nil {
		return err
	}
	smsProviderConfig, ok, err := s.paymentProvider.CheckPaymentProvider(ctx,
		dto.CheckMerchantProviderConfig{
			MerchantID:        merchant.ID,
			PaymentMethodID:   paymentMethod.ID,
			PaymentMethodName: paymentMethod.Name,
		})
	if err != nil {
		return err
	}
	smsConfig := &s.smsConfig
	if ok {
		smsConfig, ok = smsProviderConfig.Config.(*state.SMSCred)
		if !ok {
			err = errors.ErrBadRequest.New(
				"invalid sms provider configuration")
			s.logger.Error(ctx,
				"invalid sms provider configuration",
				zap.String("payment_method", string(constant.Telebirr)),
				zap.String("merchant_id", us.Customer.MerchantID.String()),
				zap.Error(err),
			)
			return err
		}
	}
	sc := dto.SubscriptionPaymentConfirmation{
		Payment:                *paymentIntent,
		PaymentMethodName:      constant.Telebirr,
		UniqueRefNo:            uuid.NewString(),
		PaymentProviderAccount: s.accountingParams.TelebirrCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}
	MSISDN := cust.PhoneNumber
	if MSISDN == "" {
		MSISDN = cust.Email
	}
	res, err := s.airtimeplatform.AirtimeChargeRequest(ctx,
		airtime.AirtimeChargeRequest{
			ServiceID:        pr.ServiceID,
			MSISDN:           MSISDN,
			Currency:         pr.Currency.Code,
			Amount:           pr.Amount,
			AcknowledgmentID: us.ThirdPartyID,
		}, providerConfig)
	if err != nil {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = res.Body.Text
		sms := dto.SMS{
			To: us.Customer.PhoneNumber,
			Text: fmt.Sprintf(`Dear Customer, your payment is not successful for %s`,
				pr.Name),
			Description: constant.AIRTIMEFailedPaymentSMS,
		}
		err = s.sms.Send(ctx, sms, smsConfig)
		if err != nil {
			return err
		}
	}
	_, Ok, err := s.paymentProvider.CheckPaymentProvider(ctx,
		dto.CheckMerchantProviderConfig{
			MerchantID:        merchant.ID,
			PaymentMethodID:   paymentMethod.ID,
			PaymentMethodName: paymentMethod.Name,
		})
	if err != nil {
		return err
	}

	if Ok {
		account, err := s.accounting.GetAccount(ctx, paymentIntent.MerchantID)
		if err != nil {
			return err
		}
		sc.MerchantProviderAccount = account.TelebirrAccountIn
	}

	if _, err = s.ConfirmUserSubscriptionPaymentCallBack(ctx, sc); err != nil {
		return err
	}
	//Todo: send a notification to the MSISDN and the merchant to update the subscription status
	sms := dto.SMS{
		To: us.Customer.PhoneNumber,
		Text: fmt.Sprintf(`Dear Customer, you have successfully subscribed to %s, 
		effective from %s. The price of the service will be %s birr`,
			pr.Name, us.TrialStart, pr.Amount),
		Description: constant.AIRTIMEFirstPaymentSMSNotification,
	}
	err = s.sms.Send(ctx, sms, smsConfig)
	if err != nil {
		return err
	}
	return nil
}
func (s *userSubscription) AirtimeUnsubscribe(ctx context.Context, req airtime.Envelope) error {
	pr, err := s.pricePersistance.GetPriceByID(ctx, dto.GetPriceParams{
		ServiceID: req.Body.SyncOrderRelation.ServiceID,
	})
	if err != nil {
		return err
	}
	cu, err := s.customerPersistance.GetCustomerByPhoneNum(ctx, req.Body.SyncOrderRelation.UserID.ID)
	if err != nil {
		return err
	}
	us, ok, err := s.userSubscriptionPersistance.CheckIfCustomerHaveSubscription(ctx,
		dto.GetUserSubscriptionByCustomerIDandProductIDParams{
			CustomerID: cu.ID,
			ProductID:  pr.ProductID,
			PriceID:    pr.ID,
		})
	if err != nil {
		return err
	}
	if !ok {
		return errors.ErrBadRequest.New("customer does not have subscription")
	}
	uspm, err := s.userSubscriptionPersistance.GetUserSubscriptionMethodByUserSubIDandStatus(ctx,
		dto.GetusersubscriptionMethodsParams{
			UserSubscriptionID: us.ID,
			Status:             constant.StatusActive,
		})
	if err != nil {
		return err
	}
	paymentMethod, err := s.paymentMethodPersistance.GetPaymentMethodByDetail(ctx, constant.Airtime)
	if err != nil {
		return err
	}
	s.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx, dto.UpdateUserSubscriptionMethodsParams{
		ID:           uspm.ID,
		Status:       constant.StatusCancelled,
		ReasonFailed: req.Body.SyncOrderRelation.Text,
	})
	s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:     us.ID,
		Status: constant.StatusCancelled,
	})
	smsProviderConfig, ok, err := s.paymentProvider.CheckPaymentProvider(ctx,
		dto.CheckMerchantProviderConfig{
			MerchantID:        pr.Product.MerchantID,
			PaymentMethodID:   paymentMethod.ID,
			PaymentMethodName: paymentMethod.Name,
		})
	if err != nil {
		return err
	}
	smsConfig := &s.smsConfig
	if ok {
		smsConfig, ok = smsProviderConfig.Config.(*state.SMSCred)
		if !ok {
			err = errors.ErrBadRequest.New(
				"invalid sms provider configuration")
			s.logger.Error(ctx,
				"invalid sms provider configuration",
				zap.String("payment_method", string(constant.Telebirr)),
				zap.String("merchant_id", us.Customer.MerchantID.String()),
				zap.Error(err),
			)
			return err
		}
	}
	sms := dto.SMS{
		To: cu.PhoneNumber,
		Text: fmt.Sprintf(`Dear Customer, you have successfully unsubscribed from %s.
		 No more service will be delivered via our portal. Thank You!`, pr.Name),
		Description: constant.AIRTIMEUnsubscriptionSMS,
	}
	s.sms.Send(ctx, sms, smsConfig)
	return nil
}
