package errorsp

import (
	"context"
	"paymentgateway/internal/constant/model/dto/platform/errorsp"
	response "paymentgateway/internal/constant/model/response"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/joomcode/errorx"
	"go.uber.org/zap"
)

type errors struct {
}

func INIT() platform.Errors {
	return &errors{}
}

// , err error, logger logger.Logger, errtype errorx.Type, loglevel LogLevel, msg string, fields ...zap.Field
func (es *errors) WrapError(ctx context.Context, logger logger.Logger, err errorsp.ErrorParams) error {
	Err := err.ErrType.Wrap(err.Error, err.Msg)
	if err.LogLevel == errorsp.ERROR {
		err.Fields = append(err.Fields, zap.Error(Err))
	}
	switch err.LogLevel {
	case errorsp.INFO:
		logger.Info(ctx, err.Msg, err.Fields...)
	case errorsp.DEBUG:
		logger.Debug(ctx, err.Msg, err.Fields...)
	case errorsp.WARNING:
		logger.Warn(ctx, err.Msg, err.Fields...)
	case errorsp.ERROR:
		logger.Error(ctx, err.Msg, err.Fields...)
	case errorsp.PANIC:
		logger.Panic(ctx, err.Msg, err.Fields...)
	case errorsp.FATAL:
		logger.Fatal(ctx, err.Msg, err.Fields...)

	}
	logger.Error(ctx, err.Msg, err.Fields...)
	return Err
}

func (es *errors) ErrorFields(err error) []response.FieldError {
	var errs []response.FieldError

	if data, ok := err.(validation.Errors); ok {
		for i, v := range data {
			errs = append(errs, response.FieldError{
				Name:        i,
				Description: v.Error(),
			},
			)
		}

		return errs
	}

	return nil
}

func (es *errors) CastErrorResponse(err error) *response.ErrorResponse {
	for _, e := range errorsp.Error {
		if errorx.IsOfType(err, e.ErrorType) {
			er := errorx.Cast(err)
			response := response.ErrorResponse{
				Code:       e.StatusCode,
				Message:    er.Message(),
				FieldError: es.ErrorFields(er.Cause()),
			}
			return &response
		}
	}
	return nil
}
