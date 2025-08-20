package paymentlink

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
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

type paymentLink struct {
	contextTimeout    time.Duration
	paymentLinkModule module.PaymentLink
	log               logit.Logger
}

func Init(paymentLinkModule module.PaymentLink, log logit.Logger, timeout time.Duration) rest.PaymentLink {
	return &paymentLink{
		contextTimeout:    timeout,
		paymentLinkModule: paymentLinkModule,
		log:               log,
	}
}

// CreatePaymentLink
//
//	@Summary		Create Payment Link
//	@Description	Create a new Payment Link.
//	@Tags			paymentlink
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string						true	"merchant id"
//	@param			paymentlink	body		dto.CreatePaymentLinkInput	true	"paymentlink detail"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.PaymentLink,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/paymentlink [post]
//	@security		BearerAuth
func (p *paymentLink) CreatePaymentLink(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	payment := dto.CreatePaymentLinkInput{}

	err := c.ShouldBind(&payment)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind create payment link data")
		p.log.Error(ctx, "unable to bind create  payment link data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, _, err := utils.GetMerchantIDFromContext(c, p.contextTimeout)
	if err != nil {
		p.log.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	result, err := p.paymentLinkModule.CreatePaymentLink(ctx, mID, payment)
	if err != nil {
		_ = c.Error(err)
		return
	}
		

	response.SendSuccessResponse(c, http.StatusCreated, result, nil)
}

// GetPaymentLinkByID
//
//	@Summary		Get payment link by ID
//	@Description	Get payment link details by ID
//	@Tags			payment-links
//	@Accept			json
//	@Produce		json
//	@param			id				path		string										true	"Payment Link ID"
//	@param			merchant_id		path		string										false	"merchant id"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.PaymentLink}	"Payment Link Details"
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse							"bad request"
//	@Router			/merchants/{merchant_id}/payment-links/{id} [get]
//	@security		BearerAuth
func (p *paymentLink) GetPaymentLinkByID(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	mID, _, err := utils.GetMerchantIDFromContext(c, p.contextTimeout)
	if err != nil {
		p.log.Error(ctx, "unable to get merchant id from context", zap.Error(err))
		_ = c.Error(err)

		return
	}

	linkID := c.Param("id")

	paymentLink, err := p.paymentLinkModule.GetPaymentLinkByID(ctx, linkID, mID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, paymentLink, nil)
}

// GetPaymentLinksByMerchant
//
//	@Summary		Get payment links for merchant
//	@Description	Retrieve a list of payment links for a merchant
//	@Tags			payment-links
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string					false	"merchant id"
//	@param			filter_param	query		doc.PgnFltQueryParams	false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.PaymentLink}
//	@Failure		400,401,500		{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/payment-links [get]
//	@security		BearerAuth
func (p *paymentLink) GetPaymentLinksByMerchant(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind payment link filter param data")
		p.log.Error(ctx, "unable to bind payment link filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, domain, err := utils.GetMerchantIDFromContext(c, p.contextTimeout)
	if err != nil {
		p.log.Error(ctx, "unable to get merchant id from context", zap.Error(err))
		_ = c.Error(err)
		return
	}
	param, err = utils.AddMerchantFilterToParam(param, mID, domain,
		utils.FilterableFlags{
			Merchant: true,
			Internal: true,
		})
	if err != nil {
		p.log.Error(ctx, "unable to add merchant filter to param",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, metadata, err := p.paymentLinkModule.GetPaymentLinksByMerchant(ctx, mID, param)
	if err != nil {
		_ = c.Error(err)
		return
	}
	

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}

// UpdatePaymentLink
//
//	@Summary		Update payment link
//	@Description	Update an existing payment link
//	@Tags			payment-links
//	@Accept			json
//	@Produce		json
//	@param			id				path		string										true	"Payment Link ID"
//	@param			merchant_id		path		string										false	"merchant id"
//	@param			payment_link	body		dto.UpdatePaymentLink						true	"Payment Link Update Details"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.PaymentLink}	"Payment Link updated successfully"
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse							"bad request"
//	@Router			/merchants/{merchant_id}/payment-links/{id} [put]
//	@security		BearerAuth
func (p *paymentLink) UpdatePaymentLink(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	var updatePaymentLink dto.UpdatePaymentLink

	err := c.ShouldBindJSON(&updatePaymentLink)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		p.log.Error(ctx, "unable to bind payment link update", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, _, err := utils.GetMerchantIDFromContext(c, p.contextTimeout)
	if err != nil {
		p.log.Error(ctx, "unable to get merchant id from context", zap.Error(err))
		_ = c.Error(err)

		return
	}

	linkID := c.Param("id")

	updatedLink, err := p.paymentLinkModule.UpdatePaymentLink(ctx, linkID, mID, updatePaymentLink)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, updatedLink, nil)
}

// GetPaymentLinkByShortCode (Public endpoint for customers)
//
//	@Summary		Get payment link by short code
//	@Description	Get payment link details by short code for customer checkout
//	@Tags			payment-links
//	@Accept			json
//	@Produce		json
//	@param			code		path		string											true	"Payment Link Short Code"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.PaymentLinkDetail}	"Payment Link Details"
//	@Failure		400,500,404	{object}	doc.ErrorResponse								"bad request"
//	@Router			/checkout/payment-links/{code} [get]
func (p *paymentLink) GetPaymentLinkByShortCode(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	shortCode := c.Param("code")

	paymentLinkDetail, err := p.paymentLinkModule.GetPaymentLinkByShortCode(ctx, shortCode)
	if err != nil {
		_ = c.Error(err)
		return
	}
	resJSON, err := json.MarshalIndent(paymentLinkDetail, "", "  ")   
	 if err != nil {
        fmt.Printf("Failed to marshal response: %v", err)    } else {
        fmt.Printf("Split Dashboard Response:\n%s", string(resJSON))    }

	response.SendSuccessResponse(c, http.StatusOK, paymentLinkDetail, nil)
}

// InitiatePaymentFromLink
//
//	@Summary		Initiate payment from link
//	@Description	Start payment process from a payment link
//	@Tags			payment-links
//	@Accept			json
//	@Produce		json
//	@param			code			path		string										true	"Payment Link Short Code"
//	@param			checkout_data	body		dto.PaymentLinkCheckout						true	"Customer checkout details"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.PaymentIntent}	"Payment initiated successfully"
//	@Failure		400,500,404		{object}	doc.ErrorResponse							"bad request"
//	@Router			/checkout/payment-links/{code}/initiate [post]
func (p *paymentLink) InitiatePaymentFromLink(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	var checkoutData dto.PaymentLinkCheckout

	err := c.ShouldBindJSON(&checkoutData)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		p.log.Error(ctx, "unable to bind checkout data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	shortCode := c.Param("code")

	paymentIntent, err := p.paymentLinkModule.InitiatePaymentFromLink(ctx, shortCode, checkoutData)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, paymentIntent, nil)
}
