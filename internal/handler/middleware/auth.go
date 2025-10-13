package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/cbemobile"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform/argon"
	"paymentgateway/platform/token"
	"paymentgateway/platform/utils"
	"reflect"
	"strings"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"

	util "dev.azure.com/2f-capital/go-packages/utils.git"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AuthMiddleware interface {
	BasicAuth() gin.HandlerFunc
	AuthenticateMerchant() gin.HandlerFunc
	Authorize() gin.HandlerFunc
	ExtractsResource(param, resource string) gin.HandlerFunc
	ExtractFields() gin.HandlerFunc
	Authenticate() gin.HandlerFunc
	AddPaymentVerificationID() gin.HandlerFunc
	AuthenticateThirdParty() gin.HandlerFunc
	AuthenticateBiller() gin.HandlerFunc
	AuthenticatePIN() gin.HandlerFunc
	SessionTimeoutCheck() gin.HandlerFunc
}

type authMiddleware struct {
	logger         logit.Logger
	merchant       storage.Merchant
	user           storage.Users
	subscription   storage.UserSubscription
	payment        storage.PaymentIntent
	maker          token.Maker
	opa            opa.Client
	biller         map[constant.PaymentProvider]state.Biller
	clientID       string
	authConfig     state.AuthConfig
	sessionManager module.Auth
}

func InitAuthMiddleware(
	logger logit.Logger,
	merchant storage.Merchant,
	user storage.Users,
	subscription storage.UserSubscription,
	maker token.Maker,
	opa opa.Client,
	biller map[constant.PaymentProvider]state.Biller,
	clientID string,
	payment storage.PaymentIntent,
	authConfig state.AuthConfig,
	sessionManager module.Auth,
) AuthMiddleware {
	return &authMiddleware{
		logger:         logger,
		merchant:       merchant,
		maker:          maker,
		biller:         biller,
		opa:            opa,
		user:           user,
		subscription:   subscription,
		clientID:       clientID,
		payment:        payment,
		authConfig:     authConfig,
		sessionManager: sessionManager,
	}
}

func (a *authMiddleware) BasicAuth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		c := ctx.Request.Context()

		ID, secret, ok := ctx.Request.BasicAuth()
		if !ok {
			err := errors.ErrInternalServerError.Wrap(nil, "could not extract service credentials")
			a.logger.Error(c, "extract error", zap.Error(err))
			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		ppbc := state.Biller{}
		if strings.Contains(ctx.Request.URL.Path, strings.ToLower(string(constant.Zemen))) {
			ppbc = a.biller[constant.Zemen]
		}

		if ID != ppbc.Username {
			err := errors.ErrAuthError.New("not able to identify the third-party")
			a.logger.Warn(c,
				"not able to identify the third-party",
				zap.Error(err),
				zap.String("payment-provider-id", ID),
			)

			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		ok, err := argon.ComparePasswordAndHash(secret, ppbc.Password)
		if err != nil {
			err = errors.ErrAuthError.Wrap(err, "unable to identify third party")
			a.logger.Warn(c,
				"unable to identify third party",
				zap.Error(err),
				zap.String("payment-provider-id", ID),
			)

			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		if !ok {
			err = errors.ErrAuthError.New("unauthorized_service")
			a.logger.Error(c,
				"unauthorized_service",
				zap.Error(err),
				zap.String("payment-provider-id", ID),
			)

			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(), constant.ContextKey("x-payment-provider"), ppbc,
			),
		)
		ctx.Next()
	}
}

func (a *authMiddleware) AuthenticateMerchant() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		c := ctx.Request.Context()

		payload, err := a.VerifyPasetoToken(ctx)
		if err != nil {
			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		merchantKey, err := a.merchant.GetMerchantKeyByMerchantID(ctx, payload.MerchantID)
		if err != nil {
			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		if merchantKey.TokenID != payload.TokenID {
			err := errors.ErrAuthError.New("merchant unauthorized")
			a.logger.Error(c, "merchant unauthorized", zap.Error(err))
			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		if merchantKey.Merchant.Status != constant.StatusActive {
			err := errors.ErrInvalidAccessToken.New(
				fmt.Sprintf("unable to proced with the request, merchant status is %v",
					merchantKey.Merchant.Status))
			a.logger.Error(c,
				fmt.Sprintf("unable to proced with the request, merchant status is %v",
					merchantKey.Merchant.Status),
				zap.Error(err))

			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(), constant.ContextKey("x-merchant"), merchantKey.Merchant,
			),
		)
		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(), constant.ContextKey("x-tenant"), merchantKey.Merchant.ID.String(),
			),
		)

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(), constant.ContextKey(constant.AuthorizationPayloadKey), payload,
			),
		)

		ctx.Next()
	}
}
func (a *authMiddleware) VerifyPasetoToken(ctx *gin.Context) (*token.Payload, error) {
	c := ctx.Request.Context()
	// TODO: authenticate merchant
	authorizationHeader := ctx.GetHeader(constant.AuthorizationHeaderkey)
	if len(authorizationHeader) == 0 {
		err := errors.ErrAuthError.New("authorization Header is not provided")

		a.logger.Error(c, "authorization Header is not provided")

		return nil, err
	}

	fields := strings.Fields(authorizationHeader)
	if len(fields) < 2 {
		err := errors.ErrAuthError.New("invalid authorization header format")

		a.logger.Error(c, "invalid authorization header format")

		return nil, err
	}

	authorizationType := fields[0]
	if authorizationType != constant.AuthorizationTypeBearer {
		err := errors.ErrAuthError.New(fmt.Sprintf("unsupported authorization type: %s", authorizationType))
		a.logger.Error(c, "unsupported authorization type: "+authorizationType, zap.Error(err))

		return nil, err
	}

	accessToken := fields[1]

	payload, err := a.maker.VerifyPasetoToken(accessToken)
	if payload == nil {
		a.logger.Error(ctx, "the payload is nil", zap.Error(err))
		return nil, err
	}

	if err != nil {
		err = errors.ErrAuthError.Wrap(err, "unsupported authorization type")
		a.logger.Error(c, "unsupported authorization type", zap.Error(err))

		return nil, err
	}

	return payload, nil
}

func (a *authMiddleware) AuthenticateThirdParty() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		c := ctx.Request.Context()

		reqToken := cbemobile.TokenRequest{}
		if err := ctx.ShouldBind(&reqToken); err != nil {
			err := errors.ErrBadRequest.Wrap(err, "error binding request")

			a.logger.Error(ctx, "error binding request")
			response.CBETokenErrorResponse(ctx, err)
			ctx.Abort()

			return
		}

		payload, err := a.maker.VerifyPasetoToken(reqToken.ClientSecret)
		if payload == nil {
			a.logger.Error(ctx, "the payload is nil", zap.Error(err))
			err := errors.ErrAuthError.New("invalid token")
			response.CBETokenErrorResponse(ctx, err)
			ctx.Abort()

			return
		}

		if err != nil {
			err = errors.ErrAuthError.Wrap(err, "unsupported authorization type")
			a.logger.Error(c, "unsupported authorization type", zap.Error(err))
			response.CBETokenErrorResponse(ctx, err)
			ctx.Abort()

			return
		}

		merchantKey, err := a.merchant.GetMerchantPaymentKeyByMerchantID(ctx, payload.MerchantID,
			payload.ThirdPartyID)
		if err != nil {
			response.CBETokenErrorResponse(ctx, err)
			ctx.Abort()

			return
		}

		if merchantKey.TokenID != payload.TokenID {
			err := errors.ErrAuthError.New("merchant unauthorized")
			a.logger.Error(c, "merchant unauthorized", zap.Error(err))
			response.CBETokenErrorResponse(ctx, err)
			ctx.Abort()

			return
		}

		if merchantKey.PaymentMethodID != payload.ThirdPartyID {
			err := errors.ErrAuthError.New("third party unauthorized")
			a.logger.Error(c, "third party unauthorized", zap.Error(err))
			response.CBETokenErrorResponse(ctx, err)
			ctx.Abort()

			return
		}

		if merchantKey.Merchant.Status != constant.StatusActive {
			err := errors.ErrInvalidAccessToken.New(
				fmt.Sprintf("unable to proced with the request, merchant status is %v",
					merchantKey.Merchant.Status))
			a.logger.Error(c,
				fmt.Sprintf("unable to proced with the request, merchant status is %v",
					merchantKey.Merchant.Status),
				zap.Error(err))
			response.CBETokenErrorResponse(ctx, err)
			ctx.Abort()

			return
		}

		if reqToken.ClientID != merchantKey.ClientID {
			err := errors.ErrAuthError.New("client id mismatch")
			a.logger.Error(c, "client id mismatch", zap.Error(err))
			response.CBETokenErrorResponse(ctx, err)
			ctx.Abort()

			return
		}

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(), constant.ContextKey("x-merchant-key"), *merchantKey,
			),
		)
		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(), constant.ContextKey(constant.AuthorizationPayloadKey), payload,
			),
		)

		ctx.Next()
	}
}
func (a *authMiddleware) AuthenticateBiller() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		c := ctx.Request.Context()

		payload, err := a.VerifyPasetoToken(ctx)
		if err != nil {
			response.CBEMobileErrorResponse(ctx, err)
			ctx.Abort()

			return
		}

		merchantKey, err := a.merchant.GetMerchantPaymentKeyByMerchantID(ctx, payload.MerchantID,
			payload.ThirdPartyID)
		if err != nil {
			response.CBEMobileErrorResponse(ctx, err)
			ctx.Abort()

			return
		}

		if merchantKey.Merchant.Status != constant.StatusActive {
			err := errors.ErrInvalidAccessToken.New(
				fmt.Sprintf("unable to proced with the request, merchant status is %v",
					merchantKey.Merchant.Status))
			a.logger.Error(c,
				fmt.Sprintf("unable to proced with the request, merchant status is %v",
					merchantKey.Merchant.Status),
				zap.Error(err))
			response.CBEMobileErrorResponse(ctx, err)
			ctx.Abort()

			return
		}

		if merchantKey.PaymentMethodID != payload.ThirdPartyID {
			err := errors.ErrAuthError.New("third party unauthorized")
			a.logger.Error(c, "third party unauthorized", zap.Error(err))
			response.CBETokenErrorResponse(ctx, err)
			ctx.Abort()

			return
		}

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(), constant.ContextKey("x-merchant-key"), *merchantKey,
			),
		)
		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(), constant.ContextKey(constant.AuthorizationPayloadKey), payload,
			),
		)

		ctx.Next()
	}
}
func AddDomainAndTenantInfo(domain state.Domain) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var tenant string
		if domain.Name == string(constant.Merchant) {
			tenant = ctx.Param("merchant_id")
		} else {
			tenant = domain.Name
		}

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				context.WithValue(
					ctx.Request.Context(), constant.ContextKey("x-tenant"), tenant,
				),
				constant.ContextKey("x-domain"), domain.Name),
		)
	}
}

func (a *authMiddleware) Authorize() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		c := ctx.Request.Context()

		request := utils.GetAuthParameters(ctx.Request.Context())
		if err := request.Validate(); err != nil {
			err := errors.ErrInvalidUserInput.Wrap(err, "invalid permission parameter")
			a.logger.Error(c, "invalid input", zap.Error(err))
			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		strDomain, ok := c.Value("x-domain").(string)
		if !ok || strDomain == "" {
			err := errors.ErrBadRequest.New("invalid domain")

			a.logger.Error(c, "invalid domain", zap.String("domain", strDomain))
			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		allow, err := a.opa.Authorize(ctx, request)
		if err != nil {
			err := errors.ErrAcessError.Wrap(err, "Access denied")
			a.logger.Error(c, "error while authorizing the user",
				zap.Error(err),
				zap.String("user-id", request.Subject),
				zap.String("tenant", request.Tenant),
				zap.String("action", request.Action),
				zap.String("resource", request.Resource),
			)

			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		if !allow {
			err := errors.ErrAcessError.Wrap(err, "Access denied")
			a.logger.Error(c,
				"access denied",
				zap.Error(err),
				zap.String("user-id", request.Subject),
				zap.String("tenant", request.Tenant),
				zap.String("action", request.Action),
				zap.String("resource", request.Resource),
			)

			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		switch constant.Domain(strDomain) {
		case constant.Merchant, constant.Internal:
			merchantID, err := uuid.Parse(request.Tenant)
			if err != nil {
				err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")
				a.logger.Error(c, "invalid tenant/merchant id",
					zap.Error(err),
					zap.String("merchant-id", request.Tenant))

				_ = ctx.Error(err)
				ctx.Abort()

				return
			}

			merchant, err := a.merchant.GetMerchantByID(ctx.Request.Context(), merchantID)
			if err != nil {
				_ = ctx.Error(err)
				ctx.Abort()

				return
			}

			if merchant.Status == constant.StatusPending {
				err := errors.ErrForbidden.New(
					"Merchant account is pending activation. Please complete your account verification process.")
				a.logger.Error(c, "merchant account is pending activation",
					zap.Any("merchant-id", merchantID),
					zap.String("status", string(merchant.Status)),
					zap.Error(err))

				_ = ctx.Error(err)
				ctx.Abort()

				return
			}

			if merchant.Status != constant.StatusActive {
				err := errors.ErrAcessError.New(
					"Your merchant account has been deactivated, Please activate your merchant account.")
				a.logger.Error(c, "merchant is deactivated!",
					zap.Any("merchant-id", merchantID),
					zap.Error(err))

				_ = ctx.Error(err)
				ctx.Abort()

				return
			}
		}

		ctx.Next()
	}
}

func AddPermissionData(statement opa.Statement) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				context.WithValue(
					ctx.Request.Context(),
					constant.ContextKey("x-action"),
					statement.Action,
				),
				constant.ContextKey("x-resource"),
				statement.Resource,
			),
		)
	}
}

// ExtractsResource fetches required resource field specified by param and resource parameters.
// It sets the fetched value to gin context with x-subject key
//
//nolint:revive //to be used in the future for resource authorization
func (a *authMiddleware) ExtractsResource(param, resource string) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var owner uuid.UUID
		//resource to be searched for
		switch resource {
		case "payment":
			// payment, err := a..Account.GetPayment(ctx, ctx.Param(param))
			// if err != nil {
			// 	_ = ctx.Error(err)
			// 	ctx.Abort()
			// 	return
			// }
			// owner = payment.UserID
		}

		rs, ok := ctx.Request.Context().Value("x-resource").(string)
		if !ok {
			err := errors.ErrAuthError.New("unable to extract resource")
			a.logger.Error(ctx.Request.Context(), "unable to extract resource", zap.Error(err))
			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(), constant.ContextKey("x-resource"), strings.Replace(
					rs,
					"${username}", owner.String(),
					1,
				),
			),
		)

		ctx.Next()
	}
}

func (a *authMiddleware) ExtractFields() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		c := ctx.Request.Context()

		var input map[string]interface{}

		err := ctx.ShouldBindBodyWith(&input, binding.JSON)
		if err != nil {
			err := errors.ErrInvalidUserInput.Wrap(err, "unable to bind input")
			a.logger.Error(c, "unable to bind input", zap.Error(err))
			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		var keys []string

		r := reflect.ValueOf(input)

		iter := r.MapRange()
		for iter.Next() {
			keys = append(keys, fmt.Sprint(iter.Key()))
		}

		if len(keys) == 0 {
			keys = append(keys, "*")
		}

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(),
				constant.ContextKey("fields"),
				keys,
			),
		)

		ctx.Next()
	}
}

func (a *authMiddleware) Authenticate() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		c := ctx.Request.Context()
		bearer := "Bearer "
		authHeader := ctx.GetHeader("Authorization")

		if !strings.HasPrefix(authHeader, bearer) {
			err := errors.ErrInvalidAccessToken.New("Unauthorized")
			a.logger.Warn(c, "invalid authorization header format", zap.Error(err))

			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		tokenString := authHeader[len(bearer):]

		valid, claims := a.maker.VerifyJwtToken(jwt.SigningMethodPS512, tokenString)
		if !valid {
			err := errors.ErrInvalidAccessToken.New("Unauthorized")
			a.logger.Error(c, "invalid token was tried", zap.Error(err))

			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		// check if token is from this client
		if len(claims.Audience) != 0 {
			if !util.Contains(a.clientID, claims.Audience) { // if this token is not for us
				// TODO: check scope
				err := errors.ErrInvalidAccessToken.New("Unauthorized")
				a.logger.Error(c, "token didn't have the required scope",
					zap.Any("claims", claims),
					zap.Error(err))

				_ = ctx.Error(err)
				ctx.Abort()

				return
			}
		} else {
			err := errors.ErrInvalidAccessToken.New("Unauthorized")
			a.logger.Warn(c, "token without an audience was used!",
				zap.Any("claims", claims),
				zap.Error(err))

			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		user, err := a.user.GetUserByID(ctx.Request.Context(), claims.Subject)
		if err != nil {
			a.logger.Warn(c, "error while getting enriched user information",
				zap.Any("claims", claims),
				zap.Error(err))

			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		if user.Status != constant.StatusActive {
			err := errors.ErrInvalidAccessToken.New(
				"Your account has been deactivated, Please activate your account.")
			a.logger.Error(c, "user is deactivated!",
				zap.Any("claims", claims),
				zap.Error(err))

			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				context.WithValue(
					ctx.Request.Context(),
					constant.ContextKey("x-user-id"),
					claims.Subject,
				),
				constant.ContextKey("x-user"),
				user,
			),
		)

		ctx.Next()
	}
}

// AuthenticatePIN validates PIN from request body (JSON or form data)
// Uses body caching for JSON so downstream handlers can bind again
func (a *authMiddleware) AuthenticatePIN() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		// Extract user
		ssoID, ok := ctx.Value("x-user-id").(string)
		if !ok {
			err := errors.ErrAuthError.New("user not authenticated")

			a.logger.Error(ctx, "user not authenticated for PIN verification",
				zap.String("ip", c.ClientIP()))

			_ = c.Error(err)
			c.Abort()

			return
		}

		// Detect content type
		contentType := strings.ToLower(c.GetHeader("Content-Type"))

		var (
			pinReq    dto.VerifyPinRequest
			bindErr   error
			pinSource string
		)

		var bodyBytes []byte

		if c.Request.Body != nil && c.Request.ContentLength > 0 {
			var err error

			bodyBytes, err = io.ReadAll(c.Request.Body)
			if err != nil {
				_ = c.Error(errors.ErrBadRequest.New("failed to read request body"))
				c.Abort()

				return
			}
			// reset for Gin
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
		}

		switch {
		case strings.HasPrefix(contentType, "application/json"):
			if len(bodyBytes) > 0 {
				// Bind from copied body
				bindErr = json.Unmarshal(bodyBytes, &pinReq)
			}

			pinSource = "json_body"

			// reset again so handler can bind as usual
			c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

		case strings.HasPrefix(contentType, "application/x-www-form-urlencoded"),
			strings.HasPrefix(contentType, "multipart/form-data"):
			bindErr = c.ShouldBind(&pinReq)
			pinSource = "form_body"

		default:
			err := errors.ErrBadRequest.New("unsupported content type")

			a.logger.Error(ctx, "unsupported content type",
				zap.String("content_type", contentType))

			_ = c.Error(err)
			c.Abort()

			return
		}

		// Check binding result
		if bindErr != nil || pinReq.Pin == "" {
			err := errors.ErrBadRequest.New("PIN is required in request body")

			a.logger.Error(ctx, "PIN not provided or invalid",
				zap.String("sso_id", ssoID),
				zap.String("ip", c.ClientIP()),
				zap.String("supported_methods", "json_body|form_body"),
				zap.Error(bindErr))

			_ = c.Error(err)
			c.Abort()

			return
		}

		// Add audit info
		ctx = context.WithValue(ctx, constant.ContextKey("pin_source"), pinSource)
		c.Request = c.Request.WithContext(ctx)

		// Validate PIN
		if err := a.sessionManager.ValidatePIN(ctx, ssoID, pinReq.Pin); err != nil {
			a.logger.Warn(ctx, "PIN validation failed",
				zap.String("sso_id", ssoID),
				zap.String("pin_source", pinSource),
				zap.String("ip", c.ClientIP()),
				zap.Error(err))

			_ = c.Error(err)
			c.Abort()

			return
		}

		c.Next()
	}
}

// SessionTimeoutCheck checks for session timeout and idle timeout
func (a *authMiddleware) SessionTimeoutCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx := c.Request.Context()

		ssoID, ok := ctx.Value("x-user-id").(string)
		if !ok {
			err := errors.ErrAuthError.New("user not authenticated")

			a.logger.Error(ctx, "user not authenticated for session check", zap.String("ip", c.ClientIP()))
			_ = c.Error(err)
			c.Abort()

			return
		}

		// Check if user is locked
		if locked, lockData, err := a.sessionManager.IsUserLocked(ctx, ssoID, "login"); err != nil {
			_ = c.Error(err)
			c.Abort()

			return
		} else if locked {
			err := errors.ErrAuthError.New(fmt.Sprintf("Account locked until %v", lockData.LockedUntil))
			a.logger.Warn(ctx,
				"Session creation attempt on locked account",
				zap.String("sso_id", ssoID),
				zap.Time("locked_until", lockData.LockedUntil),
			)

			_ = c.Error(err)
			c.Abort()

			return
		}

		// Validate session using RedisSessionManager
		sessionData, err := a.sessionManager.ValidateSession(ctx, ssoID, utils.GetClientInfo(c))
		if err != nil {
			c.Header("WWW-Authenticate", "PIN required")
			a.logger.Warn(ctx,
				"Session validation failed",
				zap.String("sso_id", ssoID),
				zap.Error(err),
			)
			c.AbortWithStatusJSON(401, gin.H{"error": "Session expired or invalid"})

			return
		}

		// Check idle timeout
		if !sessionData.LastActivityAt.IsZero() {
			idleTime := time.Since(sessionData.LastActivityAt)
			if idleTime >= a.authConfig.IdleTimeout {
				if a.authConfig.RequirePinAfterIdle {
					c.Header("WWW-Authenticate", "PIN required")
					a.logger.Warn(ctx,
						"PIN required due to idle timeout",
						zap.String("sso_id", ssoID),
						zap.Duration("idle_time", idleTime),
					)
					c.AbortWithStatusJSON(401, gin.H{"error": "PIN required due to idle timeout"})

					return
				}

				a.logger.Warn(ctx,
					"Session expired due to inactivity",
					zap.String("sso_id", ssoID),
					zap.Duration("idle_time", idleTime),
				)
				c.AbortWithStatusJSON(401, gin.H{"error": "Session expired due to inactivity"})

				return
			}
		}

		c.Next()
	}
}
