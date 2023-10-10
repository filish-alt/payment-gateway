package permission

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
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
// @Summary      returns a list of permission.
// @Description  this function return a list of permissions.
// @Tags         permissions
// @Accept       json
// @Produce      json
// @param 		merchant_id path string false "merchant id"
// @Success      200  {object} []opa.Permission
// @Failure      400  {object}  response.ErrorResponse "bad request"
// @Failure      401  {object}  response.ErrorResponse "unauthorized"
// @Failure      403  {object}  response.ErrorResponse "access denied"
// @Router       /system/permissions [get]
// @Router       /merchants/{merchant_id}/permissions [get]
// @security 	 BearerAuth
func (p *permission) GetAllPermissions(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, p.contextTimeout)
	defer cancel()

	permission, err := p.permissionModule.GetAllPermissions(ctx, utils.GetAuthParameters(c))
	if err != nil {
		_ = c.Error(err)

		return
	}

	response.SendSuccessResponse(c, http.StatusOK, permission, nil)
}
