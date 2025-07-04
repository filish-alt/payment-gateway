package permission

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
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type permission struct {
	logger           logit.Logger
	permissionModule module.Permission
	contextTimeout   time.Duration
}

func Init(logger logit.Logger, permissionModule module.Permission, contextTimeout time.Duration) rest.Permission {
	return &permission{
		logger:           logger,
		permissionModule: permissionModule,
		contextTimeout:   contextTimeout,
	}
}

// GetAllPermissions is used to get the list of permissions
//
//	@Summary		returns a list of permission.
//	@Description	this function return a list of permissions.
//	@Tags			permissions
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string	false	"merchant id"
//	@Success		200			"{object}	[]opa.Permission"
//	@Failure		400			{object}	response.ErrorResponse	"bad request"
//	@Failure		401			{object}	response.ErrorResponse	"unauthorized"
//	@Failure		403			{object}	response.ErrorResponse	"access denied"
//	@Router			/system/permissions [get]
//	@Router			/merchants/{merchant_id}/permissions [get]
//	@security		BearerAuth
func (p *permission) GetAllPermissions(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	permission, err := p.permissionModule.GetAllPermissions(ctx, utils.GetAuthParameters(ctx))
	if err != nil {
		_ = c.Error(err)

		return
	}

	response.SendSuccessResponse(c, http.StatusOK, permission, nil)
}

// ListDomainPermissions is used to get the list of permissions a user has in a domain
//
//	@Summary		returns a list of permission.
//	@Description	this function return a list of permissions.
//	@Tags			permissions
//	@Accept			json
//	@Produce		json
//	@Success		200			"{object}	doc.SuccessResponse{data=[]dto.UserPermissions,meta_data=interface{}}"
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/users/permissions [get]
//	@security		BearerAuth
func (p *permission) ListDomainPermissions(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	permissions, err := p.permissionModule.ListDomainPermissions(ctx)
	if err != nil {
		_ = c.Error(err)

		return
	}

	response.SendSuccessResponse(c, http.StatusOK, permissions, nil)
}

// GetUserPermissionsWithinTenant is used to get user permissions within tenant.
//
//	@Summary		used to get user permissions within tenant.
//	@Description	This function is used to get list of permission the user have inside specific tenant.
//	@Tags			users
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string	false	"merchant id"
//	@Success		200			"{object}	doc.SuccessResponse{data=[]dto.UserPermissions,meta_data=interface{}}"
//	@Failure		400			{object}	response.ErrorResponse	"required field error"
//	@Failure		401			{object}	response.ErrorResponse	"unauthorized"
//	@Failure		403			{object}	response.ErrorResponse	"access denied"
//	@Router			/system/user/permissions [get]
//	@Router			/merchants/{merchant_id}/user/permissions [get]
//	@security		BearerAuth
func (p *permission) GetUserPermissionsWithinTenant(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	mID, _, err := utils.GetMerchantIDFromContext(c, p.contextTimeout)
	if err != nil {
		p.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	userID, ok := ctx.Value("x-user-id").(string)
	if userID == "" || !ok {
		err := errors.ErrInvalidUserInput.New("unable to fetch user ID")
		p.logger.Error(ctx, "unable to fetch user ID", zap.Error(err),
			zap.Any("user-id", userID))

		_ = c.Error(err)

		return
	}

	permissions, err := p.permissionModule.GetUserPermissionsWithinTenant(ctx, userID, mID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, permissions, nil)
}
