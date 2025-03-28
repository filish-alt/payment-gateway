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
	var count int64
	if trial <= 1 {
		count = 1
	}

	// reset count
	if (trial-4)%3 == 0 && trial >= 4 {
		count = 1
	}

	if trial > 4 {
		count++
	}
	// Calculate the delay using exponential backoff
	delay := params.InitialInterval * time.Duration(math.Pow(params.Multiplier, float64(count-1)))

	// Ensure delay does not exceed max interval
	delay = time.Duration(math.Min(float64(delay), float64(params.MaxInterval)))

	return delay
}

func CalculateRedisExpiryTime(trial int64) time.Duration {
	const baseDelay = time.Hour         // Initial delay set one hour
	const maxDelay = 24 * 3 * time.Hour // Maximum delay three day to prevent excessive waiting

	if trial <= 0 {
		trial = 1
	}
	// Exponential backoff formula: baseDelay * 2^trial
	delay := baseDelay * time.Duration(math.Pow(2, float64(trial-1)))

	// Cap the delay to prevent it from growing indefinitely
	if delay > maxDelay {
		delay = maxDelay
	}

	return delay
}

type WebhookError struct {
	Code int
	Err  error
}

func (e *WebhookError) Error() string {
	return e.Err.Error()
}
