package response

import (
	"net/http"
	"paymentgateway/internal/constant/model/dto/BankIntegration/cbemobile"

	"github.com/gin-gonic/gin"
)

func CBEQueryErrorResponse(c *gin.Context, err error) {
	response := cbemobile.CBEMobileQueryResponse{
		ResponseCode:        "1",
		ResponseDescription: err.Error(),
		Status:              "Failure",
	}
	c.JSON(http.StatusOK, response)
}
func CBEPaymentErrorResponse(c *gin.Context, err error) {
	response := cbemobile.CBEMobilePaymentResponse{
		ResponseCode:        "1",
		ResponseDescription: err.Error(),
		Status:              "Failure",
	}
	c.JSON(http.StatusOK, response)
}
func CBETokenErrorResponse(c *gin.Context, err error) {
	c.JSON(http.StatusOK, gin.H{"error": err.Error()})
}
func SendCBEMobileSuccessResponse(ctx *gin.Context,
	statusCode int,
	data interface{}) {
	ctx.JSON(
		statusCode,
		data,
	)
}
