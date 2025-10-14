package merchant

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"go.uber.org/zap"
)

type merchant struct {
	logger         logit.Logger
	module         module.Merchant
	contextTimeout time.Duration
}

func NewMerchant(logger logit.Logger,
	module module.Merchant,
	contextTimeout time.Duration) rest.Merchant {
	return &merchant{
		logger:         logger,
		module:         module,
		contextTimeout: contextTimeout,
	}
}

// CreateMerchant
//
//	@Summary		Create Merchant
//	@Description	Create a new merchant with the provided details.
//	@Tags			merchants
//	@Accept			json
//	@Produce		json
//	@param			merchant	body		dto.Merchant	true	"merchant detail"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.Merchant,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/system/merchants [post]
//	@security		BearerAuth
func (m merchant) CreateMerchant(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	merchant := dto.Merchant{}

	err := c.ShouldBind(&merchant)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		m.logger.Error(ctx, "unable to bind merchant data", zap.Error(err))

		_ = c.Error(er)

		return
	}

	_, domain, err := utils.GetMerchantIDFromContext(c, m.contextTimeout)
	if err != nil {
		m.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, err := m.module.CreateMerchant(ctx, merchant, constant.Domain(domain))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
}

// UpdateMerchantDetails
//
//	@Summary		Update Merchant
//	@Description	Update an existing merchant with the provided parameters.
//	@Tags			merchants
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string						true	"merchant id"
//	@param			merchant		body		dto.UpdateMerchantParams	true	"merchant detail"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.Merchant,meta_data=interface{}}
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse	"bad request"
//	@Router			/system/merchants/{merchant_id} [patch]
//	@Router			/merchants/{merchant_id} [patch]
//	@security		BearerAuth
func (m *merchant) UpdateMerchantDetails(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	merchant := dto.UpdateMerchantParams{}

	err := c.ShouldBindBodyWith(&merchant, binding.JSON)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		m.logger.Error(ctx, "unable to bind Update merchant params", zap.Error(err))

		_ = c.Error(er)

		return
	}

	data, err := m.module.UpdateMerchantDetails(ctx, c.Param("merchant_id"), merchant)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// GetMerchant
//
//	@Summary		Get Merchant Details
//	@Description	Retrieve details of a specific merchant.
//	@Tags			merchants
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string															true	"merchant id"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.Merchant,meta_data=interface{}}	"Merchant detail"
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse												"bad request"
//	@Router			/system/merchants/{merchant_id} [get]
//	@Router			/merchants/{merchant_id} [get]
//	@Router			/internal/merchant_detail [get]
//	@security		BearerAuth
func (m merchant) GetMerchant(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	mID, _, err := utils.GetMerchantIDFromContext(c, m.contextTimeout)
	if err != nil {
		m.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, err := m.module.GetMerchantByID(ctx, mID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// GetMerchantByCode
//
//	@Summary		Get Merchant Details by Code
//	@Description	Retrieve details of a merchant by merchant code.
//	@Tags			merchants
//	@Accept			json
//	@Produce		json
//	@param			merchant_code	path		string															true	"merchant code"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.Merchant,meta_data=interface{}}	"Merchant detail"
//	@Failure		400,401,404,500	{object}	doc.ErrorResponse												"bad request"
//	@Router			/merchants/code/{merchant_code} [get]
//	@security		BearerAuth
func (m merchant) GetMerchantByCode(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	code := c.Param("merchant_code")
	if code == "" {
		er := errors.ErrInvalidUserInput.New("merchant code is required")
		_ = c.Error(er)

		return
	}

	data, err := m.module.GetMerchantByCode(ctx, code)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// GetMerchantByTinNumber
//
//	@Summary		Get Partner Merchant Details by Tin number
//	@Description	Retrieve details of a specific merchant by tin number.
//	@Tags			merchants
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string															true	"merchant id"
//	@param			tin_number		path		string															true	"partner tin number"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.Merchant,meta_data=interface{}}	"Merchant detail"
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse												"bad request"
//	@Router			/merchants/{merchant_id}/tin_number/{tin_number} [get]
//	@Router			/internal/merchants/tin_number/{tin_number} [get]
//	@security		BearerAuth
func (m merchant) GetMerchantByTinNumber(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	var err error

	mID, _, err := utils.GetMerchantIDFromContext(c, m.contextTimeout)
	if err != nil {
		m.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, err := m.module.GetMerchantByTinNumber(ctx, c.Param("tin_number"), mID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// GetListOfMerchants
//
//	@Summary		Get the list of Merchants
//	@Description	Retrieve the list of merchants.
//	@Tags			merchants
//	@Accept			json
//	@Produce		json
//
//	@param			filter_param	query		doc.PgnFltQueryParams	false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.Merchant,meta_data=doc.MetaData}
//	@Failure		400,401,500		{object}	doc.ErrorResponse	"bad request"
//	@Router			/system/merchants [get]
//	@security		BearerAuth
func (m merchant) GetListOfMerchants(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind filter param data")
		m.logger.Error(ctx, "unable to bind filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, metadata, err := m.module.GetListOfMerchants(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}

// AddMerchantBankAccountAccount
//
//	@Summary		Add bank account
//	@Description	Add a new bank account
//	@Tags			merchants
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string					true	"merchant id"
//	@param			account		body		dto.CreateBankAccount	true	"account detail"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.MerchantBankAccount,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/accounts [post]
//	@security		BearerAuth
func (m *merchant) AddMerchantBankAccountAccount(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	payment := dto.CreateBankAccount{}

	err := c.ShouldBind(&payment)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid payment confirmation body")
		m.logger.Error(ctx, "invalid payment confirmation body", zap.Error(err))
		_ = c.Error(err)

		return
	}

	mID, _, err := utils.GetMerchantIDFromContext(c, m.contextTimeout)
	if err != nil {
		m.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	account, err := m.module.AddMerchantBankAccount(ctx, payment, mID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, account, nil)
}

// UpdateMerchantBankAccount
//
//	@Summary		Update bank account
//	@Description	Update the bank account details
//	@Tags			merchants
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string							true	"merchant id"
//	@param			id			path		string							true	"account id"
//	@param			account		body		dto.UpdateMerchantBankAccount	true	"account detail"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.MerchantBankAccount,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/accounts/{id} [patch]
//	@security		BearerAuth
func (m *merchant) UpdateMerchantBankAccount(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	body := dto.UpdateMerchantBankAccount{}

	err := c.ShouldBind(&body)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to account data")
		m.logger.Error(ctx, "unable to account data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, _, err := utils.GetMerchantIDFromContext(c, m.contextTimeout)
	if err != nil {
		m.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, err := m.module.UpdateMerchantBankAccount(ctx, c.Param("id"), body, mID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// MerchantSelfRegister
//
//	@Summary		Merchant Self Register
//	@Description	Create a new merchant with the provided details.
//	@Tags			merchants
//	@Accept			json
//	@Produce		json
//	@param			merchant	body		dto.MerchantSelfRegister	true	"merchant detail"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.Merchant,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants [post]
//	@security		BearerAuth
func (m *merchant) MerchantSelfRegister(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	merchant := dto.MerchantSelfRegister{}

	err := c.ShouldBind(&merchant)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		m.logger.Error(ctx, "unable to bind merchant data", zap.Error(err))

		_ = c.Error(er)

		return
	}

	_, domain, err := utils.GetMerchantIDFromContext(c, m.contextTimeout)
	if err != nil {
		m.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, err := m.module.CreateMerchant(ctx, dto.Merchant{
		Name:         merchant.Name,
		Email:        merchant.Email,
		PhoneNumber:  merchant.PhoneNumber,
		Address:      merchant.Address,
		MerchantName: merchant.MerchantName,
		TINNumber:    merchant.TINNumber,
	}, constant.Domain(domain))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
}

// AssignAdminRole
//
//	@Summary		Assign Admin Role
//	@Description	Assign an admin role to a merchant user
//	@Tags			merchants
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string	true	"merchant id"
//	@param			user_id		path		string	true	"user id"
//	@Success		200			{object}	doc.SuccessResponse{meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/system/merchants/{merchant_id}/users/{user_id}/roles [post]
//	@security		BearerAuth
func (m *merchant) AssignAdminRole(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, m.contextTimeout)
	defer cancel()

	role := opa.RoleBody{}

	err := c.ShouldBind(&role)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		m.logger.Info(ctx, "unable to bind role data", zap.Error(err))
		_ = c.Error(err)

		return
	}

	mID, _, err := utils.GetMerchantIDFromContext(c, m.contextTimeout)
	if err != nil {
		m.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	err = m.module.AssignAdminRole(ctx, opa.TenantUsersRole{
		RoleTenant: opa.RoleTenant{
			RoleName:   role.Role,
			TenantName: mID,
		},
		UserID: c.Param("user_id"),
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	response.SendSuccessResponse(c, http.StatusOK, nil, nil)
}

// GenerateMerchantKey
//
//	@Summary		Generate Merchant Key
//	@Description	Generate a new merchant key
//	@Tags			merchants
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string	true	"merchant id"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.Merchant,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/generate_key [post]
//	@security		BearerAuth
func (m *merchant) GenerateMerchantKey(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	data, err := m.module.GenerateMerchantKey(ctx, c.Param("merchant_id"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// GenerateMerchantPaymentKey
//
//	@Summary		Generate Merchant Payment Key
//	@Description	Generate a new merchant Payment key
//	@Tags			merchants
//	@Accept			json
//	@Produce		json
//	@param			merchant_id			path		string	true	"merchant id"
//	@param			payment_method_id	path		string	true	"payment method id"
//	@Success		201					{object}	doc.SuccessResponse{data=dto.Merchant,meta_data=interface{}}
//	@Failure		400,401,500			{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/payment-methods/{payment_method_id}/generate_key [post]
//	@security		BearerAuth
func (m *merchant) GenerateMerchantPaymentKey(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	mID, _, err := utils.GetMerchantIDFromContext(c, m.contextTimeout)
	if err != nil {
		m.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, err := m.module.GenerateMerchantPaymentKey(ctx, mID, c.Param("payment_method_id"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// RevokeMerchantKey
//
//	@Summary		revoke merchant key
//	@Description	Revoke merchant key
//	@Tags			merchants
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string	true	"merchant id"
//	@Success		201			{object}	doc.SuccessResponse{data=interface{},meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/revoke-key [delete]
//	@security		BearerAuth
func (m *merchant) RevokeMerchantKey(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	err := m.module.RevokeMerchantKey(ctx, c.Param("merchant_id"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, nil, nil)
}

// GetListOfMerchantKeys
//
//	@Summary		Get the list of Merchant Keys
//	@Description	Retrieve the list of merchant keys.
//	@Tags			merchants
//	@Produce		json
//	@param			filter_param	query		doc.PgnFltQueryParams	false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.MerchantKey,meta_data=doc.MetaData}
//	@Failure		400,401,500		{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/merchant_keys [get]
//	@security		BearerAuth
func (m *merchant) GetMerchantKeysList(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind filter param data")
		m.logger.Error(ctx, "unable to bind filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, metadata, err := m.module.GetListOfMerchantKeys(ctx, c.Param("merchant_id"), param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}

// GetListOfMerchantPaymentKeys
//
//	@Summary		Get the list of Merchant Payment Keys
//	@Description	Retrieve the list of merchant Payment keys.
//	@Tags			merchants
//	@Produce		json
//	@param			filter_param	query		doc.PgnFltQueryParams	false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.MerchantPaymentKey,meta_data=doc.MetaData}
//	@Failure		400,401,500		{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/merchant_payment_keys [get]
//	@security		BearerAuth
func (m *merchant) GetMerchantPaymentKeysList(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind filter param data")
		m.logger.Error(ctx, "unable to bind filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, metadata, err := m.module.GetListOfMerchantPaymentKeys(ctx, c.Param("merchant_id"), param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}

// DeleteMerchantKey
//
//	@Summary		Delete Merchant key
//	@Description	Delete existing merchant key .
//	@Tags			merchants
//	@Produce		json
//	@param			merchant_id	path		string	true	"merchant id"
//	@param			id			path		string	true	"merchant key id"
//	@Success		200			{object}	doc.SuccessResponse{data=string,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/merchant_keys/{id} [delete]
//	@security		BearerAuth
func (m *merchant) DeleteMerchantKey(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	mID, _, err := utils.GetMerchantIDFromContext(c, m.contextTimeout)
	if err != nil {
		m.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	status, err := m.module.DeleteMerchantKey(ctx, mID, c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, status, nil)
}

// DeleteMerchantPaymentKey
//
//	@Summary		Delete Merchant Payment key
//	@Description	Delete existing merchant payment key .
//	@Tags			merchants
//	@Produce		json
//	@param			merchant_id	path		string	true	"merchant id"
//	@param			id			path		string	true	"merchant payment key id"
//	@Success		200			{object}	doc.SuccessResponse{data=string,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/merchant_payment_keys/{id} [delete]
//	@security		BearerAuth
func (m *merchant) DeleteMerchantPaymentKey(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	mID, _, err := utils.GetMerchantIDFromContext(c, m.contextTimeout)
	if err != nil {
		m.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	status, err := m.module.DeleteMerchantPaymentKey(ctx, mID, c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, status, nil)
}
