package auth

import (
	"context"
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
//
//	@Summary		fetches a new access token for a user
//	@Description	fetches a new access token for a user logged on the sso
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string				false	"merchant id"
//	@param			tokenRequest	body		dto.SSOTokenRequest	true	"auth"
//	@Success		201				{object}	dto.SSOTokenResponse
//	@Success		200				{object}	dto.SSOTokenResponse
//	@Router			/auth/token [post]
//	@Router			/merchants/{merchant_id}/auth/token [post]
//	@Router			/system/auth/token [post]
//	@Router			/internal/auth/token [post]
func (a *auth) Token(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
	defer cancel()

	var authRequest dto.SSOTokenRequest

	err := c.ShouldBind(&authRequest)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")

		a.logger.Error(ctx, "failed to bind auth request")
		_ = c.Error(err)

		return
	}

	// call auth module to get access token
	token, isNew, err := a.authModule.Token(ctx, &authRequest)
	if err != nil {
		_ = c.Error(err)
		return
	}

	// return access token
	statusCode := http.StatusOK
	if isNew {
		statusCode = http.StatusCreated
	}

	response.SendSuccessResponse(c, statusCode, token, nil)
}
