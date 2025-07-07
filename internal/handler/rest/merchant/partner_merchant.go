package merchant

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/platform/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CreatePartnerMerchant
//
//	@Summary		Create partner Merchant
//	@Description	Create a new merchant with the provided details.
//	@Tags			merchants
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string							false	"merchant id"
//	@param			merchant	body		dto.CreatePartnerMerchantParams	true	"merchant detail"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.PartnerMerchant,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/create_partner_merchant [post]
//	@Router			/internal/create_partner_merchant [post]
//	@security		BearerAuth
func (m merchant) CreatePartnerMerchant(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	pMerchant := dto.CreatePartnerMerchantParams{}

	err := c.ShouldBind(&pMerchant)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		m.logger.Error(ctx, "unable to bind merchant data", zap.Error(err))

		_ = c.Error(er)

		return
	}

	mID, domain, err := utils.GetMerchantIDFromContext(c, m.contextTimeout)
	if err != nil {
		m.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	res, err := m.module.CreatePartnerMerchant(ctx, pMerchant, mID, constant.Domain(domain))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, res, nil)
}

// ApprovePartnership is used to approve partnership with parent merchant.
//
//	@Summary		Approve Partnership
//	@Description	is used to approve partnership with parent merchant.
//	@Tags			merchants
//	@Accept			json
//	@Produce		json
//	@param			merchant_id														path		string	true	"merchant id"
//	@param			partnership_id													path		string	true	"partnership id"
//	@Success		200																{boolean}	true
//	@Failure		400																{object}	doc.ErrorResponse	"invalid input"
//	@Failure		401																{object}	doc.ErrorResponse	"invalid credentials"
//	@Failure		409																{object}	doc.ErrorResponse	"already exist"
//	@Failure		500																{object}	doc.ErrorResponse	"internal server error"
//	@Router			/merchants/{merchant_id}/approve_partnership/{partnership_id}	[patch]
//	@security		BearerAuth
func (m *merchant) ApprovePartnership(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	mID, _, err := utils.GetMerchantIDFromContext(c, m.contextTimeout)
	if err != nil {
		m.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	err = m.module.ApprovePartnership(ctx, c.Param("partnership_id"), mID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, nil, nil)
}
