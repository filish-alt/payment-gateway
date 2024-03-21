package errors

import (
	"net/http"

	"github.com/joomcode/errorx"
)

// list of error namespaces
var (
	databaseError           = errorx.NewNamespace("database error").ApplyModifiers(errorx.TypeModifierOmitStackTrace)
	invalidInput            = errorx.NewNamespace("validation error").ApplyModifiers(errorx.TypeModifierOmitStackTrace)
	resourceNotFound        = errorx.NewNamespace("not found").ApplyModifiers(errorx.TypeModifierOmitStackTrace)
	AccessDenied            = errorx.RegisterTrait("You are not authorized to perform the action")
	Ineligible              = errorx.RegisterTrait("You are not eligible to perform the action")
	serverError             = errorx.NewNamespace("server error")
	httpError               = errorx.NewNamespace("http error")
	badRequest              = errorx.NewNamespace("bad request error")
	Unauthenticated         = errorx.NewNamespace("user authentication failed")
	mpesaServiceError       = errorx.NewNamespace("mpesa service error")
	unauthorized            = errorx.NewNamespace("unauthorized").ApplyModifiers(errorx.TypeModifierOmitStackTrace)
	authoriztionClientError = errorx.NewNamespace("authorization client error")
	zemenBankServiceError   = errorx.NewNamespace("zemen bank service error")
	etSwitchServiceError    = errorx.NewNamespace("etswitch service error")
	redisServerError        = errorx.NewNamespace("redis service error")
)

var (
	ErrAuthClient               = errorx.NewType(authoriztionClientError, "authorization client error")
	ErrAcessError               = errorx.NewType(unauthorized, "Unauthorized", AccessDenied)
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
	ErrTelebirrInvalidRequest   = errorx.NewType(badRequest, "parsing service failed")
	ErrAirtimeInvalidRequest    = errorx.NewType(badRequest, "parsing service failed")
	ErrSMSInvalidRequest        = errorx.NewType(badRequest, "parsing service failed")
	ErrEnatBankError            = errorx.NewType(serverError, "error from enat bank")
	ErrEnatBankInvalidRequest   = errorx.NewType(badRequest, "parsing service failed")
	ErrTelebirrError            = errorx.NewType(serverError, "error from telebirr")
	ErrAirtimeError             = errorx.NewType(serverError, "error from airtime")

	ErrInvalidAccessToken = errorx.NewType(Unauthenticated, "invalid token").
				ApplyModifiers(errorx.TypeModifierOmitStackTrace)
	ErrAccountingClientError         = errorx.NewType(serverError, "accounting client error")
	ErrMpesaConn                     = errorx.NewType(mpesaServiceError, "mpesa service failed")
	ErrAuthError                     = errorx.NewType(unauthorized, "you are not authorized.")
	ErrHashError                     = errorx.NewType(serverError, "error generating hash")
	ErrWebHookSendError              = errorx.NewType(httpError, "can't send webhook")
	ErrWebHookRejectedByMerchat      = errorx.NewType(httpError, "merchant rejected the webhook request")
	ErrInvalidUserSubscriptionStatus = errorx.NewType(badRequest, "invalid user subscription status")
	ErrInsufficientBalance           = errorx.NewType(badRequest, "account insufficient balance error")
	ErrAmharaBankClientError         = errorx.NewType(serverError, "amhara bank client error")
	ErrZemenBankError                = errorx.NewType(zemenBankServiceError, "zemen bank service failed")
	ErrEtSwitchClient                = errorx.NewType(etSwitchServiceError, "etswitch client error")
	ErrRedisPubSubUnableToGetRoute   = errorx.NewType(redisServerError, "redis pubsub error")
	ErrReadError                     = errorx.NewType(redisServerError, "redis read message error")
	ErrRedisPubSubBadEvent           = errorx.NewType(redisServerError, "redis read message error")
	ErrUnsupportedPublicKeyFormat    = errorx.NewType(invalidInput, "unsupported public key format")
)

type ErrorType struct {
	StatusCode int
	ErrorType  *errorx.Type
}

var Error = []ErrorType{
	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrAuthClient,
	},
	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrReadError,
	},
	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrRedisPubSubBadEvent,
	},
	{
		StatusCode: http.StatusInternalServerError,
		ErrorType:  ErrRedisPubSubUnableToGetRoute,
	},
	{
		StatusCode: http.StatusForbidden,
		ErrorType:  ErrAcessError,
	},
	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrInvalidUserInput,
	},
	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrMpesaConn,
	},
	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrInvalidUserSubscriptionStatus,
	},
	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrWebHookSendError,
	},
	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrWebHookRejectedByMerchat,
	},
	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrHashError,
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
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrTelebirrInvalidRequest,
	},
	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrSMSInvalidRequest,
	},

	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrAirtimeInvalidRequest,
	},

	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrEtSwitchClient,
	},
	{
		StatusCode: http.StatusInternalServerError,
		ErrorType:  ErrEnatBankError,
	},
	{
		StatusCode: http.StatusUnauthorized,
		ErrorType:  ErrAuthError,
	},
	{
		StatusCode: http.StatusInternalServerError,
		ErrorType:  ErrTelebirrError,
	},
	{
		StatusCode: http.StatusInternalServerError,
		ErrorType:  ErrAirtimeError,
	},

	{
		StatusCode: http.StatusInternalServerError,
		ErrorType:  ErrEnatBankInvalidRequest,
	},
	{
		StatusCode: http.StatusInternalServerError,
		ErrorType:  ErrAccountingClientError,
	},
	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrAmharaBankClientError,
	},
	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrInsufficientBalance,
	},

	{
		StatusCode: http.StatusBadRequest,
		ErrorType:  ErrZemenBankError,
	},
}
