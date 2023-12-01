package config

import (
	"context"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type config struct {
	log            logit.Logger
	configModule   module.Config
	contextTimeout time.Duration
}

func Init(log logit.Logger, configModule module.Config, timeout time.Duration) rest.Config {
	return &config{
		log:            log,
		configModule:   configModule,
		contextTimeout: timeout,
	}
}

// CreateConfig
//
//	@Summary		Create Config
//	@Description	Create a new config.
//	@Tags			configs
//	@Accept			json
//	@Produce		json
//	@Param			body			body	dto.CreateConfig true	"config detail"
//	@Success		201				{object}	doc.SuccessResponse{data=dto.Config,meta_data=interface{}}
//	@Failure		400,401,500		{object}	doc.Error
//	@Router			/system/configs [post]
//	@security		BearerAuth
func (c *config) AddConfig(ctx *gin.Context) {
	ctX, cancel := context.WithTimeout(ctx.Request.Context(), c.contextTimeout)
	defer cancel()

	var param dto.CreateConfig
	err := ctx.ShouldBindJSON(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind data")
		c.log.Info(ctx, "unable to bind data", zap.Error(err))
		_ = ctx.Error(er)
		return
	}
	fmt.Println(param)

	config, err := c.configModule.AddConfig(ctX, param)
	if err != nil {
		c.log.Error(ctx, "unable to create config", zap.Error(err))
		_ = ctx.Error(err)
		return
	}

	response.SendSuccessResponse(ctx, http.StatusCreated, config, nil)
}

// GetConfigs
//
//	@Summary		Get Configs
//	@Description	Get all configs.
//	@Tags			configs
//	@Accept			json
//	@Produce		json
//	@param			filter_param	query		doc.PgnFltQueryParams	false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.Configs,meta_data=doc.MetaData}
//	@Failure		400,401,500		{object}	doc.ErrorResponse	"bad request"
//	@Router			/system/configs [get]
//	@security		BearerAuth
func (c *config) GetConfigs(ctx *gin.Context) {
	ctX, cancel := context.WithTimeout(ctx.Request.Context(), c.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}
	err := ctx.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind filter param data")
		c.log.Info(ctx, "unable to bind filter param data", zap.Error(err))
		_ = ctx.Error(er)
		return
	}

	configs, metadata, err := c.configModule.GetConfigs(ctX, param)
	if err != nil {
		c.log.Error(ctx, "unable to get configs", zap.Error(err))
		_ = ctx.Error(err)
		return
	}

	response.SendSuccessResponse(ctx, http.StatusOK, configs, metadata)
}
