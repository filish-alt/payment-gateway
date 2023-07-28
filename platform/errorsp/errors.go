package errorsp

import (
	"context"
	response "paymentgateway/internal/constant/model/response"
	"paymentgateway/platform/logger"

	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/joomcode/errorx"
	"go.uber.org/zap"
)

type Errors interface {
	WrapError(ctx context.Context, logger logger.Logger, err ErrorParams) error
	ErrorFields(err error) []response.FieldError
	CastErrorResponse(err error) *response.ErrorResponse
}
type errors struct {
}

func INIT() Errors {
	return &errors{}
}

type ErrorParams struct {
	Error error
	// Logger   logger.Logger
	ErrType  *errorx.Type
	LogLevel LogLevel
	Msg      string
	Fields   []zap.Field
}

// , err error, logger logger.Logger, errtype errorx.Type, loglevel LogLevel, msg string, fields ...zap.Field
func (es *errors) WrapError(ctx context.Context, logger logger.Logger, err ErrorParams) error {
	Err := err.ErrType.Wrap(err.Error, err.Msg)
	if err.LogLevel == ERROR {
		err.Fields = append(err.Fields, zap.Error(Err))
	}
	switch err.LogLevel {
	case INFO:
		logger.Info(ctx, err.Msg, err.Fields...)
	case DEBUG:
		logger.Debug(ctx, err.Msg, err.Fields...)
	case WARNING:
		logger.Warn(ctx, err.Msg, err.Fields...)
	case ERROR:
		logger.Error(ctx, err.Msg, err.Fields...)
	case PANIC:
		logger.Panic(ctx, err.Msg, err.Fields...)
	case FATAL:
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
	for _, e := range Error {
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
