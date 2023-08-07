package errorsp

// import (
// 	"context"
// 	erorsc "paymentgateway/internal/constant/errors"
// 	response "paymentgateway/internal/constant/model/response"
// 	"paymentgateway/platform"
// 	"paymentgateway/platform/logger"

// 	validation "github.com/go-ozzo/ozzo-validation"
// 	"github.com/joomcode/errorx"
// 	"go.uber.org/zap"
// )

// type errors struct {
// }

// func Init() platform.Errors {
// 	return &errors{}
// }

// // , err error, logger logger.Logger, errtype errorx.Type, loglevel LogLevel, msg string, fields ...zap.Field
// func (es *errors) WrapError(ctx context.Context, logger logger.Logger, err erorsc.ErrorParams) error {
// 	Err := err.ErrType.Wrap(err.Error, err.Msg)
// 	if err.LogLevel == erorsc.ERROR {
// 		err.Fields = append(err.Fields, zap.Error(Err))
// 	}
// 	switch err.LogLevel {
// 	case erorsc.INFO:
// 		logger.Info(ctx, err.Msg, err.Fields...)
// 	case erorsc.DEBUG:
// 		logger.Debug(ctx, err.Msg, err.Fields...)
// 	case erorsc.WARNING:
// 		logger.Warn(ctx, err.Msg, err.Fields...)
// 	case erorsc.ERROR:
// 		logger.Error(ctx, err.Msg, err.Fields...)
// 	case erorsc.PANIC:
// 		logger.Panic(ctx, err.Msg, err.Fields...)
// 	case erorsc.FATAL:
// 		logger.Fatal(ctx, err.Msg, err.Fields...)

// 	}
// 	logger.Error(ctx, err.Msg, err.Fields...)
// 	return Err
// }

// func (es *errors) ErrorFields(err error) []response.FieldError {
// 	var errs []response.FieldError

// 	if data, ok := err.(validation.Errors); ok {
// 		for i, v := range data {
// 			errs = append(errs, response.FieldError{
// 				Name:        i,
// 				Description: v.Error(),
// 			},
// 			)
// 		}

// 		return errs
// 	}

// 	return nil
// }

// func (es *errors) CastErrorResponse(err error) *response.ErrorResponse {
// 	for _, e := range erorsc.Error {
// 		if errorx.IsOfType(err, e.ErrorType) {
// 			er := errorx.Cast(err)
// 			response := response.ErrorResponse{
// 				Code:       e.StatusCode,
// 				Message:    er.Message(),
// 				FieldError: es.ErrorFields(er.Cause()),
// 			}
// 			return &response
// 		}
// 	}
// 	return nil
// }
