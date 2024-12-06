package response

import (
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/cbemobile"

	"github.com/gin-gonic/gin"
	"github.com/joomcode/errorx"
	"github.com/spf13/viper"
)

func CBEQueryErrorResponse(c *gin.Context, err error) {
	errResponse := CastErrorResponse(err)
	message := ""
	if errResponse.FieldError != nil {
		message = errResponse.FieldError[0].Description
	} else {
		message = errResponse.Message
	}
	response := cbemobile.CBEMobileQueryResponse{
		ResponseCode:        "1",
		ResponseDescription: message,
		Status:              "Failure",
	}
	c.JSON(http.StatusOK, response)
}
func CBEPaymentErrorResponse(c *gin.Context, err error) {
	errResponse := CastErrorResponse(err)
	message := ""
	if errResponse.FieldError != nil {
		message = errResponse.FieldError[0].Description
	} else {
		message = errResponse.Message
	}
	response := cbemobile.CBEMobilePaymentResponse{
		ResponseCode:        "1",
		ResponseDescription: message,
		Status:              "Failure",
	}
	c.JSON(http.StatusOK, response)
}
func CBETokenErrorResponse(c *gin.Context, err error) {
	errResponse := CastErrorResponse(err)
	message := ""
	if errResponse.FieldError != nil {
		message = errResponse.FieldError[0].Description
	} else {
		message = errResponse.Message
	}
	c.JSON(http.StatusOK, gin.H{"error": message})
}
func SendCBEMobileSuccessResponse(ctx *gin.Context,
	statusCode int,
	data interface{}) {
	ctx.JSON(
		statusCode,
		data,
	)
}
func CastErrorResponse(err error) *ErrorResponse {
	debugMode := viper.GetBool("debug")
	er := errorx.Cast(err)
	if er == nil {
		return &ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "Unknown server error",
		}
	}

	response := ErrorResponse{}
	code, ok := errors.ErrorMap[er.Type()]
	if !ok {
		response = ErrorResponse{
			Code:    http.StatusInternalServerError,
			Message: "Unknown server error",
		}
	} else {
		response = ErrorResponse{
			Code:       code,
			Message:    er.Message(),
			FieldError: ErrorFields(er.Cause()),
		}
	}

	if debugMode {
		response.Description = fmt.Sprintf("Error: %v", er)
		response.StackTrace = fmt.Sprintf("%+v", errorx.EnsureStackTrace(err))
	}

	return &response
}
