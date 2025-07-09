package account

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
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type account struct {
	logger         logit.Logger
	module         module.Account
	contextTimeout time.Duration
}

func NewAccount(logger logit.Logger,
	module module.Account, contextTimeout time.Duration) rest.Account {
	return &account{
		logger:         logger,
		module:         module,
		contextTimeout: contextTimeout,
	}
}

// GetAccountDetails
//
//	@Summary		Get account details
//	@Description	get account details
//	@Tags			Account
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string	false	"merchant id"
//	@Success		200			{object}	dto.AccountDetail
//	@Failure		400			{object}	response.ErrorResponse	"bad request"
//	@Failure		401			{object}	response.ErrorResponse	"unauthorized"
//	@Failure		403			{object}	response.ErrorResponse	"access denied"
//	@Router			/merchants/{merchant_id}/accounts [get]
//	@security		BearerAuth
func (a *account) GetAccountDetails(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
	defer cancel()

	mID, domain, err := utils.GetMerchantIDFromContext(c, a.contextTimeout)
	if err != nil {
		a.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	userID, ok := ctx.Value("x-user-id").(string)
	if userID == "" || !ok {
		err := errors.ErrInvalidUserInput.New("unable to fetch user ID")
		a.logger.Error(ctx, "unable to fetch user ID", zap.Error(err),
			zap.Any("user-id", userID))

		_ = c.Error(err)

		return
	}

	res, err := a.module.GetAccountDetail(ctx, mID, domain, userID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, res, nil)
}

// ListAllTransactions
//
//	@Summary		Get list of all transactions
//	@Description	list of merchant transactions
//	@Tags			Transaction
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string	false	"merchant id"
//	@Success		200			{object}	doc.Transactions
//	@Failure		400			{object}	response.ErrorResponse	"bad request"
//	@Failure		401			{object}	response.ErrorResponse	"unauthorized"
//	@Failure		403			{object}	response.ErrorResponse	"access denied"
//	@Router			/merchants/{merchant_id}/transactions [get]
//	@Router			/system/merchants/{merchant_id}/transactions [get]
//	@security		BearerAuth
func (a *account) GetTransactionsList(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, a.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.BindQuery(&param)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		a.logger.Info(c, "unable to bind program data", zap.Error(err))

		_ = c.Error(er)

		return
	}

	mID, domain, err := utils.GetMerchantIDFromContext(c, a.contextTimeout)
	if err != nil {
		a.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	param, err = utils.AddMerchantFilterToParam(param, mID, domain,
		utils.FilterableFlags{
			Merchant: true,
			System:   true,
		})
	if err != nil {
		a.logger.Error(ctx, "unable to add merchant filter to param",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, er := a.module.ListAllTransactions(ctx, param)
	if er != nil {
		_ = c.Error(er)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data.Data, data.MetaData)
}
