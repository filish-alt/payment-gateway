package middleware

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func ActivityLog(log logit.Logger, activityModule module.ActivityLog,
	confidentialColumns []string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// extract action, url
		action := ctx.Request.Method
		url := ctx.Request.URL
		ip := ctx.ClientIP()

		if action != http.MethodPost && action != http.MethodPatch && action != http.MethodDelete {
			return
		}

		var requestJSON map[string]any

		if ctx.GetHeader("Content-Type") == "application/json" {
			// extract request object
			requestBody, err := io.ReadAll(ctx.Request.Body)
			if err != nil {
				log.Warn(ctx, "error while extracting request body",
					zap.Error(errors.ErrInvalidUserInput.Wrap(err,
						"error reading request body")))

				return
			}

			if len(requestBody) != 0 {
				err = json.Unmarshal(requestBody, &requestJSON)
				if err != nil {
					log.Warn(ctx, "a non application/json request body",
						zap.Error(errors.ErrInvalidUserInput.Wrap(err,
							"error unmarshalling request body to json")))
				}

				for _, column := range confidentialColumns {
					delete(requestJSON, column)
				}
				//TODO: what is the use of storing request_object on context
				ctx.Request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
				ctx.Set("request_object", constant.RequestObjectAL(requestBody))
			}
		}
		deviceInfo := GetDeviceInfo(ctx)
		ctx.Next()

		if len(ctx.Errors) > 0 {
			return
		}
		// extract response body
		responseBody := ctx.GetString("response_object")
		var responseJSON map[string]any

		if len(responseBody) != 0 {
			err := json.Unmarshal([]byte(responseBody), &responseJSON)
			if err != nil {
				log.Warn(ctx, "a non application/json response body",
					zap.Error(errors.ErrInternalServerError.Wrap(err,
						"error unmarshalling response body to json")))
			}

			for _, column := range confidentialColumns {
				delete(responseJSON, column)
			}
		}
		// extract domain
		domainValue := ctx.Value("x-domain")
		domain, ok := domainValue.(string)
		if !ok {
			log.Error(ctx, "missing or invalid domain in context")
			return
		}

		// save activity log
		activityLog := dto.CreateActivityLog{
			Domain:         domain,
			Action:         action,
			RequestObject:  requestJSON,
			ResponseObject: responseJSON,
			URL:            url.String(),
			IPAddress:      ip,
			DeviceInfo:     deviceInfo,
		}
		// extract user id
		userIDString := ctx.GetString("x-user")
		if userIDString == "" { // open endpoint is not logged
			return
		}
		if userIDString != "" {
			userID, err := uuid.Parse(userIDString)
			if err != nil {
				err := errors.ErrInternalServerError.Wrap(err, "invalid user id on context")
				log.Error(ctx, "invalid user id on context",
					zap.Error(err),
					zap.String("user-id", userIDString))
				return
			}
			activityLog.UserID = userID
		}
		merchantID, err := utils.GetMerchantIDFromContext(ctx, time.Minute*5)
		if err != nil {
			log.Error(ctx, "error while getting merchant id from context",
				zap.Error(err))
			return
		}
		if merchantID != "" {
			mID, err := uuid.Parse(merchantID)
			if err != nil {
				log.Error(ctx, "error while parsing merchant id",
					zap.Error(err))
				return
			}
			activityLog.MerchantID = mID
		}

		_, err = activityModule.CreateActivityLog(ctx, activityLog)
		if err != nil {
			log.Error(ctx, "error while saving activity log", zap.Error(err))
		}
	}
}
