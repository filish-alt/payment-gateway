package auth

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type auth struct {
	logger         logit.Logger
	authModule     module.Auth
	contextTimeout time.Duration
}

func Init(logger logit.Logger, authModule module.Auth, contextTimeout time.Duration) rest.Auth {
	return &auth{
		logger:         logger,
		authModule:     authModule,
		contextTimeout: contextTimeout,
	}
}

// Token fetches a new access token for a user
//
//	@Summary		fetches a new access token for a user
//	@Description	fetches a new access token for a user logged on the sso
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string				false	"merchant id"
//	@param			tokenRequest	body		dto.SSOTokenRequest	true	"auth"
//	@Success		201				{object}	dto.SSOTokenResponse
//	@Success		200				{object}	dto.SSOTokenResponse
//	@Router			/auth/token [post]
//	@Router			/merchants/{merchant_id}/auth/token [post]
//	@Router			/system/auth/token [post]
func (a *auth) Token(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
	defer cancel()

	var authRequest dto.SSOTokenRequest

	err := c.ShouldBind(&authRequest)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")

		a.logger.Error(ctx, "failed to bind auth request")
		_ = c.Error(err)

		return
	}

	// call auth module to get access token
	token, isNew, err := a.authModule.Token(ctx, &authRequest)
	if err != nil {
		_ = c.Error(err)
		return
	}

	// return access token
	statusCode := http.StatusOK
	if isNew {
		statusCode = http.StatusCreated
	}

	response.SendSuccessResponse(c, statusCode, token, nil)
}

// SetPin is used to set a new PIN for a user
//
//	@Summary		Set PIN
//	@Description	This endpoint sets a new PIN for a user
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.SetPinRequest		true	"Set Pin Request"
//	@Success		201		{object}	doc.SuccessResponse		"PIN set successfully"
//	@Failure		400		{object}	response.ErrorResponse	"Invalid request"
//	@Security		BearerAuth
//	@Router			/auth/set-pin [post]
func (a *auth) SetPin(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
	defer cancel()

	var req dto.SetPinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "Invalid request")
		a.logger.Error(ctx, "unable to bind set pin request", zap.Error(err))
		_ = c.Error(err)

		return
	}

	ssoID, ok := ctx.Value("x-user-id").(string)
	if !ok {
		err := errors.ErrInvalidUserInput.New("unable to get sso id from context")
		a.logger.Error(ctx, "unable to get sso id from context", zap.Error(err))
		_ = c.Error(err)

		return
	}

	err := a.authModule.SetPin(ctx, ssoID, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, nil, nil)
}

// VerifyPin is used to verify a user's PIN
//
//	@Summary		Verify PIN
//	@Description	This endpoint verifies a user's PIN
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.VerifyPinRequest											true	"Verify PIN Request"
//	@Success		200		{object}	doc.SuccessResponse{data=dto.SessionData,meta_data=interface{}}	"PIN verified successfully"
//	@Failure		400		{object}	response.ErrorResponse											"Invalid request"
//	@Security		BearerAuth
//	@Router			/auth/verify-pin [post]
func (a *auth) VerifyPin(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
	defer cancel()

	var req dto.VerifyPinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "Invalid request")
		a.logger.Error(ctx, "unable to bind verify pin request", zap.Error(err))
		_ = c.Error(err)

		return
	}

	ssoID, ok := ctx.Value("x-user-id").(string)
	if !ok {
		err := errors.ErrInvalidUserInput.New("unable to get sso id from context")
		a.logger.Error(ctx, "unable to get sso id from context", zap.Error(err))
		_ = c.Error(err)

		return
	}

	err := a.authModule.ValidatePIN(ctx, ssoID, req.Pin)
	if err != nil {
		_ = c.Error(err)
		return
	}

	sessionData, err := a.authModule.HandleSession(ctx, ssoID, utils.GetClientInfo(c))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, sessionData, nil)
}

// ForgetPin is used to update a user's PIN
//
//	@Summary		Forget PIN
//	@Description	This endpoint updates a user's PIN after verifying the current PIN
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.SetPinRequest		true	"Forget Pin Request"
//	@Success		200		{object}	doc.SuccessResponse		"PIN updated successfully"
//	@Failure		400		{object}	response.ErrorResponse	"Invalid request"
//	@Security		BearerAuth
//	@Router			/auth/forget-pin [post]
func (a *auth) ForgetPin(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
	defer cancel()

	var req dto.SetPinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "Invalid request")
		a.logger.Error(ctx, "unable to bind update pin request", zap.Error(err))
		_ = c.Error(err)

		return
	}

	ssoID, ok := ctx.Value("x-user-id").(string)
	if !ok {
		err := errors.ErrInvalidUserInput.New("unable to get sso id from context")
		a.logger.Error(ctx, "unable to get sso id from context", zap.Error(err))
		_ = c.Error(err)

		return
	}

	err := a.authModule.ForgetPin(ctx, ssoID, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, nil, nil)
}

// ResetPin is used to reset a user's PIN
//
//	@Summary		Reset PIN
//	@Description	This endpoint resets a user's PIN
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.ResetPinRequest		true	"Reset Pin Request"
//	@Success		200		{object}	doc.SuccessResponse		"PIN reset successfully"
//	@Failure		400		{object}	response.ErrorResponse	"Invalid request"
//	@Security		BearerAuth
//	@Router			/auth/reset-pin [post]
func (a *auth) ResetPin(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
	defer cancel()

	var req dto.ResetPinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "Invalid request")
		a.logger.Error(ctx, "unable to bind reset pin request", zap.Error(err))
		_ = c.Error(err)

		return
	}

	ssoID, ok := ctx.Value("x-user-id").(string)
	if !ok {
		err := errors.ErrInvalidUserInput.New("unable to get sso id from context")
		a.logger.Error(ctx, "unable to get sso id from context", zap.Error(err))
		_ = c.Error(err)

		return
	}

	err := a.authModule.ResetPin(ctx, ssoID, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, nil, nil)
}

// ConfirmResetPin is used to confirm resetting a user's PIN with OTP
//
//	@Summary		Confirm Reset PIN
//	@Description	This endpoint confirms reset of a user's PIN using OTP
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		dto.ConfirmResetPinRequest	true	"Confirm Reset PIN Request"
//	@Success		200		{object}	doc.SuccessResponse			"PIN reset confirmed"
//	@Failure		400		{object}	response.ErrorResponse		"Invalid request"
//	@Security		BearerAuth
//	@Router			/auth/reset-pin/confirm [post]
func (a *auth) ConfirmResetPin(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
	defer cancel()

	var req dto.ConfirmResetPinRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "Invalid request")
		a.logger.Error(ctx, "unable to bind reset pin request", zap.Error(err))
		_ = c.Error(err)

		return
	}

	ssoID, ok := ctx.Value("x-user-id").(string)
	if !ok {
		err := errors.ErrInvalidUserInput.New("unable to get sso id from context")
		a.logger.Error(ctx, "unable to get sso id from context", zap.Error(err))
		_ = c.Error(err)

		return
	}

	err := a.authModule.ApproveResetPin(ctx, ssoID, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, nil, nil)
}

// GetPinStatus returns the status of the user's PIN
//
//	@Summary		Get PIN Status
//	@Description	This endpoint returns the status of a user's PIN
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Success		200	{object}	doc.SuccessResponse{data=dto.UserSecurityStatus,meta_data=interface{}}	"PIN status retrieved"
//	@Failure		400	{object}	response.ErrorResponse													"Invalid request"
//	@Security		BearerAuth
//	@Router			/auth/status [get]
func (a *auth) GetUserSecurityStatus(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
	defer cancel()

	ssoID, ok := ctx.Value("x-user-id").(string)
	if !ok {
		err := errors.ErrInvalidUserInput.New("unable to get sso id from context")
		a.logger.Error(ctx, "unable to get sso id from context", zap.Error(err))
		_ = c.Error(err)

		return
	}

	status, err := a.authModule.GetUserSecurityStatus(ctx, ssoID, utils.GetClientInfo(c))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, status, nil)
}

// BeginBiometricRegistration initiates WebAuthn credential registration
//
//	@Summary		Begin Biometric Registration
//	@Description	This endpoint initiates WebAuthn credential registration for biometric authentication
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			X-Device-Fingerprint	header		string																true	"Unique identifier for the client device"
//	@Success		200						{object}	doc.SuccessResponse{data=object,meta_data=interface{}}	"Registration options created"
//	@Failure		400						{object}	response.ErrorResponse												"Invalid request"
//	@Failure		401						{object}	response.ErrorResponse												"Unauthorized"
//	@Failure		500						{object}	response.ErrorResponse												"Internal server error"
//	@Security		BearerAuth
//	@Router			/auth/biometric/register/begin [post]
func (a *auth) BeginBiometricRegistration(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
	defer cancel()

	ssoID, ok := ctx.Value("x-user-id").(string)
	if !ok {
		err := errors.ErrInvalidUserInput.New("unable to get sso id from context")
		a.logger.Error(ctx, "unable to get sso id from context", zap.Error(err))
		_ = c.Error(err)
		return
	}

	options, err := a.authModule.BeginWebAuthnRegistration(ctx, ssoID, utils.GetClientInfo(c))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, options, nil)
}

// FinishBiometricRegistration completes WebAuthn credential registration
//
//	@Summary		Finish Biometric Registration
//	@Description	This endpoint completes WebAuthn credential registration using the credential creation response
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			X-Device-Fingerprint	header		string																true	"Unique identifier for the client device"
//	@Param			request					body		dto.FinishBiometricRegistrationRequest							true	"Registration completion request"
//	@Success		201						{object}	doc.SuccessResponse{data=dto.BiometricDevice,meta_data=interface{}}	"Registration completed"
//	@Failure		400						{object}	response.ErrorResponse												"Invalid request"
//	@Failure		401						{object}	response.ErrorResponse												"Unauthorized"
//	@Failure		500						{object}	response.ErrorResponse												"Internal server error"
//	@Security		BearerAuth
//	@Router			/auth/biometric/register/finish [post]
func (a *auth) FinishBiometricRegistration(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
	defer cancel()

	var req dto.FinishBiometricRegistrationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "Invalid request")
		a.logger.Error(ctx, "unable to bind finish registration request", zap.Error(err))
		_ = c.Error(err)
		return
	}

	ssoID, ok := ctx.Value("x-user-id").(string)
	if !ok {
		err := errors.ErrInvalidUserInput.New("unable to get sso id from context")
		a.logger.Error(ctx, "unable to get sso id from context", zap.Error(err))
		_ = c.Error(err)
		return
	}

	data, err := a.authModule.FinishWebAuthnRegistration(ctx, ssoID, utils.GetClientInfo(c), req.DeviceName, &req.CredentialCreationResponse)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
}

// BeginBiometricAuthentication initiates WebAuthn assertion for authentication
//
//	@Summary		Begin Biometric Authentication
//	@Description	This endpoint initiates WebAuthn assertion for biometric authentication
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			X-Device-Fingerprint	header		string																	true	"Unique identifier for the client device"
//	@Success		200						{object}	doc.SuccessResponse{data=object,meta_data=interface{}}	"Authentication options created"
//	@Failure		400						{object}	response.ErrorResponse													"Invalid request"
//	@Failure		401						{object}	response.ErrorResponse													"Unauthorized"
//	@Failure		500						{object}	response.ErrorResponse													"Internal server error"
//	@Security		BearerAuth
//	@Router			/auth/biometric/authenticate/begin [post]
func (a *auth) BeginBiometricAuthentication(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
	defer cancel()

	ssoID, ok := ctx.Value("x-user-id").(string)
	if !ok {
		err := errors.ErrInvalidUserInput.New("unable to get sso id from context")
		a.logger.Error(ctx, "unable to get sso id from context", zap.Error(err))
		_ = c.Error(err)
		return
	}

	options, err := a.authModule.BeginWebAuthnAuthentication(ctx, ssoID, utils.GetClientInfo(c))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, options, nil)
}

// FinishBiometricAuthentication completes WebAuthn assertion verification
//
//	@Summary		Finish Biometric Authentication
//	@Description	This endpoint completes WebAuthn assertion verification for biometric authentication
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			X-Device-Fingerprint	header		string															true	"Unique identifier for the client device"
//	@Param			request					body		dto.FinishBiometricAuthenticationRequest						true	"Authentication completion request"
//	@Success		200						{object}	doc.SuccessResponse{data=dto.SessionData,meta_data=interface{}}	"Authentication successful"
//	@Failure		400						{object}	response.ErrorResponse											"Invalid request"
//	@Failure		401						{object}	response.ErrorResponse											"Unauthorized"
//	@Failure		403						{object}	response.ErrorResponse											"Forbidden or authentication failed"
//	@Failure		500						{object}	response.ErrorResponse											"Internal server error"
//	@Security		BearerAuth
//	@Router			/auth/biometric/authenticate/finish [post]
func (a *auth) FinishBiometricAuthentication(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
	defer cancel()

	var req dto.FinishBiometricAuthenticationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "Invalid request")
		a.logger.Error(ctx, "unable to bind finish authentication request", zap.Error(err))
		_ = c.Error(err)
		return
	}

	ssoID, ok := ctx.Value("x-user-id").(string)
	if !ok {
		err := errors.ErrInvalidUserInput.New("unable to get sso id from context")
		a.logger.Error(ctx, "unable to get sso id from context", zap.Error(err))
		_ = c.Error(err)
		return
	}

	err := a.authModule.FinishWebAuthnAuthentication(ctx, ssoID, utils.GetClientInfo(c), &req.CredentialAssertionResponse)
	if err != nil {
		_ = c.Error(err)
		return
	}

	sessionData, err := a.authModule.HandleSession(ctx, ssoID, utils.GetClientInfo(c))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, sessionData, nil)
}

// // GenerateLoginChallenge initiates a biometric login challenge for the user.
// //
// //	@Summary		Generate Biometric Login Challenge
// //	@Description	This endpoint generates a biometric challenge for login, based on the user's device and identity.
// //	@Tags			auth
// //	@Accept			json
// //	@Produce		json
// //	@Param			X-Device-Fingerprint	header		string																	true	"Unique identifier for the client device"
// //	@Success		201						{object}	doc.SuccessResponse{data=dto.BiometricChallenge,meta_data=interface{}}	"Created"
// //	@Failure		400						{object}	response.ErrorResponse													"Invalid request"
// //	@Failure		401						{object}	response.ErrorResponse													"Unauthorized"
// //	@Failure		500						{object}	response.ErrorResponse													"Internal server error"
// //	@Security		BearerAuth
// //	@Router			/auth/biometric/challenge [post]
// func (a *auth) GenerateEnrollChallenge(c *gin.Context) {
// 	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
// 	defer cancel()

// 	ssoID, ok := ctx.Value("x-user-id").(string)
// 	if !ok {
// 		err := errors.ErrInvalidUserInput.New("unable to get sso id from context")
// 		a.logger.Error(ctx, "unable to get sso id from context", zap.Error(err))
// 		_ = c.Error(err)

// 		return
// 	}

// 	data, err := a.authModule.GenerateEnrollChallenge(ctx, ssoID)
// 	if err != nil {
// 		_ = c.Error(err)
// 		return
// 	}

// 	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
// }

// // EnrollBiometricDevice is used to enroll a new biometric device for the user
// //
// //	@Summary		Enroll Biometric Device
// //	@Description	This endpoint registers a new biometric device by storing its public key and name
// //	@Tags			auth
// //	@Accept			json
// //	@Produce		json
// //	@Param			X-Device-Fingerprint	header		string																true	"Unique identifier for the client device"
// //	@Param			request					body		dto.EnrollBiometricRequest											true	"Enroll Biometric Request"
// //	@Success		201						{object}	doc.SuccessResponse{data=dto.BiometricDevice,meta_data=interface{}}	"enrolled"
// //	@Failure		400						{object}	response.ErrorResponse												"Invalid request"
// //	@Failure		401						{object}	response.ErrorResponse												"Unauthorized"
// //	@Failure		500						{object}	response.ErrorResponse												"Internal server error"
// //	@Security		BearerAuth
// //	@Router			/auth/biometric/enroll [post]
// func (a *auth) EnrollBiometricDevice(c *gin.Context) {
// 	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
// 	defer cancel()

// 	var req dto.EnrollBiometricRequest
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		err = errors.ErrInvalidUserInput.Wrap(err, "Invalid request")
// 		a.logger.Error(ctx, "unable to bind enroll biometric request", zap.Error(err))
// 		_ = c.Error(err)

// 		return
// 	}

// 	ssoID, ok := ctx.Value("x-user-id").(string)
// 	if !ok {
// 		err := errors.ErrInvalidUserInput.New("unable to get sso id from context")
// 		a.logger.Error(ctx, "unable to get sso id from context", zap.Error(err))
// 		_ = c.Error(err)

// 		return
// 	}

// 	data, err := a.authModule.EnrollBiometricDevice(ctx, ssoID, utils.GetClientInfo(c), req)
// 	if err != nil {
// 		_ = c.Error(err)
// 		return
// 	}

// 	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
// }

// // GenerateLoginChallenge initiates a biometric login challenge for the user.
// //
// //	@Summary		Generate Biometric Login Challenge
// //	@Description	This endpoint generates a biometric challenge for login, based on the user's device and identity.
// //	@Tags			auth
// //	@Accept			json
// //	@Produce		json
// //	@Param			X-Device-Fingerprint	header		string																	true	"Unique identifier for the client device"
// //	@Success		201						{object}	doc.SuccessResponse{data=dto.BiometricChallenge,meta_data=interface{}}	"Created"
// //	@Failure		400						{object}	response.ErrorResponse													"Invalid request"
// //	@Failure		401						{object}	response.ErrorResponse													"Unauthorized"
// //	@Failure		500						{object}	response.ErrorResponse													"Internal server error"
// //	@Security		BearerAuth
// //	@Router			/auth/biometric/challenge [post]
// func (a *auth) GenerateLoginChallenge(c *gin.Context) {
// 	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
// 	defer cancel()

// 	ssoID, ok := ctx.Value("x-user-id").(string)
// 	if !ok {
// 		err := errors.ErrInvalidUserInput.New("unable to get sso id from context")
// 		a.logger.Error(ctx, "unable to get sso id from context", zap.Error(err))
// 		_ = c.Error(err)

// 		return
// 	}

// 	data, err := a.authModule.GenerateLoginChallenge(ctx, ssoID, utils.GetClientInfo(c))
// 	if err != nil {
// 		_ = c.Error(err)
// 		return
// 	}

// 	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
// }

// // VerifyBiometricLogin is used to authenticate a user using biometric login (fingerprint)
// //
// //	@Summary		Verify Biometric Login
// //	@Description	This endpoint verifies a biometric login request using a signed challenge and enrolled device
// //	@Tags			auth
// //	@Accept			json
// //	@Produce		json
// //	@Param			X-Device-Fingerprint	header		string															true	"Unique identifier for the client device"
// //	@Param			request					body		dto.VerifyBiometricRequest										true	"Verify Biometric Request"
// //	@Success		200						{object}	doc.SuccessResponse{data=dto.SessionData,meta_data=interface{}}	"login successful"
// //	@Failure		400						{object}	response.ErrorResponse											"Invalid request"
// //	@Failure		401						{object}	response.ErrorResponse											"Unauthorized"
// //	@Failure		403						{object}	response.ErrorResponse											"Forbidden or biometric verification failed"
// //	@Failure		500						{object}	response.ErrorResponse											"Internal server error"
// //	@Security		BearerAuth
// //	@Router			/auth/biometric/verify [post]
// func (a *auth) VerifyBiometricLogin(c *gin.Context) {
// 	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
// 	defer cancel()

// 	var req dto.VerifyBiometricRequest
// 	if err := c.ShouldBindJSON(&req); err != nil {
// 		err = errors.ErrInvalidUserInput.Wrap(err, "Invalid request")
// 		a.logger.Error(ctx, "unable to bind verify biometric request", zap.Error(err))
// 		_ = c.Error(err)

// 		return
// 	}

// 	ssoID, ok := ctx.Value("x-user-id").(string)
// 	if !ok {
// 		err := errors.ErrInvalidUserInput.New("unable to get sso id from context")
// 		a.logger.Error(ctx, "unable to get sso id from context", zap.Error(err))
// 		_ = c.Error(err)

// 		return
// 	}

// 	err := a.authModule.VerifyBiometricLogin(ctx, ssoID, utils.GetClientInfo(c), req)
// 	if err != nil {
// 		_ = c.Error(err)
// 		return
// 	}

// 	sessionData, err := a.authModule.HandleSession(ctx, ssoID, utils.GetClientInfo(c))
// 	if err != nil {
// 		_ = c.Error(err)
// 		return
// 	}

// 	response.SendSuccessResponse(c, http.StatusOK, sessionData, nil)
// }
