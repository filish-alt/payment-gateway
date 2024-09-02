package merchant

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CreatepartenerMerchant
//
//	@Summary		Create partener Merchant
//	@Description	Create a new merchant with the provided details.
//	@Tags			merchants
//	@Accept			json
//	@Produce		json
//	@param			merchant	body		dto.CreatePartnerMerchantparams	true	"merchant detail"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.PartnerMerchant,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/create_partner_merchant [post]
//	@security		BearerAuth
func (m merchant) CreatePartnerMerchant(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	pMerchant := dto.CreatePartnerMerchantparams{}
	err := c.ShouldBind(&pMerchant)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		m.logger.Error(ctx, "unable to bind merchant data", zap.Error(err))

		_ = c.Error(er)
		return
	}
	mID := ""
	if domain, ok := ctx.Value("x-domain").(string); ok {
		switch domain {
		case string(constant.Merchant):
			mID, ok = ctx.Value("x-tenant").(string)
			if !ok {
				err = errors.ErrInvalidUserInput.New(
					"invalid merchant id, it should be type of string")
				_ = c.Error(err)
				return
			}
		case string(constant.User):
			merchant, ok := ctx.Value("x-merchant").(dto.Merchant)
			if !ok {
				err = errors.ErrInvalidUserInput.New("invalid merchant id, it should be type of dto.Merchant")
				_ = c.Error(err)
				return
			}

			mID = merchant.ID.String()
		}
	}
	merchant, err := m.module.CreateMerchant(ctx, dto.Merchant{
		Name:         pMerchant.Name,
		Email:        pMerchant.Email,
		PhoneNumber:  pMerchant.PhoneNumber,
		Address:      pMerchant.Address,
		MerchantName: pMerchant.MerchantName,
		TINNumber:    pMerchant.TINNumber,
	})
	if err != nil {
		_ = c.Error(err)
		return
	}
	res, err := m.module.CreatepartenerMerchant(ctx, dto.CreatePartnerMerchant{
		ThirdPartyID:         pMerchant.ThirdPartyID,
		PartnerID:            merchant.ID,
		AmountType:           pMerchant.AmountType,
		Amount:               pMerchant.Amount,
		PaymentDelayInterval: pMerchant.PaymentDelayInterval,
	}, mID)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusCreated, res, nil)
}
