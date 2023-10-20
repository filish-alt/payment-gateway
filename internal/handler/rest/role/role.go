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
func (r *role) CreateRole(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, r.contextTimeout)
	defer cancel()

	role := opa.CreateRole{}

	err := c.ShouldBindJSON(&role)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid role input")
		r.logger.Info(ctx, "unable to bind role data", zap.Error(err))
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
