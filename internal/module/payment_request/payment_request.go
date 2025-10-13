package paymentrequest

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type paymentRequestModule struct {
	logger              logit.Logger
	sso                 platform.SSO
	paymentIntentRepo   storage.PaymentIntent
	paymentRequestRepo  storage.PaymentRequest
	configRepo          storage.Config
	userPersistence     storage.Users
	currencyPersistence storage.Currency
}

func Init(
	logger logit.Logger,
	sso platform.SSO,
	paymentIntentRepo storage.PaymentIntent,
	paymentRequestRepo storage.PaymentRequest,
	configRepo storage.Config,
	userPersistence storage.Users,
	currencyPersistence storage.Currency,
) module.PaymentRequest {
	return &paymentRequestModule{
		logger:              logger,
		sso:                 sso,
		paymentIntentRepo:   paymentIntentRepo,
		paymentRequestRepo:  paymentRequestRepo,
		configRepo:          configRepo,
		userPersistence:     userPersistence,
		currencyPersistence: currencyPersistence,
	}
}

// CreatePaymentRequest creates a new payment request
func (p *paymentRequestModule) CreatePaymentRequest(
	ctx context.Context,
	param dto.CreatePaymentRequest,
) (*dto.PaymentRequest, error) {
	requesterUser, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		p.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	if err := param.Validate(); err != nil {
		p.logger.Error(ctx, "invalid payment request data", zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid payment request data")
	}

	// Prevent self-requests
	if param.PayerID == requesterUser.SsoID {
		p.logger.Error(ctx, "cannot request money from yourself",
			zap.String("user_id", requesterUser.SsoID))

		return nil, errors.ErrInvalidUserInput.New("cannot request money from yourself")
	}

	// Validate that payer user exists and is active
	payer, err := p.userPersistence.GetUserByID(ctx, param.PayerID)
	if err != nil {
		return nil, err
	}

	if payer.Status != constant.StatusActive {
		p.logger.Error(ctx, "payer user is not active",
			zap.String("payer_id", param.PayerID),
			zap.String("status", string(payer.Status)))

		return nil, errors.ErrInvalidUserInput.New("payer user is not active")
	}

	if param.Note == "" {
		param.Note = fmt.Sprintf("Payment request from %s", requesterUser.FirstName)
	}

	request, err := p.paymentRequestRepo.CreatePaymentRequest(ctx, param, requesterUser.SsoID)
	if err != nil {
		return nil, err
	}

	request.Requester = &requesterUser.UserInfo
	request.Payer = &payer.UserInfo

	return request, nil
}

// GetPaymentRequest retrieves a payment request by ID
func (p *paymentRequestModule) GetPaymentRequest(
	ctx context.Context,
	requestID string,
) (*dto.PaymentRequest, error) {
	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		p.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	requestUUID, err := uuid.Parse(requestID)
	if err != nil {
		p.logger.Error(ctx, "invalid request id", zap.String("request-id", requestID), zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid request ID")
	}

	paymentRequest, err := p.paymentRequestRepo.GetPaymentRequestByID(ctx, requestUUID)
	if err != nil {
		return nil, err
	}

	// Check access: user must be either the requester or the payer
	if paymentRequest.RequesterID != user.SsoID && paymentRequest.PayerID != user.SsoID {
		p.logger.Error(ctx, "payment request not found or access denied",
			zap.String("user_id", user.SsoID),
			zap.String("requester_id", paymentRequest.RequesterID),
			zap.String("payer_id", paymentRequest.PayerID))

		return nil, errors.ErrNoRecordFound.New("payment request not found or access denied")
	}

	// Get requester information
	requester, err := p.userPersistence.GetUserByID(ctx, paymentRequest.RequesterID)
	if err != nil {
		return nil, err
	}

	paymentRequest.Requester = &requester.UserInfo

	// Get payer information
	payer, err := p.userPersistence.GetUserByID(ctx, paymentRequest.PayerID)
	if err != nil {
		return nil, err
	}

	paymentRequest.Payer = &payer.UserInfo

	return paymentRequest, nil
}

// AcceptPaymentRequest accepts a payment request and creates a payment intent
func (p *paymentRequestModule) AcceptPaymentRequest(
	ctx context.Context,
	requestID string,
	param dto.AcceptPaymentRequest,
) (*dto.PaymentIntent, error) {
	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		p.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	if err := param.Validate(); err != nil {
		p.logger.Error(ctx, "invalid payment request acceptance data", zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid payment request acceptance data")
	}

	requestUUID, err := uuid.Parse(requestID)
	if err != nil {
		p.logger.Error(ctx, "invalid request id", zap.String("request-id", requestID), zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid request ID")
	}

	// Get the payment request
	paymentRequest, err := p.paymentRequestRepo.GetPaymentRequestByID(ctx, requestUUID)
	if err != nil {
		return nil, err
	}

	// Verify user is the payer
	if paymentRequest.PayerID != user.SsoID {
		p.logger.Error(ctx, "payment request not found or access denied",
			zap.String("user_id", user.SsoID),
			zap.String("payer_id", paymentRequest.PayerID))

		return nil, errors.ErrNoRecordFound.New("payment request not found or access denied")
	}

	// Check if payment request can be accepted
	if !paymentRequest.CanAccept() {
		p.logger.Error(ctx, "payment request cannot be accepted",
			zap.String("status", string(paymentRequest.Status)),
			zap.Bool("is_expired", paymentRequest.IsExpired()))

		return nil, errors.ErrInvalidUserInput.New("payment request cannot be accepted")
	}

	// Get system configuration
	config, err := p.configRepo.GetConfig(ctx)
	if err != nil {
		return nil, err
	}

	// Generate unique reference for the transaction
	ref, err := utils.GenerateHash(uuid.NewString()+paymentRequest.ID.String()+user.SsoID, 8)
	if err != nil {
		p.logger.Error(ctx, "failed to generate payment reference", zap.Error(err))
		return nil, errors.ErrInternalServerError.Wrap(err, "failed to generate payment reference")
	}

	// Create payment intent for the accepted payment request
	paymentIntent, err := p.paymentIntentRepo.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		PaymentType:       constant.PaymentTypeP2P,
		Status:            constant.StatusPending,
		Amount:            paymentRequest.Amount,
		CurrencyID:        paymentRequest.CurrencyID,
		Description:       paymentRequest.Note,
		BillRefNO:         ref,
		ConfigVersion:     config.Version,
		PayerUserID:       paymentRequest.PayerID,
		ParticipantUserID: paymentRequest.RequesterID,
		ReturnURL:         param.ReturnURL,
		SplitBill:         constant.StatusBoolNO,
		PaymentRequestID:  paymentRequest.ID,
	})
	if err != nil {
		return nil, err
	}

	// Accept the payment request and link it to the payment intent
	_, err = p.paymentRequestRepo.AcceptPaymentRequest(
		ctx,
		requestUUID,
	)
	if err != nil {
		return nil, err
	}

	return paymentIntent, nil
}

// DeclinePaymentRequest declines a payment request
func (p *paymentRequestModule) DeclinePaymentRequest(
	ctx context.Context,
	requestID string,
	param dto.DeclinePaymentRequest,
) (*dto.PaymentRequest, error) {
	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		p.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	requestUUID, err := uuid.Parse(requestID)
	if err != nil {
		p.logger.Error(ctx, "invalid request id", zap.String("request-id", requestID), zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid request ID")
	}

	// Get the payment request
	paymentRequest, err := p.paymentRequestRepo.GetPaymentRequestByID(ctx, requestUUID)
	if err != nil {
		return nil, err
	}

	// Verify user is the payer
	if paymentRequest.PayerID != user.SsoID {
		p.logger.Error(ctx, "payment request not found or access denied",
			zap.String("user_id", user.SsoID),
			zap.String("payer_id", paymentRequest.PayerID))

		return nil, errors.ErrNoRecordFound.New("payment request not found or access denied")
	}

	// Check if payment request can be declined
	if !paymentRequest.CanDecline() {
		p.logger.Error(ctx, "payment request cannot be declined",
			zap.String("status", string(paymentRequest.Status)))

		return nil, errors.ErrInvalidUserInput.New("payment request cannot be declined")
	}

	if param.Reason == "" {
		param.Reason = "Declinend by requester"
	}

	requesterUser, err := p.userPersistence.GetUserByID(ctx, paymentRequest.RequesterID)
	if err != nil {
		return nil, err
	}

	request, err := p.paymentRequestRepo.DeclinePaymentRequest(ctx, requestUUID, param.Reason)
	if err != nil {
		return nil, err
	}

	request.Requester = &requesterUser.UserInfo
	request.Payer = &user.UserInfo

	return request, nil
}

// CancelPaymentRequest cancels a payment request
func (p *paymentRequestModule) CancelPaymentRequest(
	ctx context.Context,
	requestID string,
	param dto.CancelPaymentRequest,
) (*dto.PaymentRequest, error) {
	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		p.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	requestUUID, err := uuid.Parse(requestID)
	if err != nil {
		p.logger.Error(ctx, "invalid request id", zap.String("request-id", requestID), zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid request ID")
	}

	// Get the payment request
	paymentRequest, err := p.paymentRequestRepo.GetPaymentRequestByID(ctx, requestUUID)
	if err != nil {
		return nil, err
	}

	// Verify user is the requester
	if paymentRequest.RequesterID != user.SsoID {
		p.logger.Error(ctx, "payment request not found or access denied",
			zap.String("user_id", user.SsoID),
			zap.String("requester_id", paymentRequest.RequesterID))

		return nil, errors.ErrNoRecordFound.New("payment request not found or access denied")
	}

	// Check if payment request can be canceled
	if !paymentRequest.CanCancel() {
		p.logger.Error(ctx, "payment request cannot be canceled",
			zap.String("status", string(paymentRequest.Status)))

		return nil, errors.ErrInvalidUserInput.New("payment request cannot be canceled")
	}

	if param.Reason == "" {
		param.Reason = "Canceled by requester"
	}

	payerUser, err := p.userPersistence.GetUserByID(ctx, paymentRequest.PayerID)
	if err != nil {
		return nil, err
	}

	request, err := p.paymentRequestRepo.CancelPaymentRequest(ctx, requestUUID, param.Reason)
	if err != nil {
		return nil, err
	}

	request.Payer = &payerUser.UserInfo
	request.Requester = &user.UserInfo

	return request, nil
}

func (p *paymentRequestModule) ListPaymentRequests(
	ctx context.Context,
	param pagewave.PgnFltQueryParams,
) ([]dto.PaymentRequest, *response.MetaData, error) {
	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		p.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, nil, err
	}

	// Convert PgnFltQueryParams to FilterParams with appropriate field definitions
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:   "amount",
			Type:   pagewave.Number,
			DBName: "pr.amount",
		},
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{
				string(dto.PaymentRequestStatusPending),
				string(dto.PaymentRequestStatusAccepted),
				string(dto.PaymentRequestStatusDeclined),
				string(dto.PaymentRequestStatusPaid),
				string(dto.PaymentRequestStatusExpired),
				string(dto.PaymentRequestStatusCanceled),
				string(dto.PaymentRequestStatusFailed),
			},
			DBName: "pr.status",
		},
		{
			Name:   "description",
			Type:   pagewave.String,
			DBName: "pr.note",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "pr.created_at",
		},
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "pr.updated_at",
		},
		{
			Name:   "expires_at",
			Type:   pagewave.Date,
			DBName: "pr.expires_at",
		},
		{
			Name:          "currency_id",
			Type:          pagewave.String,
			DBName:        "currency_id",
			DisableSearch: true,
		},
		{
			Name:          "payer_id",
			Type:          pagewave.String,
			DBName:        "payer_id",
			DisableSearch: true,
		},
		{
			Name:          "requester_id",
			Type:          pagewave.String,
			DBName:        "requester_id",
			DisableSearch: true,
		},
		{
			Name:   "requester_first_name",
			Type:   pagewave.String,
			DBName: "requester_u.first_name",
		},
		{
			Name:   "requester_last_name",
			Type:   pagewave.String,
			DBName: "requester_u.last_name",
		},
		{
			Name:   "requester_phone",
			Type:   pagewave.String,
			DBName: "requester_u.phone",
		},
		{
			Name:   "payer_first_name",
			Type:   pagewave.String,
			DBName: "payer_u.first_name",
		},
		{
			Name:   "payer_last_name",
			Type:   pagewave.String,
			DBName: "payer_u.last_name",
		},
		{
			Name:   "payer_phone",
			Type:   pagewave.String,
			DBName: "payer_u.phone",
		},
		{
			Name:   "currency_code",
			Type:   pagewave.String,
			DBName: "c.code",
		},
		{
			Name:   "currency_name",
			Type:   pagewave.String,
			DBName: "c.name",
		},
		{
			Name:   "decline_reason",
			Type:   pagewave.String,
			DBName: "pr.decline_reason",
		},
		{
			Name:   "cancel_reason",
			Type:   pagewave.String,
			DBName: "pr.cancel_reason",
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 20,
	})
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter parameters")
		p.logger.Error(ctx, "invalid filter parameters", zap.Error(err))

		return nil, nil, err
	}

	return p.paymentRequestRepo.ListPaymentRequests(ctx, user.SsoID, filter)
}
