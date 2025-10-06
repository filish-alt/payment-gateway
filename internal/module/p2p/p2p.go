package p2p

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
	"github.com/joomcode/errorx"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type p2pModule struct {
	logger              logit.Logger
	sso                 platform.SSO
	paymentIntentRepo   storage.PaymentIntent
	walletRepo          storage.Wallet
	billSharingStorage  storage.P2P
	configRepo          storage.Config
	userPersistence     storage.Users
	currencyPersistence storage.Currency
}

func Init(
	logger logit.Logger,
	sso platform.SSO,
	paymentIntentRepo storage.PaymentIntent,
	walletRepo storage.Wallet,
	billSharingStorage storage.P2P,
	configRepo storage.Config,
	userPersistence storage.Users,
	currencyPersistence storage.Currency,
) module.P2P {
	return &p2pModule{
		logger:              logger,
		sso:                 sso,
		paymentIntentRepo:   paymentIntentRepo,
		walletRepo:          walletRepo,
		billSharingStorage:  billSharingStorage,
		configRepo:          configRepo,
		userPersistence:     userPersistence,
		currencyPersistence: currencyPersistence,
	}
}

func (b *p2pModule) CreateBillShare(
	ctx context.Context,
	param dto.CreateBillShare,
) (*dto.BillShare, error) {
	payerUser, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		b.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	if err := param.Validate(*payerUser); err != nil {
		b.logger.Error(ctx, "invalid bill share data", zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid bill share data")
	}

	intent, err := b.paymentIntentRepo.GetPaymentIntentDetail(ctx, param.PaymentIntentID, uuid.Nil)
	if err != nil {
		return nil, err
	}

	if intent.Customer.PhoneNumber != payerUser.Phone {
		b.logger.Error(ctx, "payment intent does not belong to the payer",
			zap.String("intent_customer_phone", intent.Customer.PhoneNumber),
			zap.String("payer_phone", payerUser.Phone))

		return nil, errors.ErrInvalidUserInput.New("payment intent does not belong to the payer")
	}

	if intent.Status != constant.StatusSucceeded {
		b.logger.Error(ctx, "payment is not completed",
			zap.String("intent_status", string(intent.Status)))

		return nil, errors.ErrInvalidUserInput.New("payment is not completed")
	}

	participants := make([]dto.CreateBillShareParticipant, len(param.Participants))

	if param.ShareType == dto.BillShareTypeEqual {
		equalAmount := intent.Amount.Div(decimal.NewFromInt(int64(len(param.Participants) + 1))).Round(2)
		for i, p := range param.Participants {
			participants[i] = dto.CreateBillShareParticipant{
				UserID: p.UserID,
				Amount: equalAmount,
			}
		}
	} else {
		var sum decimal.Decimal

		for i, p := range param.Participants {
			participants[i] = p
			sum = sum.Add(p.Amount)
		}

		if !sum.LessThanOrEqual(intent.Amount) {
			b.logger.Error(ctx, "custom amounts exceed total payment intent amount",
				zap.String("expected", intent.Amount.String()),
				zap.String("actual", sum.String()))

			return nil, errors.ErrInvalidUserInput.New("custom amounts cannot exceed total payment intent amount")
		}
	}

	param.Participants = participants

	if param.Note == "" {
		param.Note = fmt.Sprintf("Bill shared by %s", payerUser.FirstName)
	}

	return b.billSharingStorage.CreateBillShare(ctx, param, payerUser.SsoID)
}

func (b *p2pModule) GetBillShare(ctx context.Context, shareID string) (*dto.BillShare, error) {
	payerUser, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		b.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	shareUUID, err := uuid.Parse(shareID)
	if err != nil {
		b.logger.Error(ctx, "invalid share id", zap.String("share-id", shareID), zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid share ID")
	}

	bill, err := b.billSharingStorage.GetBillShareByID(ctx, shareUUID)
	if err != nil {
		return nil, err
	}

	if bill.PayerID != payerUser.SsoID {
		b.logger.Error(ctx, "bill share not found or access denied",
			zap.String("expected_payer_id", bill.PayerID),
			zap.String("actual_payer_id", payerUser.SsoID))

		return nil, errors.ErrNoRecordFound.New("bill share not found or access denied")
	}

	return bill, nil
}

func (b *p2pModule) UpdateBillShare(
	ctx context.Context,
	shareID string,
	payerID string,
	param dto.UpdateBillShare,
) (*dto.BillShare, error) {
	if err := param.Validate(); err != nil {
		b.logger.Error(ctx, "invalid update data", zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid update data")
	}

	shareUUID, err := uuid.Parse(shareID)
	if err != nil {
		b.logger.Error(ctx, "invalid share id", zap.String("share-id", shareID), zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid share ID")
	}

	existingShare, err := b.billSharingStorage.GetBillShareByID(ctx, shareUUID)
	if err != nil {
		return nil, err
	}

	if existingShare.PayerID != payerID {
		b.logger.Error(ctx, "bill share not found or access denied",
			zap.String("expected_payer_id", existingShare.PayerID),
			zap.String("actual_payer_id", payerID))

		return nil, errors.ErrNoRecordFound.New("bill share not found or access denied")
	}

	return b.billSharingStorage.UpdateBillShare(ctx, shareUUID, param)
}

func (b *p2pModule) DeleteBillShare(
	ctx context.Context,
	shareID string,
	payerID string,
) (*dto.BillShare, error) {
	shareUUID, err := uuid.Parse(shareID)
	if err != nil {
		b.logger.Error(ctx, "invalid share id", zap.String("share-id", shareID), zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid share ID")
	}

	existingShare, err := b.billSharingStorage.GetBillShareByID(ctx, shareUUID)
	if err != nil {
		return nil, err
	}

	if existingShare.PayerID != payerID {
		b.logger.Error(ctx, "bill share not found or access denied",
			zap.String("expected_payer_id", existingShare.PayerID),
			zap.String("actual_payer_id", payerID))

		return nil, errors.ErrNoRecordFound.New("bill share not found or access denied")
	}

	err = b.billSharingStorage.DeleteBillShare(ctx, shareUUID)
	if err != nil {
		return nil, err
	}

	return existingShare, nil
}

func (b *p2pModule) PayBillShare(
	ctx context.Context,
	shareID string,
	param dto.PayBillShare,
) (*dto.PaymentIntent, error) {
	participantUser, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		b.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	if err := param.Validate(); err != nil {
		b.logger.Error(ctx, "invalid direct request data", zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid direct request data")
	}

	shareUUID, err := uuid.Parse(shareID)
	if err != nil {
		b.logger.Error(ctx, "invalid share id", zap.String("share-id", shareID), zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid share ID")
	}

	billShare, participant, err := b.billSharingStorage.GetBillShareWithParticipant(ctx, shareUUID, participantUser.SsoID)
	if err != nil {
		return nil, err
	}

	if participant.Status == dto.BillShareParticipantStatusPAID {
		b.logger.Error(ctx, "participant has already paid",
			zap.String("participant_id", participant.ID.String()),
			zap.String("bill_share_id", billShare.ID.String()))

		return nil, errors.ErrInvalidUserInput.New("participant has already paid")
	}

	if billShare.Status == dto.BillShareStatusCompleted || billShare.Status == dto.BillShareStatusCanceled {
		b.logger.Error(ctx, "bill share is no longer active",
			zap.String("status", string(billShare.Status)),
			zap.String("bill_share_id", billShare.ID.String()))

		return nil, errors.ErrInvalidUserInput.New("bill share is no longer active")
	}

	config, err := b.configRepo.GetConfig(ctx)
	if err != nil {
		return nil, errors.ErrInternalServerError.Wrap(err, "failed to get system configuration")
	}

	ref, err := utils.GenerateHash(uuid.NewString()+billShare.ID.String()+participant.ID.String(), 8)
	if err != nil {
		b.logger.Error(ctx, "failed to generate payment reference", zap.Error(err))
		return nil, errors.ErrInternalServerError.Wrap(err, "failed to generate payment reference")
	}

	if param.Note == "" {
		param.Note = fmt.Sprintf("Payment for: %s", billShare.Note)
	}

	currency, err := b.currencyPersistence.GetCurrenciesByCode(ctx, constant.ETB)
	if err != nil {
		return nil, err
	}

	paymentIntent, err := b.paymentIntentRepo.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		PaymentType:       constant.PaymentTypeP2P,
		Status:            constant.StatusPending,
		Amount:            participant.Amount,
		CurrencyID:        currency.ID,
		Description:       param.Note,
		BillRefNO:         ref,
		ConfigVersion:     config.Version,
		PayerUserID:       billShare.PayerID,
		ParticipantUserID: participantUser.SsoID,
		BillShareID:       billShare.ID,
		ParticipantID:     participant.ID,
		ReturnURL:         param.ReturnURL,
		SplitBill:         constant.StatusBoolNO,
	})
	if err != nil {
		return nil, err
	}

	if _, err := b.billSharingStorage.UpdateBillShareParticipantStatus(
		ctx,
		participant.ID,
		dto.UpdateBillShareParticipant{
			Status: dto.BillShareParticipantStatusPROCESSING,
		},
	); err != nil {
		return nil, err
	}

	return paymentIntent, nil
}

func (b *p2pModule) ListPayerBillShares(
	ctx context.Context,
	param pagewave.PgnFltQueryParams,
) ([]dto.BillShare, *response.MetaData, error) {
	userInfo, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		b.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, nil, err
	}

	// Convert PgnFltQueryParams to FilterParams with appropriate field definitions
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:   "note",
			Type:   pagewave.String,
			DBName: "bs.note",
		},
		{
			Name: "share_type",
			Type: pagewave.Enum,
			Values: []string{
				string(dto.BillShareTypeEqual),
				string(dto.BillShareTypeCustom),
			},
			DBName: "bs.share_type",
		},
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{
				string(dto.BillShareStatusActive),
				string(dto.BillShareStatusCompleted),
				string(dto.BillShareStatusCanceled),
			},
			DBName: "bs.status",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "bs.created_at",
		},
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "bs.updated_at",
		},
		{
			Name:          "payment_intent_id",
			Type:          pagewave.String,
			DBName:        "bs.payment_intent_id",
			DisableSearch: true,
		},
		// Participant filtering fields
		{
			Name:          "participant_user_id",
			Type:          pagewave.String,
			DBName:        "bsp.user_id",
			DisableSearch: true,
		},
		{
			Name: "participant_status",
			Type: pagewave.Enum,
			Values: []string{
				string(dto.BillShareParticipantStatusPENDING),
				string(dto.BillShareParticipantStatusPAID),
				string(dto.BillShareParticipantStatusDECLINED),
				string(dto.BillShareParticipantStatusPROCESSING),
			},
			DBName: "bsp.status",
		},
		{
			Name:   "participant_amount",
			Type:   pagewave.Number,
			DBName: "bsp.amount",
		},
		{
			Name:   "participant_paid_at",
			Type:   pagewave.Date,
			DBName: "bsp.paid_at",
		},
		{
			Name:   "participant_first_name",
			Type:   pagewave.String,
			DBName: "ssou.first_name",
		},
		{
			Name:   "participant_last_name",
			Type:   pagewave.String,
			DBName: "ssou.last_name",
		},
		{
			Name:   "participant_phone",
			Type:   pagewave.String,
			DBName: "ssou.phone",
		},
		{
			Name:   "participant_email",
			Type:   pagewave.String,
			DBName: "ssou.email",
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 10,
	})
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter parameters")
		b.logger.Error(ctx, "invalid filter parameters", zap.Error(err))

		return nil, nil, err
	}

	return b.billSharingStorage.ListPayerBillShares(ctx, userInfo.SsoID, filter)
}

func (b *p2pModule) GetUserBillShareRequests(
	ctx context.Context,
	userID string,
) ([]dto.BillShareRequest, error) {
	return b.billSharingStorage.GetUserBillShareRequests(ctx, userID)
}

func (b *p2pModule) CreateMoneyRequest(
	ctx context.Context,
	param dto.CreateMoneyRequest,
) (*dto.MoneyRequest, error) {
	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		b.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	if err := param.Validate(); err != nil {
		b.logger.Error(ctx, "invalid direct request data", zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid direct request data")
	}

	if param.FromUserID == user.SsoID {
		b.logger.Error(ctx, "cannot request money from yourself",
			zap.String("user_id", user.SsoID))

		return nil, errors.ErrInvalidUserInput.New("cannot request money from yourself")
	}

	recipient, err := b.userPersistence.GetUserByID(ctx, param.FromUserID)
	if err != nil {
		return nil, err
	}

	if param.Note == "" {
		param.Note = fmt.Sprintf("Money request from %s", user.FirstName)
	}

	config, err := b.configRepo.GetConfig(ctx)
	if err != nil {
		return nil, errors.ErrInternalServerError.Wrap(err, "failed to get system configuration")
	}

	ref, err := utils.GenerateHash(uuid.NewString()+user.SsoID+param.FromUserID, 8)
	if err != nil {
		b.logger.Error(ctx, "failed to generate payment reference", zap.Error(err))
		return nil, errors.ErrInternalServerError.Wrap(err, "failed to generate payment reference")
	}

	currency, err := b.currencyPersistence.GetCurrenciesByCode(ctx, constant.ETB)
	if err != nil {
		return nil, err
	}

	paymentIntent, err := b.paymentIntentRepo.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		PaymentType:       constant.PaymentTypeP2P,
		Status:            constant.StatusPending,
		Amount:            param.Amount,
		CurrencyID:        currency.ID,
		Description:       param.Note,
		BillRefNO:         ref,
		ConfigVersion:     config.Version,
		PayerUserID:       param.FromUserID,
		ParticipantUserID: user.SsoID,
		ReturnURL:         param.ReturnURL,
		SplitBill:         constant.StatusBoolNO,
	})
	if err != nil {
		return nil, err
	}

	return &dto.MoneyRequest{
		ID:          paymentIntent.ID,
		RequesterID: user.SsoID,       // Person requesting money
		FromUserID:  param.FromUserID, // Person who will pay
		Amount:      param.Amount,
		Note:        param.Note,
		Status:      paymentIntent.Status,
		CreatedAt:   paymentIntent.CreatedAt,
		UpdatedAt:   paymentIntent.UpdatedAt,
		Requester: &dto.UserInfo{
			ID:             user.SsoID,
			FirstName:      user.FirstName,
			LastName:       user.LastName,
			MiddleName:     user.MiddleName,
			Phone:          user.Phone,
			Email:          user.Email,
			ProfilePicture: user.ProfilePicture,
		},
		FromUser: &dto.UserInfo{
			ID:             recipient.SsoID,
			FirstName:      recipient.FirstName,
			LastName:       recipient.LastName,
			MiddleName:     recipient.MiddleName,
			Phone:          recipient.Phone,
			Email:          recipient.Email,
			ProfilePicture: recipient.ProfilePicture,
		},
	}, nil
}

func (b *p2pModule) GetMoneyRequest(
	ctx context.Context,
	requestID string,
) (*dto.MoneyRequest, error) {
	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		b.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	requestUUID, err := uuid.Parse(requestID)
	if err != nil {
		b.logger.Error(ctx, "invalid request id", zap.String("request-id", requestID), zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid request ID")
	}

	paymentIntent, err := b.paymentIntentRepo.GetPaymentIntentDetail(ctx, requestUUID, uuid.Nil)
	if err != nil {
		return nil, err
	}

	if paymentIntent.PayerUserID != user.SsoID && paymentIntent.ParticipantUserID != user.SsoID {
		b.logger.Error(ctx, "request not found or access denied",
			zap.String("user_id", user.SsoID),
			zap.String("payer_id", paymentIntent.PayerUserID),
			zap.String("participant_id", paymentIntent.ParticipantUserID))

		return nil, errors.ErrNoRecordFound.New("request not found or access denied")
	}

	senderUser, err := b.userPersistence.GetUserByID(ctx, paymentIntent.ParticipantUserID)
	if err != nil {
		return nil, err
	}

	recipientUser, err := b.userPersistence.GetUserByID(ctx, paymentIntent.PayerUserID)
	if err != nil {
		return nil, err
	}

	return &dto.MoneyRequest{
		ID:          paymentIntent.ID,
		RequesterID: paymentIntent.ParticipantUserID, // Person who initiated request
		FromUserID:  paymentIntent.PayerUserID,       // Person who will pay
		Amount:      paymentIntent.Amount,
		Note:        paymentIntent.Description,
		Status:      paymentIntent.Status,
		CreatedAt:   paymentIntent.CreatedAt,
		UpdatedAt:   paymentIntent.UpdatedAt,
		Requester: &dto.UserInfo{
			ID:             senderUser.SsoID,
			FirstName:      senderUser.FirstName,
			LastName:       senderUser.LastName,
			MiddleName:     senderUser.MiddleName,
			Phone:          senderUser.Phone,
			Email:          senderUser.Email,
			ProfilePicture: senderUser.ProfilePicture,
		},
		FromUser: &dto.UserInfo{
			ID:             recipientUser.SsoID,
			FirstName:      recipientUser.FirstName,
			MiddleName:     recipientUser.MiddleName,
			LastName:       recipientUser.LastName,
			Phone:          recipientUser.Phone,
			Email:          recipientUser.Email,
			ProfilePicture: recipientUser.ProfilePicture,
		},
	}, nil
}

func (b *p2pModule) ListUserMoneyRequests(
	ctx context.Context,
	query dto.ListMoneyRequestsQuery,
) ([]dto.MoneyRequest, error) {
	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		b.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	requests, err := b.paymentIntentRepo.ListUserMoneyRequests(ctx, user.SsoID, query)
	if err != nil {
		return nil, err
	}

	return requests, nil
}

func (b *p2pModule) DeclineMoneyRequest(
	ctx context.Context,
	requestID string,
	param dto.DeclineMoneyRequest,
) (*dto.MoneyRequest, error) {
	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		b.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	requestUUID, err := uuid.Parse(requestID)
	if err != nil {
		b.logger.Error(ctx, "invalid request id", zap.String("request-id", requestID), zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid request ID")
	}

	paymentIntent, err := b.paymentIntentRepo.GetPaymentIntentDetail(ctx, requestUUID, uuid.Nil)
	if err != nil {
		if errorx.IsOfType(err, errors.ErrNoRecordFound) {
			return nil, errors.ErrNoRecordFound.New("request not found or access denied")
		}

		return nil, err
	}

	if paymentIntent.PayerUserID != user.SsoID {
		b.logger.Error(ctx, "request not found or access denied",
			zap.String("user_id", user.SsoID),
			zap.String("payer_id", paymentIntent.PayerUserID))

		return nil, errors.ErrNoRecordFound.New("request not found or access denied")
	}

	if paymentIntent.Status == constant.StatusDeclined {
		b.logger.Error(ctx, "request has already been declined",
			zap.String("request_id", paymentIntent.ID.String()),
		)

		return nil, errors.ErrInvalidUserInput.New("request has already been declined")
	}

	// Cannot decline if bill share is no longer active
	if paymentIntent.Status == constant.StatusSucceeded || paymentIntent.Status == constant.StatusCanceled {
		b.logger.Error(ctx, "cannot cancel completed or canceled money request",
			zap.String("status", string(paymentIntent.Status)),
			zap.String("request_id", paymentIntent.ID.String()),
		)

		return nil, errors.ErrInvalidUserInput.New("cannot cancel completed or canceled money request")
	}

	reason := param.Reason
	if reason == "" {
		reason = "Declined by payer"
	}

	_, err = b.paymentIntentRepo.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:           paymentIntent.ID,
		Status:       constant.StatusDeclined,
		ReasonFailed: reason,
	})
	if err != nil {
		return nil, err
	}

	return b.GetMoneyRequest(ctx, requestID)
}

// CancelBillShare allows the payer to cancel their bill share request
func (b *p2pModule) CancelBillShare(
	ctx context.Context,
	shareID string,
	param dto.DeclineMoneyRequest,
) (*dto.BillShare, error) {
	payerUser, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		b.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	shareUUID, err := uuid.Parse(shareID)
	if err != nil {
		b.logger.Error(ctx, "invalid share id", zap.String("share-id", shareID), zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid share ID")
	}

	existingShare, err := b.billSharingStorage.GetBillShareByID(ctx, shareUUID)
	if err != nil {
		return nil, err
	}

	// Only the payer can cancel their bill share
	if existingShare.PayerID != payerUser.SsoID {
		b.logger.Error(ctx, "bill share not found or access denied",
			zap.String("expected_payer_id", existingShare.PayerID),
			zap.String("actual_payer_id", payerUser.SsoID))

		return nil, errors.ErrNoRecordFound.New("bill share not found or access denied")
	}

	// Cannot cancel if already completed or canceled
	if existingShare.Status == dto.BillShareStatusCompleted {
		b.logger.Error(ctx, "cannot cancel completed bill share",
			zap.String("status", string(existingShare.Status)),
			zap.String("bill_share_id", existingShare.ID.String()))

		return nil, errors.ErrInvalidUserInput.New("cannot cancel completed bill share")
	}

	// Cannot cancel if already completed or canceled
	if existingShare.Status == dto.BillShareStatus(dto.BillShareParticipantStatusDECLINED) {
		b.logger.Error(ctx, "cannot cancel declined bill share",
			zap.String("status", string(existingShare.Status)),
			zap.String("bill_share_id", existingShare.ID.String()))

		return nil, errors.ErrInvalidUserInput.New("cannot cancel declined bill share")
	}

	if existingShare.Status == dto.BillShareStatusCanceled {
		b.logger.Error(ctx, "bill share is already canceled",
			zap.String("bill_share_id", existingShare.ID.String()))

		return nil, errors.ErrInvalidUserInput.New("bill share is already canceled")
	}

	// Update bill share status to canceled
	updateParam := dto.UpdateBillShare{
		Status: dto.BillShareStatusCanceled,
	}

	if param.Reason == "" {
		param.Reason = "Canceled by payer"
	}

	updateParam.Note = fmt.Sprintf("%s (Canceled: %s)", existingShare.Note, param.Reason)

	return b.billSharingStorage.UpdateBillShare(ctx, shareUUID, updateParam)
}

func (b *p2pModule) DeclineBillShareRequest(
	ctx context.Context,
	shareID string,
	param dto.DeclineMoneyRequest,
) (*dto.BillShare, error) {
	participantUser, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		b.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	shareUUID, err := uuid.Parse(shareID)
	if err != nil {
		b.logger.Error(ctx, "invalid share id", zap.String("share-id", shareID), zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid share ID")
	}

	billShare, participant, err := b.billSharingStorage.GetBillShareWithParticipant(ctx, shareUUID, participantUser.SsoID)
	if err != nil {
		return nil, err
	}

	// Cannot decline if already paid
	if participant.Status == dto.BillShareParticipantStatusPAID {
		b.logger.Error(ctx, "cannot decline after payment",
			zap.String("participant_id", participant.ID.String()),
			zap.String("bill_share_id", billShare.ID.String()))

		return nil, errors.ErrInvalidUserInput.New("cannot decline after payment")
	}

	// Cannot decline if already declined
	if participant.Status == dto.BillShareParticipantStatusDECLINED {
		b.logger.Error(ctx, "participant has already declined",
			zap.String("participant_id", participant.ID.String()),
			zap.String("bill_share_id", billShare.ID.String()))

		return nil, errors.ErrInvalidUserInput.New("participant has already declined")
	}

	// Cannot decline if bill share is no longer active
	if billShare.Status == dto.BillShareStatusCompleted || billShare.Status == dto.BillShareStatusCanceled {
		b.logger.Error(ctx, "bill share is no longer active",
			zap.String("status", string(billShare.Status)),
			zap.String("bill_share_id", billShare.ID.String()))

		return nil, errors.ErrInvalidUserInput.New("bill share is no longer active")
	}

	// Update participant status to declined
	_, err = b.billSharingStorage.UpdateBillShareParticipantStatus(
		ctx,
		participant.ID,
		dto.UpdateBillShareParticipant{
			Status: dto.BillShareParticipantStatusDECLINED,
			Reason: param.Reason,
		},
	)
	if err != nil {
		return nil, err
	}

	// Return updated bill share
	return b.billSharingStorage.GetBillShareByID(ctx, shareUUID)
}

// CancelMoneyRequest allows the requester to cancel their money request
func (b *p2pModule) CancelMoneyRequest(
	ctx context.Context,
	requestID string,
	param dto.DeclineMoneyRequest,
) (*dto.MoneyRequest, error) {
	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		b.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	requestUUID, err := uuid.Parse(requestID)
	if err != nil {
		b.logger.Error(ctx, "invalid request id", zap.String("request-id", requestID), zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid request ID")
	}

	paymentIntent, err := b.paymentIntentRepo.GetPaymentIntentDetail(ctx, requestUUID, uuid.Nil)
	if err != nil {
		if errorx.IsOfType(err, errors.ErrNoRecordFound) {
			return nil, errors.ErrNoRecordFound.New("request not found or access denied")
		}

		return nil, err
	}

	// Only the requester can cancel their money request
	if paymentIntent.ParticipantUserID != user.SsoID {
		b.logger.Error(ctx, "request not found or access denied",
			zap.String("user_id", user.SsoID),
			zap.String("requester_id", paymentIntent.ParticipantUserID))

		return nil, errors.ErrNoRecordFound.New("request not found or access denied")
	}

	// Cannot cancel if already completed
	if paymentIntent.Status == constant.StatusSucceeded {
		b.logger.Error(ctx, "cannot cancel completed money request",
			zap.String("status", string(paymentIntent.Status)),
			zap.String("request_id", requestID))

		return nil, errors.ErrInvalidUserInput.New("cannot cancel completed money request")
	}
	// Cannot cancel if already completed
	if paymentIntent.Status == constant.StatusDeclined {
		b.logger.Error(ctx, "cannot cancel declined money request",
			zap.String("status", string(paymentIntent.Status)),
			zap.String("request_id", requestID))

		return nil, errors.ErrInvalidUserInput.New("cannot cancel declined money request")
	}

	// Cannot cancel if already canceled
	if paymentIntent.Status == constant.StatusCanceled {
		b.logger.Error(ctx, "money request is already canceled",
			zap.String("request_id", requestID))

		return nil, errors.ErrInvalidUserInput.New("money request is already canceled")
	}

	reason := param.Reason
	if reason == "" {
		reason = "Canceled by requester"
	}

	_, err = b.paymentIntentRepo.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:           paymentIntent.ID,
		Status:       constant.StatusCanceled,
		ReasonFailed: reason,
	})
	if err != nil {
		return nil, err
	}

	return b.GetMoneyRequest(ctx, requestID)
}

func (b *p2pModule) InitiateUserP2PPayment(
	ctx context.Context,
	param dto.InitUserP2PPayment,
) (*dto.PaymentIntent, error) {
	payerUser, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("user not authorized")
		b.logger.Error(ctx, "user not authorized", zap.Error(err))

		return nil, err
	}

	if err := param.Validate(); err != nil {
		b.logger.Error(ctx, "invalid P2P payment data", zap.Error(err))
		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid P2P payment data")
	}

	// Prevent self-payment
	if param.RecipientUserID == payerUser.SsoID {
		b.logger.Error(ctx, "cannot send money to yourself",
			zap.String("user_id", payerUser.SsoID))

		return nil, errors.ErrInvalidUserInput.New("cannot send money to yourself")
	}

	// Verify recipient user exists
	recipient, err := b.userPersistence.GetUserByID(ctx, param.RecipientUserID)
	if err != nil {
		return nil, err
	}

	if recipient.Status != constant.StatusActive {
		b.logger.Error(ctx, "recipient user is not active",
			zap.String("recipient_id", recipient.SsoID),
			zap.String("status", string(recipient.Status)))

		return nil, errors.ErrInvalidUserInput.New("recipient user is not active")
	}

	// Get system configuration
	config, err := b.configRepo.GetConfig(ctx)
	if err != nil {
		return nil, errors.ErrInternalServerError.Wrap(err, "failed to get system configuration")
	}

	// Generate unique reference for the transaction
	ref, err := utils.GenerateHash(uuid.NewString()+payerUser.SsoID+recipient.SsoID, 8)
	if err != nil {
		b.logger.Error(ctx, "failed to generate payment reference", zap.Error(err))
		return nil, errors.ErrInternalServerError.Wrap(err, "failed to generate payment reference")
	}

	// Use ETB as default currency
	currency, err := b.currencyPersistence.GetCurrenciesByCode(ctx, constant.ETB)
	if err != nil {
		return nil, err
	}

	if param.Description == "" {
		param.Description = fmt.Sprintf("Payment from %s to %s", payerUser.FirstName, recipient.FirstName)
	}

	// Create payment intent for direct P2P payment
	return b.paymentIntentRepo.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		PaymentType:       constant.PaymentTypeP2P,
		Status:            constant.StatusPending,
		Amount:            param.Amount,
		CurrencyID:        currency.ID,
		Description:       param.Description,
		BillRefNO:         ref,
		ConfigVersion:     config.Version,
		PayerUserID:       payerUser.SsoID,
		ParticipantUserID: param.RecipientUserID,
		ReturnURL:         param.ReturnURL,
		SplitBill:         constant.StatusBoolNO,
		
	})
}
