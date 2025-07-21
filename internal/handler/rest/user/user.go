package user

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
//	@Router			/system/users/{id}/roles [post]
//	@Router			/merchants/{merchant_id}/users/{id}/roles [post]
//	@security		BearerAuth
func (u *user) AssignRole(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), u.contextTimeout)
	defer cancel()

	role := opa.RoleBody{}

	err := c.ShouldBindJSON(&role)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		u.logger.Error(ctx, "unable to bind permission data", zap.Error(err))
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
//	@Description	revoke a role from a user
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
//	@Router			/system/users/{id}/roles [patch]
//	@Router			/merchants/{merchant_id}/users/{id}/roles [patch]
//	@security		BearerAuth
func (u *user) RevokeRole(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), u.contextTimeout)
	defer cancel()

	role := opa.RevokeRole{}

	err := c.ShouldBindJSON(&role)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid role id")
		u.logger.Error(ctx, "unable to bind role data", zap.Error(err))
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

// GetUsers
//
//	@Summary		Get list of users with roles.
//	@Description	Get list of users with roles.
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path	string					false	"merchant id"
//	@param			filter_param	query	doc.PgnFltQueryParams	false	"filters"
//
//	@Success		200				"successfully list user role"
//	@Failure		400				{object}	response.ErrorResponse	"required field error"
//	@Failure		401				{object}	response.ErrorResponse	"unauthorized"
//	@Failure		403				{object}	response.ErrorResponse	"access denied"
//	@Router			/merchants/{merchant_id}/users [get]
//	@Router			/system/users [get]
//	@security		BearerAuth
func (u *user) GetUsers(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), u.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.BindQuery(&param)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		u.logger.Error(ctx, "unable to bind driver data", zap.Error(err))
		_ = c.Error(err)

		return
	}

	mID, _, err := utils.GetMerchantIDFromContext(c, u.contextTimeout)
	if err != nil {
		u.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, metadata, err := u.userModule.GetUsers(ctx, param, mID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}

// GetUserByPhone is used to get user details with phone number.
//
//	@Summary		used to get user details with phone number.
//	@Description	This function is used to get a user's detailed information based on their phone number.
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@param			phone		path		string					true	"phone"
//	@param			merchant_id	path		string					false	"merchant id"
//	@Success		200			{object}	dto.UserInfo			"successfully returns user's detail"
//	@Failure		400			{object}	response.ErrorResponse	"required field error"
//	@Failure		401			{object}	response.ErrorResponse	"unauthorized"
//	@Failure		403			{object}	response.ErrorResponse	"access denied"
//	@Router			/system/users/phone/{phone} [get]
//	@Router			/merchants/{merchant_id}/users/phone/{phone} [get]
//	@security		BearerAuth
func (u *user) GetUserByPhone(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), u.contextTimeout)
	defer cancel()

	userDetail, err := u.userModule.GetUserByPhone(ctx, c.Param("phone"))
	if err != nil {
		_ = c.Error(err)

		return
	}

	response.SendSuccessResponse(c, http.StatusOK, userDetail, nil)
}

// InviteUser is used to invite a user to the platform using their phone number.
//
//	@Summary		Invite a user using phone number
//	@Description	Invites a user to the platform using phone number and invitation type.
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@Param			merchant_id	path		string					true	"Merchant ID"
//	@Param			request		body		dto.UserInvitation		true	"User invitation payload"
//	@Success		200			{object}	doc.SuccessResponse		"Request successful"
//	@Failure		400			{object}	response.ErrorResponse	"Invalid phone number or invalid invitation type"
//	@Failure		401			{object}	response.ErrorResponse	"Unauthorized"
//	@Failure		403			{object}	response.ErrorResponse	"Access denied"
//	@Router			/merchants/{merchant_id}/users/invite-users [post]
//	@security		BearerAuth
func (u *user) InviteUser(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), u.contextTimeout)
	defer cancel()

	var req dto.UserInvitation

	err := c.ShouldBindJSON(&req)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "Invalid request")
		u.logger.Error(ctx, "unable to bind data", zap.Error(err))
		_ = c.Error(err)

		return
	}

	err = u.userModule.InviteUser(ctx, req.PhoneNumber, req.InvitationType)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, nil, nil)
}
