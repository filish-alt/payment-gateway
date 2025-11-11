package paymentintent

import (
	"context"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type paymentIntent struct {
	logger         logit.Logger
	module         module.PaymentIntent
	contextTimeout time.Duration
}

func Init(logger logit.Logger,
	module module.PaymentIntent,
	contextTimeout time.Duration) rest.PaymentIntent {
	return &paymentIntent{
		logger:         logger,
		module:         module,
		contextTimeout: contextTimeout,
	}
}

// InitPaymentIntent
//
//	@Summary		Initiate payment
//	@Description	Initiate a new payment intent
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			payment_intent	body		dto.InitPaymentIntent												true	"Payment Intent Details"
//	@param			merchant_id		path		string																false	"merchant id"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.PaymentIntent,meta_data=interface{}}	"Payment Intent Details"
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse													"bad request"
//	@Router			/merchants/{merchant_id}/payment-intents [post]
//	@Router			/internal/payment-intents [post]
//	@security		BearerAuth
func (p *paymentIntent) InitPaymentIntent(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	var paymentIntent dto.InitPaymentIntent

	err := c.ShouldBindJSON(&paymentIntent)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		p.logger.Error(ctx, "unable to bind payment intent", zap.Error(err))

		_ = c.Error(er)

		return
	}

	mID, _, err := utils.GetMerchantIDFromContext(c, p.contextTimeout)
	if err != nil {
		p.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	payment, err := p.module.InitPaymentIntent(ctx, mID, paymentIntent)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, payment, nil)
}

// InitPaymentIntentForUser
//
//	@Summary		Initiate payment (user)
//	@Description	Initiate a new one-time payment intent by a logged-in user for a specific merchant
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			payment_intent	body		dto.InitUserPaymentIntent											true	"User Payment Intent Details"
//	@Success		201				{object}	doc.SuccessResponse{data=dto.PaymentIntent,meta_data=interface{}}	"Payment Intent Details"
//	@Failure		400,401,500		{object}	doc.ErrorResponse													"bad request"
//	@Router			/payment-intents [post]
//	@security		BearerAuth
func (p *paymentIntent) InitPaymentIntentForUser(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	var req dto.InitUserPaymentIntent
	if err := c.ShouldBindJSON(&req); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		p.logger.Error(ctx, "unable to bind user payment intent", zap.Error(err))
		_ = c.Error(er)

		return
	}

	// Get user info from context
	userInfo, ok := utils.GetUserFromContext(ctx)
	if !ok {
		er := errors.ErrAuthError.New("user not authenticated")
		p.logger.Error(ctx, "user not authenticated for user-initiated payment", zap.Error(er))
		_ = c.Error(er)

		return
	}

	payment, err := p.module.InitPaymentIntent(ctx, req.MerchantID, dto.InitPaymentIntent{
		Amount:      req.Amount,
		CurrencyID:  req.CurrencyID,
		ReturnURL:   req.ReturnURL,
		Description: req.Description,
		Extra:       req.Extra,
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

	response.SendSuccessResponse(c, http.StatusCreated, payment, nil)
}

func (p *paymentIntent) EnatBankWebPaymentNotification(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	enatResponse := &enatbank.WebPayConfirmation{}

	err := c.ShouldBindJSON(enatResponse)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "EnatBankWebPaymentNotification Invalid Binding Error")
		p.logger.Error(ctx, "error reading enat bank request body", zap.Error(err))
		_ = c.Error(err)

		return
	}

	_, err = p.module.EnatbankCallBackNotification(ctx, *enatResponse)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, nil, nil)
}

// ConfirmPaymentIntent
//
//	@Summary		Confirm payment
//	@Description	Confirm payment Request
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			payment_confirmation	body		dto.ConfirmPaymentIntent	true	"Payment Confirmation Details"
//
//	@param			id						path		string						false	"payment intent id"
//	@Success		200						{object}	doc.SuccessResponse{data=interface{},meta_data=interface{}}
//	@Failure		400,401,500,404			{object}	doc.ErrorResponse	"bad request"
//	@Router			/checkout/payment-intents/{id}/confirm [post]
//	@Router			/internal/payment-intents/{id}/confirm [post]
func (p *paymentIntent) ConfirmPaymentIntent(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	var confirmPayment dto.ConfirmPaymentIntent

	err := c.ShouldBind(&confirmPayment)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		p.logger.Error(ctx, "unable to bind payment intent", zap.Error(err))

		_ = c.Error(er)

		return
	}

	paymentConfirmation, err := p.module.ConfirmPaymentIntent(ctx, c.Param("id"), confirmPayment)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, paymentConfirmation, nil)
}

// GetPaymentIntentDetailByID
//
//	@Summary		get payment intent detail
//	@Description	get payment intent Detail information by ID
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			id				path		string																true	"Payment Intent id"
//	@param			merchant_id		path		string																false	"merchant id"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.PaymentIntent,meta_data=interface{}}	"Payment Intent Details"
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse													"bad request"
//	@Router			/merchants/{merchant_id}/payment-intents/{id} [get]
//	@Router			/system/payment-intents/{id} [get]
//	@Router			/internal/payment-intents/{id} [get]
//	@Router			/checkout/payment-intents/{id} [get]
//	@security		BearerAuth
func (p *paymentIntent) GetPaymentIntentDetailByID(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	mID, _, err := utils.GetMerchantIDFromContext(c, p.contextTimeout)
	if err != nil {
		p.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	payment, err := p.module.GetPaymentIntentDetailByID(ctx, c.Param("id"), mID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, payment, nil)
}

// GetPaymentList
//
//	@Summary		Get List of payments
//	@Description	Retrieve a list of payments.
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string																	false	"merchant id"
//	@param			filter_param	query		doc.PgnFltQueryParams													false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.PaymentIntent,meta_data=doc.MetaData}	//nolint:lll
//	@Failure		400,401,500		{object}	doc.ErrorResponse														"bad request"
//	@Router			/merchants/{merchant_id}/payment-intents [get]
//	@Router			/system/payment-intents [get]
//	@Router			/internal/payment-intents [get]
//	@security		BearerAuth
func (p *paymentIntent) GetPaymentList(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind payment filter param data")
		p.logger.Error(ctx, "unable to bind payment filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, domain, err := utils.GetMerchantIDFromContext(c, p.contextTimeout)
	if err != nil {
		p.logger.Error(ctx, "unable to get merchant id from context",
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
		p.logger.Error(ctx, "unable to add merchant filter to param",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, metadata, err := p.module.GetPaymentList(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}

// ListPaymentIntentsWithDetails
//
//	@Summary		Get payment intents with comprehensive details for a user
//	@Description	Retrieve a list of payment intents with all related entities (user-centric view)
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			filter_param	query		doc.PgnFltQueryParams	false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.PaymentIntentWithDetails,meta_data=doc.MetaData}
//	@Failure		400,401,500		{object}	doc.ErrorResponse	"bad request"
//	@Router			/users/transactions [get]
//	@security		BearerAuth
func (p *paymentIntent) ListPaymentIntentsWithDetails(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind payment filter param data")
		p.logger.Error(ctx, "unable to bind payment filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, metadata, err := p.module.ListPaymentIntentsWithDetails(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}

// ValidateCustomer
//
//	@Summary		Validate customer consent
//	@Description	Validate customer consent
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			validate_customer_consent	body	dto.ValidateCustomerConsent	true	"Customer Consent Details"
//	@param			id							path	string						false	"payment intent id"
//	@Success		200
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse
//	@Router			/checkout/payment-intents/{id}/validate-customer [post]
func (p *paymentIntent) ValidateCustomer(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	var customerConsent dto.ValidateCustomerConsent

	err := c.ShouldBindJSON(&customerConsent)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		p.logger.Error(ctx, "unable to bind payment intent", zap.Error(err))

		_ = c.Error(er)

		return
	}

	err = p.module.ValidateCustomer(ctx, c.Param("id"), customerConsent)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, nil, nil)
}

// GetTransactionSummary
//
//	@Summary		Compare Transaction Summary Between Two Periods
//	@Description	Returns transaction summaries for two different periods based on comparedBy (DAY, MONTH, YEAR)
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@Param			compared_by		query		string	true	"Comparison frequency: DAY, MONTH, YEAR"
//	@Param			start_date1		query		string	true	"Start time for first period (ISO 8601 format)"
//	@Param			payment_type	query		string	false	"Payment type payment type: ONETIIME, RECURRING, BILLER"
//	@Param			end_date1		query		string	true	"End time for first period (ISO 8601 format)"
//	@Param			start_date2		query		string	true	"Start time for second period (ISO 8601 format)"
//	@Param			end_date2		query		string	true	"End time for second period (ISO 8601 format)"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.TransactionSummaryComparisonResponse}
//	@Failure		400,401,500		{object}	doc.ErrorResponse
//	@Router			/merchants/{merchant_id}/transactions/summary [get]
//	@Security		BearerAuth
func (p *paymentIntent) GetTransactionSummary(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	var req dto.TransactionComparisonSummaryRequest

	err := c.ShouldBindQuery(&req)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind transaction summary param data")
		p.logger.Error(ctx, "unable to bind transaction summary param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, _, err := utils.GetMerchantIDFromContext(c, p.contextTimeout)
	if err != nil {
		p.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	result, err := p.module.GetTransactionSummary(ctx, req, mID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, result, nil)
}

// GetPaymentTypeSummaryByMerchant
//
//	@Summary		Get payment type summary
//	@Description	Returns payment type distribution summary for a merchant
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string	true	"merchant id"
//	@Param			start_date	query		string	true	"Current window start (RFC3339)"
//	@Param			end_date	query		string	true	"Current window end (RFC3339)"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.PaymentTypeSummaryByMerchantResponse,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/payments/summary [get]
//	@Security		BearerAuth
func (p *paymentIntent) GetPaymentTypeSummaryByMerchant(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	merchantID := c.Param("merchant_id")

	var q dto.PaymentTypeSummaryByMerchantQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		er := errors.ErrBadRequest.Wrap(err, "invalid query parameters")
		p.logger.Error(ctx, "query binding failed", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, err := p.module.GetPaymentTypeSummaryByMerchant(ctx, merchantID, q)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// GetSplitDashboard
//
//	@Summary		Get split dashboard
//	@Description	Returns graph entries, summary, and active sub-merchants for a merchant
//	@Tags			Split Dashboard
//	@Accept			json
//	@Produce		json
//	@Param			period_type		query		string	true	"Comparison period type (DAY, WEEK, MONTH)"
//	@Param			current_start	query		string	true	"Start date of the current period (ISO 8601 format)"
//	@Param			current_end		query		string	true	"End date of the current period (ISO 8601 format)"
//	@Param			previous_start	query		string	true	"Start date of the previous period (ISO 8601 format)"
//	@Param			previous_end	query		string	true	"End date of the previous period (ISO 8601 format)"
//	@Success		200				{object}	dto.SplitDashboardResponse
//	@Failure		400,401,500		{object}	doc.ErrorResponse
//	@Router			/merchants/{merchant_id}/split-bill/summary [get]
//	@Security		BearerAuth
func (p *paymentIntent) GetSplitDashboard(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	var req dto.SplitDashboardQuery

	err := c.ShouldBindQuery(&req)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind split dasboard param data")
		p.logger.Error(ctx, "unable to bind split dasboard param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, _, err := utils.GetMerchantIDFromContext(c, p.contextTimeout)
	if err != nil {
		p.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	result, err := p.module.GetSplitDashboard(ctx, mID, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, result, nil)
}

// USSDPushCallbackNotification
//
//	@Summary		USSD Push Payment Callback
//	@Description	USSD Push Payment Callback Notification (SOAP XML format)
//	@Tags			payments
//	@Accept			xml
//	@Produce		json
//	@param			payload			body		telebirr.USSDPushResult	true	"USSD Push SOAP callback payload"
//	@Success		200				{object}	doc.SuccessResponse{data=interface{},meta_data=interface{}}
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse
//	@Router			/ussdpush/callback [post]
func (p *paymentIntent) USSDPushCallbackNotification(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	// Parse SOAP XML callback
	var soapCallback telebirr.USSDPushResult
	if err := c.ShouldBindXML(&soapCallback); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid SOAP callback payload")
		p.logger.Error(ctx, "unable to bind USSD Push SOAP callback", zap.Error(err))

		_ = c.Error(er)

		return
	}

	err := p.module.USSDPushCallbackNotification(ctx, telebirr.USSDPushCallbackRequest{
		OriginatorConversationID: soapCallback.Body.Result.Header.OriginatorConversationID,
		ConversationID:           soapCallback.Body.Result.Header.ConversationID,
		ResultType:               soapCallback.Body.Result.Body.ResultType,
		ResultCode:               soapCallback.Body.Result.Body.ResultCode,
		ResultDesc:               soapCallback.Body.Result.Body.ResultDesc,
		TransactionID:            soapCallback.Body.Result.Body.TransactionResult.TransactionID,
	})

	var soapResponse *telebirr.USSDPushCallbackAck

	if err != nil {
		p.logger.Error(ctx, "USSD Push callback processing failed", zap.Error(err))

		soapResponse = telebirr.BuildFailureCallbackAck()
	} else {
		soapResponse = telebirr.BuildSuccessCallbackAck()
	}

	c.Header("Content-Type", "text/xml; charset=utf-8")
	c.XML(http.StatusOK, soapResponse)
}

// ListPaymentIntentsWithDetails
//
//	@Summary		Get payment intents with comprehensive details for a merchant
//	@Description	Retrieve a list of payment intents with all related entities (merchant view)
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string					false	"merchant id"
//	@param			filter_param	query		doc.PgnFltQueryParams	false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.PaymentIntentWithDetails,meta_data=doc.MetaData}
//	@Failure		400,401,500		{object}	doc.ErrorResponse
//	@Router			/merchants/{merchant_id}/list/transactions [get]
//	@Router			/system/list/transactions [get]
//	@Router			/internal/list/transactions [get]
//	@security		BearerAuth
func (p *paymentIntent) ListPaymentIntentsWithDetailsMerchant(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind payment filter param data")
		p.logger.Error(ctx, "unable to bind payment filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, domain, err := utils.GetMerchantIDFromContext(c, p.contextTimeout)
	if err != nil {
		p.logger.Error(ctx, "unable to get merchant id from context", zap.Error(err))
		_ = c.Error(err)

		return
	}

	param, err = utils.AddMerchantFilterToParam(param, mID, domain,
		utils.FilterableFlags{
			Merchant: true,
			Internal: true,
		})
	if err != nil {
		p.logger.Error(ctx, "unable to add merchant filter to param",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, metadata, err := p.module.ListPaymentIntentsWithDetailsMerchant(ctx, mID, param)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}
