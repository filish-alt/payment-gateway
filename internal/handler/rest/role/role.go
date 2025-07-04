package role

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type role struct {
	logger         logit.Logger
	roleModule     module.Role
	contextTimeout time.Duration
}

func Init(logger logit.Logger, roleModule module.Role, contextTimeout time.Duration) rest.Role {
	return &role{
		logger:         logger,
		roleModule:     roleModule,
		contextTimeout: contextTimeout,
	}
}

// CreateRole is used to create new role.
//
//	@Summary		add new role.
//	@Description	This function creates new role if the role doesn't exist.
//	@Tags			roles
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path	string	false	"merchant id"
//	@Success		201			"successfully creates the role"
//	@Failure		400			{object}	response.ErrorResponse	"required field error"
//	@Failure		401			{object}	response.ErrorResponse	"unauthorized"
//	@Failure		403			{object}	response.ErrorResponse	"access denied"
//	@Router			/system/roles [post]
//	@Router			/merchants/{merchant_id}/roles [post]
//	@security		BearerAuth
func (r *role) CreateRole(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, r.contextTimeout)
	defer cancel()

	role := opa.CreateRole{}

	err := c.ShouldBindJSON(&role)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid role input")
		r.logger.Error(ctx, "unable to bind role data", zap.Error(err))
		_ = c.Error(err)

		return
	}

	result, err := r.roleModule.CreateRole(ctx, utils.GetAuthParameters(c.Request.Context()), role)
	if err != nil {
		_ = c.Error(err)

		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, result, nil)
}

// ListRoles is used to get the list of roles
//
//	@Summary		returns a list of permission.
//	@Description	this function return a list of roles.
//	@Tags			roles
//	@Accept			json
//	@Produce		json
//	@param			filter_param	query	doc.PgnFltQueryParams	false	"filters"
//	@Success		200				"roles list"
//	@param			merchant_id		path		string					false	"merchant id"
//	@Failure		400				{object}	response.ErrorResponse	"required field error"
//	@Failure		401				{object}	response.ErrorResponse	"unauthorized"
//	@Failure		403				{object}	response.ErrorResponse	"access denied"
//	@Router			/system/roles [get]
//	@Router			/merchants/{merchant_id}/roles [get]
//	@security		BearerAuth
func (r *role) ListRoles(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, r.contextTimeout)
	defer cancel()

	result, err := r.roleModule.List(ctx, utils.GetAuthParameters(c.Request.Context()), c.Request.URL.Query().Encode())
	if err != nil {
		_ = c.Error(err)

		return
	}

	response.SendSuccessResponse(c,
		http.StatusOK,
		result.Data,
		&response.MetaData{
			Total:        int(result.MetaData.Total),
			FilterParams: result.MetaData.FilterParams, Extra: result.MetaData.Extra,
		})
}

// UpdateRole is used to update the role permissions
//
//	@Summary		update role.
//	@Description	This function updates the given role.
//	@Tags			roles
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string					false	"merchant id"
//	@param			id			path		string					true	"role id"
//	@Success		200			boolean		true					"successfully updated the role"
//	@Failure		400			{object}	response.ErrorResponse	"bad request"
//	@Failure		401			{object}	response.ErrorResponse	"unauthorized"
//	@Failure		403			{object}	response.ErrorResponse	"access denied"
//	@Router			/system/roles/{id} [patch]
//	@Router			/merchants/{merchant_id}/roles/{id} [patch]
//	@security		BearerAuth
func (r *role) UpdateRole(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, r.contextTimeout)
	defer cancel()

	body := opa.UpdateRoleBody{}

	err := c.ShouldBindJSON(&body)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid role input")
		r.logger.Error(ctx, "unable to bind role data", zap.Error(err))
		_ = c.Error(err)

		return
	}

	if err := r.roleModule.UpdateRole(ctx, utils.GetAuthParameters(c.Request.Context()), opa.UpdateRole{
		Permissions: body,
		RoleID:      c.Param("id"),
	}); err != nil {
		_ = c.Error(err)

		return
	}

	response.SendSuccessResponse(c, http.StatusOK, nil, nil)
}

// GetRole
//
//	@Summary		get a role.
//	@Description	this function is used to get a role.
//	@Tags			roles
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path	string	false	"merchant id"
//	@param			id			path	string	true	"role id"
//	@Success		200			"successfully fetches the role"
//	@Failure		400			{object}	response.ErrorResponse	"required field error"
//	@Failure		401			{object}	response.ErrorResponse	"unauthorized"
//	@Failure		403			{object}	response.ErrorResponse	"access denied"
//	@Router			/system/roles/{id} [get]
//	@Router			/merchants/{merchant_id}/roles/{id} [get]
//	@security		BearerAuth
func (r *role) GetRole(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, r.contextTimeout)
	defer cancel()

	role, err := r.roleModule.GetRole(ctx, utils.GetAuthParameters(c.Request.Context()), c.Param("id"))
	if err != nil {
		_ = c.Error(err)

		return
	}

	response.SendSuccessResponse(c, http.StatusOK, role, nil)
}

// DeleteRole is used to delete a role
//
//	@Summary		delete a role.
//	@Description	this function deletes a role.
//	@Tags			roles
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path	string	false	"merchant id"
//	@param			id			path	string	true	"role id"
//	@Success		200			"successfully deletes the role"
//	@Failure		400			{object}	response.ErrorResponse	"required field error"
//	@Failure		401			{object}	response.ErrorResponse	"unauthorized"
//	@Failure		403			{object}	response.ErrorResponse	"access denied"
//	@Router			/system/roles/{id} [delete]
//	@Router			/merchants/{merchant_id}/roles/{id} [delete]
//	@security		BearerAuth
func (r *role) DeleteRole(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), r.contextTimeout)
	defer cancel()

	roleID := c.Param("id")

	err := r.roleModule.Delete(ctx, utils.GetAuthParameters(c.Request.Context()), roleID)
	if err != nil {
		_ = c.Error(err)

		return
	}

	response.SendSuccessResponse(c, http.StatusOK, nil, nil)
}
