package errors

import (
	"net/http"

	"github.com/joomcode/errorx"
)

// list of error namespaces
var (
	databaseError     = errorx.NewNamespace("database error").ApplyModifiers(errorx.TypeModifierOmitStackTrace)
	invalidInput      = errorx.NewNamespace("validation error").ApplyModifiers(errorx.TypeModifierOmitStackTrace)
	resourceNotFound  = errorx.NewNamespace("not found").ApplyModifiers(errorx.TypeModifierOmitStackTrace)
	AccessDenied      = errorx.RegisterTrait("You are not authorized to perform the action")
	Ineligible        = errorx.RegisterTrait("You are not eligible to perform the action")
	serverError       = errorx.NewNamespace("server error")
	httpError         = errorx.NewNamespace("http error")
	badRequest        = errorx.NewNamespace("bad request error")
	Unauthenticated   = errorx.NewNamespace("user authentication failed")
	mpesaServiceError = errorx.NewNamespace("mpesa service error")
	unauthorized      = errorx.NewNamespace("unauthorized").ApplyModifiers(errorx.TypeModifierOmitStackTrace)
)

var (
	ErrInvalidUserInput         = errorx.NewType(invalidInput, "invalid user input")
	ErrUnableToGet              = errorx.NewType(databaseError, "unable to get")
	ErrResourceNotFound         = errorx.NewType(resourceNotFound, "resource not found")
	ErrInternalServerError      = errorx.NewType(serverError, "internal server error")
	ErrUnableToUpdate           = errorx.NewType(databaseError, "unable to update")
	ErrUnableToCreate           = errorx.NewType(databaseError, "unable to create")
	ErrDBDelError               = errorx.NewType(databaseError, "could not delete record")
	ErrNoRecordFound            = errorx.NewType(resourceNotFound, "no record found")
	ErrHTTPRequestPrepareFailed = errorx.NewType(httpError, "couldn't prepare http request")
	ErrBadRequest               = errorx.NewType(badRequest, "bad request error")
	ErrSSOAuthenticationFailed  = errorx.NewType(Unauthenticated, "user authentication failed")
	ErrSSOError                 = errorx.NewType(serverError, "sso communication failed")
	ErrTelebirrConn             = errorx.NewType(serverError, "telebirr service failed")
	ErrTelebirrParsingError     = errorx.NewType(badRequest, "parsing service failed")
	ErrTelebirrInvalidRequest   = errorx.NewType(badRequest, "parsing service failed")
	ErrEnatBankConn             = errorx.NewType(serverError, "enatbank service failed")
	ErrEnatBankInvalidRequest   = errorx.NewType(badRequest, "parsing service failed")
	ErrParsingError             = errorx.NewType(badRequest, "parsing service failed")
	ErrrTelebirrError           = errorx.NewType(serverError, "error from telebirr platform")

	ErrInvalidAccessToken = errorx.NewType(Unauthenticated, "invalid token").
				ApplyModifiers(errorx.TypeModifierOmitStackTrace)
	ErrAccountingClientError         = errorx.NewType(serverError, "accounting client error")
	ErrMpesaConn                     = errorx.NewType(mpesaServiceError, "mpesa service failed")
	ErrAuthError                     = errorx.NewType(unauthorized, "you are not authorized.")
	ErrHashError                     = errorx.NewType(serverError, "error generating hash")
	ErrWebHookSendError              = errorx.NewType(httpError, "can't send webhook")
	ErrWebHookRejectedByMerchat      = errorx.NewType(httpError, "merchant rejected the webhook request")
	ErrInvalidUserSubscriptionStatus = errorx.NewType(badRequest, "invalid user subscription status")
)

type ErrorType struct {
	StatusCode int
	ErrorType  *errorx.Type
}

var Error = []ErrorType{
	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrInvalidUserInput,
	},
	{
		StatusCode: http.StatusInternalServerError,
		ErrorType:  ErrInternalServerError,
	},
	{
		StatusCode: http.StatusInternalServerError,
		ErrorType:  ErrUnableToGet,
	},

	{
		StatusCode: http.StatusNotFound,
		ErrorType:  ErrResourceNotFound,
	},

	{
		StatusCode: http.StatusNotFound,
		ErrorType:  ErrNoRecordFound,
	},
	{
		StatusCode: http.StatusInternalServerError,
		ErrorType:  ErrDBDelError,
	},
	{
		StatusCode: http.StatusInternalServerError,
		ErrorType:  ErrUnableToUpdate,
	},
	{
		StatusCode: http.StatusInternalServerError,
		ErrorType:  ErrUnableToCreate,
	},
	{
		StatusCode: http.StatusInternalServerError,
		ErrorType:  ErrHTTPRequestPrepareFailed,
	},

	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrBadRequest,
	},
	{
		StatusCode: http.StatusUnauthorized,
		ErrorType:  ErrSSOAuthenticationFailed,
	},
	{
		StatusCode: http.StatusInternalServerError,
		ErrorType:  ErrSSOError,
	},
	{
		StatusCode: http.StatusUnauthorized,
		ErrorType:  ErrInvalidAccessToken,
	},
	{
		StatusCode: http.StatusInternalServerError,
		ErrorType:  ErrTelebirrConn,
	},
	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrTelebirrParsingError,
	},
	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrTelebirrInvalidRequest,
	},
	{
		StatusCode: http.StatusInternalServerError,
		ErrorType:  ErrEnatBankConn,
	},
	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrTelebirrInvalidRequest,
	},
	{
		StatusCode: http.StatusUnauthorized,
		ErrorType:  ErrAuthError,
	},
	{
		StatusCode: http.StatusInternalServerError,
		ErrorType:  ErrrTelebirrError,
	},

	{
		StatusCode: http.StatusInternalServerError,
		ErrorType:  ErrAccountingClientError,
	},
}
