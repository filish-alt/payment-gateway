package user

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
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type user struct {
	logger         logit.Logger
	userModule     module.User
	contextTimeout time.Duration
}

func Init(logger logit.Logger, userModule module.User, contextTimeout time.Duration) rest.User {
	return &user{
		logger:         logger,
		userModule:     userModule,
		contextTimeout: contextTimeout,
	}
}

// AssignRole is used to assign a role to a user
//
//	@Summary		assign a role
//	@Description	This function assigns a role to a user
//	@Tags			roles
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path	string	false	"merchant id"
//	@param			id			path	string	true	"user id"
//	@Success		200			"successfully assigns the role"
//	@Failure		400			{object}	response.ErrorResponse	"required field error"
//	@Failure		401			{object}	response.ErrorResponse	"unauthorized"
//	@Failure		403			{object}	response.ErrorResponse	"access denied"
//	@Router			/system/users/:id/roles [post]
//	@Router			/merchants/users/:id/{merchant_id}/roles [post]
//	@security		BearerAuth
func (u *user) AssignRole(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, u.contextTimeout)
	defer cancel()
	role := opa.RoleBody{}

	err := c.ShouldBindJSON(&role)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		u.logger.Info(ctx, "unable to bind permission data", zap.Error(err))
		_ = c.Error(err)

		return
	}

	err = u.userModule.AssignRole(ctx, utils.GetAuthParameters(c.Request.Context()), opa.AssignRole{
		RoleID: role.Role,
		UserID: c.Param("id"),
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	response.SendSuccessResponse(c, http.StatusOK, nil, nil)
}

// RevokeRole is used to revoke a role from a user
//
//	@Summary		revoke a role
//
// @Description revoke a role from a user
//
//	@Tags			roles
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path	string	false	"merchant id"
//	@param			id			path	string	true	"user id"
//	@Success		200			"successfully revoked the user role"
//	@Failure		400			{object}	response.ErrorResponse	"required field error"
//	@Failure		401			{object}	response.ErrorResponse	"unauthorized"
//	@Failure		403			{object}	response.ErrorResponse	"access denied"
//	@Router			/system/users/:id/roles [patch]
//	@Router			/merchants/users/:id/{merchant_id}/roles [patch]
//	@security		BearerAuth
func (u *user) RevokeRole(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, u.contextTimeout)
	defer cancel()
	role := opa.RevokeRole{}

	err := c.ShouldBindJSON(&role)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid role id")
		u.logger.Info(ctx, "unable to bind role data", zap.Error(err))
		_ = c.Error(err)

		return
	}

	err = u.userModule.RevokeUserRole(ctx, utils.GetAuthParameters(c.Request.Context()), opa.RevokeUserRole{
		UserID:     c.Param("id"),
		RevokeRole: role,
	})
	if err != nil {
		_ = c.Error(err)

		return
	}

	response.SendSuccessResponse(c, http.StatusOK, nil, nil)
}

// GetSystemUsers
// @Summary      Get list of company users with roles.
// @Description  Get list of company users with roles.
// @Tags         companies
// @Accept       json
// @Produce      json
// @param company_id path string false "Company ID"
// @Success      200  {object}  dto.UserWithRole
// @Failure      400  {object}  response.ErrorResponse "required field error"
// @Failure      401  {object}  response.ErrorResponse "unauthorized"
// @Failure      403  {object}  response.ErrorResponse "access denied"
// @Router 		 /corporate/{company_id}/users [get]
// @Router 		 /system/users [get]
// @security 	 BearerAuth
func (u *user) GetUsers(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), u.contextTimeout)
	defer cancel()
	param := pagewave.PgnFltQueryParams{}
	err := c.BindQuery(&param)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		u.logger.Info(c, "unable to bind driver data", zap.Error(err))
		_ = c.Error(err)
		return
	}

	data, metadata, err := u.userModule.GetUsers(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}
