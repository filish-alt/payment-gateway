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
