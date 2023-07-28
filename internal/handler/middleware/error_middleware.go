package middleware

import (
	"fmt"
	"net/http"
	response2 "paymentgateway/internal/constant/model/response"
	"paymentgateway/platform/errorsp"

	"github.com/joomcode/errorx"
	"github.com/spf13/viper"

	"github.com/gin-gonic/gin"
)

func ErrorHandler(errors errorsp.Errors) gin.HandlerFunc {
	debugMode := viper.GetBool("debug")
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) > 0 {
			e := c.Errors[0] // FIXME: how to handle multiple errors?
			err := e.Unwrap()

			response := errors.CastErrorResponse(err)
			if response != nil {
				er := errorx.Cast(err)
				if debugMode {
					response.Description = fmt.Sprintf("Error: %v", er)
					response.StackTrace = fmt.Sprintf("%+v", errorx.EnsureStackTrace(err))
				}
				response2.SendErrorResponse(c, response)
				return
			}

			response2.SendErrorResponse(c, &response2.ErrorResponse{
				Code:    http.StatusInternalServerError,
				Message: "Unknown server error",
			})
			return
		}
	}
}
