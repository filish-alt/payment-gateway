package auth

import (
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
)

type auth struct {
	logger         logit.Logger
	authModule     module.Auth
	contextTimeout time.Duration
}

func Init(logger logit.Logger, authModule module.Auth, contextTimeout time.Duration) rest.Auth {
	return &auth{
		logger:         logger,
		authModule:     authModule,
		contextTimeout: contextTimeout,
	}
}

// Token fetches a new access token for a user
// @Summary      fetches a new access token for a user
// @Description  fetches a new access token for a user logged on the sso
// @Tags         auth
// @Accept       json
// @Produce      json
// @param tokenRequest body dto.SSOTokenRequest true "auth"
// @Success      201  {object}  dto.SSOTokenResponse
// @Success      200  {object}  dto.SSOTokenResponse
// @Router 		 /auth/token [post]
func (a *auth) Token(ctx *gin.Context) {
	// validate request
	var authRequest dto.SSOTokenRequest
	err := ctx.ShouldBind(&authRequest)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		a.logger.Info(ctx, "failed to bind auth request")
		_ = ctx.Error(err)
		return
	}

	// call auth module to get access token
	token, isNew, err := a.authModule.Token(ctx, &authRequest)
	if err != nil {
		_ = ctx.Error(err)
		return
	}

	// return access token
	if isNew {
		response.SendSuccessResponse(ctx, http.StatusCreated, token, nil)
	} else {
		response.SendSuccessResponse(ctx, http.StatusOK, token, nil)
	}
}
