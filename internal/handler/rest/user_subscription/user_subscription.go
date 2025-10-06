package usersubscription

import (
	"context"
	"fmt"
	"net/http"

	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/dongri/phonenumber"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CreateUserSubscription
//
//	@Summary		Create User Subscription
//	@Description	Create a new subscription for a user.
//	@Tags			user-subscriptions
//	@Accept			json
//	@Produce		json
//	@param			subscriptions	body		dto.CreateUserSubscription	true	"user subscrption detail"
//	@Success		201				{object}	doc.SuccessResponse{data=dto.UserSubscription,meta_data=interface{}}
//	@Failure		400,401,500		{object}	doc.ErrorResponse	"bad request"
//	@Router			/internal/subscriptions [post]
//	@security		BearerAuth
func (s *userSubscription) CreateUserSubscription(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()

	userSubscription := dto.CreateUserSubscription{}

	err := c.ShouldBind(&userSubscription)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		s.logger.Error(ctx, "unable to bind user subscription data", zap.Error(err))

		_ = c.Error(er)

		return
	}

	merchant, ok := ctx.Value("x-merchant").(dto.Merchant)
	if !ok {
		err := errors.ErrInternalServerError.New("unable to parse merchant")

		s.logger.Error(ctx, "unable to parse merchant")

		_ = c.Error(err)

		return
	}

	data, err := s.module.CreateUserSubscription(ctx, merchant.ID, userSubscription)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
}

// CheckoutSubscription
//
//	@Summary		Checkout Subscription
//	@Description	Initiate the checkout process for a subscription using the specified payment method and platform.
//	@Tags			user-subscriptions
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string						false	"merchant id"
//	@param			id				path		string						false	"subscription id"
//	@param			subscription	body		dto.CheckoutSubscription	true	"user subscrption detail"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.UserSubscription,meta_data=interface{}}
//	@Failure		400,401,500		{object}	doc.ErrorResponse	"bad request"
//	@Router			/internal/subscriptions/{id}/checkout [post]
//	@Router			/checkout/subscriptions/{id}/checkout [post]
//	@Router			/subscriptions/{id}/checkout [post]
//	@security		BearerAuth
func (s *userSubscription) CheckoutSubscription(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()

	param := dto.CheckoutSubscription{}

	if err := c.ShouldBind(&param); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		s.logger.Error(ctx, "unable to bind user subscription data", zap.Error(err))

		_ = c.Error(er)

		return
	}

	data, err := s.module.CheckoutSubscription(ctx, c.Param("id"), param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
}

func (s *userSubscription) EnatbankCallBackNotification(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()

	subPayment := enatbank.SubscriptionConfirmationResponse{}

	err := c.ShouldBindJSON(&subPayment)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "Enat bank Error parsing subscription confirmation")
		s.logger.Error(ctx, "Error parsing subscription confirmation", zap.Error(err))
		_ = c.Error(er)

		return
	}

	confirm, err := s.module.ConfirmCallBack(ctx, subPayment)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, confirm, nil)
}

// GetUserSubscription
//
//	@Summary		Get User Subscription
//	@Description	Retrieve details of a user's subscription.
//	@Tags			user-subscriptions
//	@Accept			json
//	@Produce		json
//	@Success		200			{object}	doc.SuccessResponse{data=dto.UserSubscriptionDetail,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/subscriptions/{id} [get]
//	@Router			/checkout/subscriptions/{id} [get]
//	@Router			/internal/subscriptions/{id} [get]
//	@security		BearerAuth
func (s *userSubscription) GetUserSubscription(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()

	userSubscription, err := s.module.GetUserSubscription(ctx, c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, userSubscription, nil)
}

// CancelUserSubscription
//
//	@Summary		Cancel Subscription
//	@Description	Cancel an active subscription.
//	@Tags			user-subscriptions
//	@Accept			json
//	@Produce		json
//	@param			X-Device-Fingerprint	header		string						false	"Unique device fingerprint or id"
//	@param			merchant_id				path		string						false	"merchant id"
//	@param			id						path		string						false	"subscription id"
//	@param			subscription			body		dto.CancelUserSubscriptions	true	"cancel user subscrption detail"
//	@Success		200						{object}	doc.SuccessResponse{data=dto.UserSubscription,meta_data=interface{}}
//	@Failure		400,401,500,404			{object}	doc.ErrorResponse	"bad request"
//	@Router			/subscriptions/{id}/cancel [patch]
//	@Router			/internal/subscriptions/{id}/cancel [patch]
//	@Router			/merchants/{merchant_id}/subscriptions/{id}/cancel [patch]
//	@security		BearerAuth
func (s *userSubscription) CancelUserSubscription(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()

	req := &dto.CancelUserSubscriptions{}

	err := c.ShouldBindJSON(req)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "Error parsing cancel subscription request body")
		s.logger.Error(ctx, "Error parsing cancel subscription request body", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, domain, err := utils.GetMerchantIDFromContext(c, s.contextTimeout)
	if err != nil {
		s.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	userSubscriptiondetail, err := s.module.CancelSubscription(ctx, *req, c.Param("id"), mID, domain)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, userSubscriptiondetail, nil)
}

// GetListOfUserSubscriptions
//
//	@Summary		Get List of user subscriptions
//	@Description	Retrieve a list of user subscriptions.
//	@Tags			user-subscriptions
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string					false	"merchant id"
//	@param			filter_param	query		doc.PgnFltQueryParams	false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.UserSubscriptionDetail,meta_data=doc.MetaData}
//	@Failure		400,401,500		{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/subscriptions [get]
//	@Router			/internal/subscriptions [get]
//	@Router			/system/subscriptions [get]
//	@security		BearerAuth
func (s *userSubscription) GetListOfUserSubscriptions(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind filter param data")
		s.logger.Error(ctx, "unable to bind filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, domain, err := utils.GetMerchantIDFromContext(c, s.contextTimeout)
	if err != nil {
		s.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	param, err = utils.AddMerchantFilterToParam(param, mID, domain,
		utils.FilterableFlags{
			Merchant: true,
			Internal: true,
		})
	if err != nil {
		s.logger.Error(ctx, "unable to add merchant filter to param",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	result, metadata, err := s.module.GetListOfUserSubscriptions(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, result, metadata)
}

// GetListOfCustomerSubscriptions
//
//	@Summary		Get List of customer subscriptions
//	@Description	Retrieve a list of customer subscriptions.
//	@Tags			user-subscriptions
//	@Accept			json
//	@Produce		json
//	@param			X-Device-Fingerprint	header		string					true	"Unique device fingerprint or id"
//	@param			filter_param			query		doc.PgnFltQueryParams	false	"filters"
//	@Success		200						{object}	doc.SuccessResponse{data=[]dto.UserSubscriptionDetail,meta_data=doc.MetaData}
//	@Failure		400,401,500				{object}	doc.ErrorResponse	"bad request"
//	@Router			/subscriptions [get]
//	@security		BearerAuth
func (s *userSubscription) GetListOfCustomerSubscriptions(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind filter param data")
		s.logger.Error(ctx, "unable to bind filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user sso id not found")
		s.logger.Error(ctx, "user sso id not found", zap.Error(err))
		_ = c.Error(err)

		return
	}

	parsedPhone := phonenumber.Parse(user.Phone, "ET")
	if param.Filter != "" {
		param.Filter = pagewave.AddFilter(param.Filter, "customer_phone_number", "=", `"`+parsedPhone+`"`)
	} else {
		param.Filter = pagewave.CreateFilter("customer_phone_number", "=", parsedPhone)
	}

	result, metadata, err := s.module.GetListOfUserSubscriptions(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, result, metadata)
}

// CreateInAppSubscription
//
//	@Summary		Create In-App Subscription
//	@Description	Create a new subscription initiated from the mobile app.
//	@Tags			user-subscriptions
//	@Accept			json
//	@Produce		json
//	@Param			subscription	body		dto.CreateInAppSubscription	true	"Subscription details"
//	@Success		201				{object}	doc.SuccessResponse{data=dto.UserSubscription,meta_data=interface{}}
//	@Failure		400,401,500		{object}	doc.ErrorResponse	"Bad Request / Unauthorized / Internal Server Error"
//	@Router			/subscriptions/in-app [post]
//	@Security		BearerAuth
func (s *userSubscription) CreateInAppSubscription(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()

	userSubscription := dto.CreateInAppSubscription{}

	err := c.ShouldBind(&userSubscription)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		s.logger.Error(ctx, "unable to bind user subscription data", zap.Error(err))

		_ = c.Error(er)

		return
	}

	// Get user info from context
	userInfo, ok := utils.GetUserFromContext(ctx)
	if !ok {
		er := errors.ErrAuthError.New("user not authenticated")
		s.logger.Error(ctx, "user not authenticated for user-initiated payment", zap.Error(er))
		_ = c.Error(er)

		return
	}

	data, err := s.module.CreateUserSubscription(ctx, userSubscription.MerchantID, dto.CreateUserSubscription{
		ReturnURL: userSubscription.ReturnURL,
		PriceID:   userSubscription.PriceID,
		Extra:     userSubscription.Extra,
		Customer: dto.Customer{
			FullName:    fmt.Sprintf("%s %s", userInfo.FirstName, userInfo.LastName),
			PhoneNumber: userInfo.Phone,
			Email:       userInfo.Email,
		},
	})
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
}
