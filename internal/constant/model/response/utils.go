package response

import (
	"math"
	"time"

	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/gin-gonic/gin"
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

func SendSuccessResponse(ctx *gin.Context, statusCode int, data interface{},
	metaData *MetaData) {

	ctx.JSON(
		statusCode,
		Response{
			OK:       true,
			MetaData: metaData,
			Data:     data,
		},
	)
}

func SendErrorResponse(ctx *gin.Context, err *ErrorResponse) {
	ctx.AbortWithStatusJSON(err.Code, Response{
		OK:    false,
		Error: err,
	})
}

func ErrorFields(err error) []FieldError {
	var errs []FieldError

	if data, ok := err.(validation.Errors); ok {
		for i, v := range data {
			errs = append(errs, FieldError{
				Name:        i,
				Description: v.Error(),
			},
			)
		}

		return errs
	}

	return nil
}

func CalculateNextRetryTime(trial int64, params promise.RetryParams) time.Duration {
	if trial <= 0 {
		trial = 1
	}

	// Calculate the delay using exponential backoff
	delay := params.InitialInterval * time.Duration(math.Pow(params.Multiplier, float64(trial-1)))

	// Ensure delay does not exceed max interval
	delay = time.Duration(math.Min(float64(delay), float64(params.MaxInterval)))

	return delay
}
