package bill_share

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
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type billShareModule struct {
	logger              logit.Logger
	sso                 platform.SSO
	paymentIntentRepo   storage.PaymentIntent
	walletRepo          storage.Wallet
	billSharingStorage  storage.BillShare
	configRepo          storage.Config
	userPersistence     storage.Users
	currencyPersistence storage.Currency
}

func Init(
	logger logit.Logger,
	sso platform.SSO,
	paymentIntentRepo storage.PaymentIntent,
	walletRepo storage.Wallet,
	billSharingStorage storage.BillShare,
	configRepo storage.Config,
	userPersistence storage.Users,
	currencyPersistence storage.Currency,
) module.BillShare {
	return billShareModule{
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

func (b billShareModule) CreateBillShare(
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

	if intent.PaymentType != constant.PaymentTypeOneTime {
		err := errors.ErrInvalidUserInput.New("bill sharing is only supported for one-time payments")
		b.logger.Error(ctx, "payment intent is not a one time payment", zap.Error(err))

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

	// Validate that all participants have active accounts
	for _, p := range participants {
		participantUser, err := b.userPersistence.GetUserByID(ctx, p.UserID)
		if err != nil {
			return nil, err
		}

		if participantUser.Status != constant.StatusActive {
			b.logger.Error(ctx, "participant user is not active",
				zap.String("participant_user_id", p.UserID),
				zap.String("status", string(participantUser.Status)))

			return nil, errors.ErrInvalidUserInput.New(
				fmt.Sprintf("participant %s is not active", participantUser.FirstName),
			)
		}
	}

	param.Participants = participants

	if param.Note == "" {
		param.Note = fmt.Sprintf("Bill shared by %s", payerUser.FirstName)
	}

	return b.billSharingStorage.CreateBillShare(ctx, param, payerUser.SsoID)
}

func (b billShareModule) GetBillShare(ctx context.Context, shareID string) (*dto.BillShare, error) {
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

func (b billShareModule) UpdateBillShare(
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

	// Validate status transitions
	if err := b.validateBillShareStatusTransition(existingShare.Status, param.Status); err != nil {
		b.logger.Error(ctx, "invalid status transition", zap.Error(err),
			zap.String("current_status", string(existingShare.Status)),
			zap.String("new_status", string(param.Status)))

		return nil, errors.ErrInvalidUserInput.Wrap(err, "invalid status transition")
	}

	// Prevent updates to finalized bill shares
	if existingShare.Status == dto.BillShareStatusCompleted ||
		existingShare.Status == dto.BillShareStatusPartiallyPaid ||
		existingShare.Status == dto.BillShareStatusCanceled {
		b.logger.Error(ctx, "cannot update finalized bill share",
			zap.String("status", string(existingShare.Status)),
			zap.String("bill_share_id", shareUUID.String()))

		return nil, errors.ErrInvalidUserInput.New("cannot update completed, partially paid, or canceled bill shares")
	}

	return b.billSharingStorage.UpdateBillShare(ctx, shareUUID, param)
}

func (b billShareModule) DeleteBillShare(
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

func (b billShareModule) checkAndUpdateBillShareStatus(
	ctx context.Context,
	shareUUID uuid.UUID) (*dto.BillShare, error) {
	billShare, err := b.billSharingStorage.GetBillShareByID(ctx, shareUUID)
	if err != nil {
		return nil, err
	}

	if billShare.Status == dto.BillShareStatusCompleted ||
		billShare.Status == dto.BillShareStatusPartiallyPaid ||
		billShare.Status == dto.BillShareStatusCanceled {
		return billShare, nil
	}

	if len(billShare.Participants) == 0 {
		return billShare, nil
	}

	// Count participant statuses
	var paidCount, declinedCount, pendingCount, processingCount int

	for _, participant := range billShare.Participants {
		switch participant.Status {
		case dto.BillShareParticipantStatusPAID:
			paidCount++
		case dto.BillShareParticipantStatusDECLINED:
			declinedCount++
		case dto.BillShareParticipantStatusPENDING:
			pendingCount++
		case dto.BillShareParticipantStatusPROCESSING:
			processingCount++
		}
	}

	totalParticipants := len(billShare.Participants)
	newStatus := billShare.Status

	if paidCount == totalParticipants {
		newStatus = dto.BillShareStatusCompleted
	} else if declinedCount == totalParticipants {
		newStatus = dto.BillShareStatusCanceled
	} else if declinedCount > 0 && (pendingCount+processingCount) == 0 {
		if paidCount > 0 {
			newStatus = dto.BillShareStatusPartiallyPaid
		}
	}

	// Update status if it changed
	if newStatus != billShare.Status {
		updateParam := dto.UpdateBillShare{
			Status: newStatus,
		}

		updatedBillShare, err := b.billSharingStorage.UpdateBillShare(ctx, shareUUID, updateParam)
		if err != nil {
			return nil, err
		}

		return updatedBillShare, nil
	}

	return billShare, nil
}

func (b billShareModule) validateBillShareStatusTransition(
	currentStatus,
	newStatus dto.BillShareStatus) error {
	if newStatus == "" || currentStatus == newStatus {
		return nil
	}

	allowedTransitions := map[dto.BillShareStatus][]dto.BillShareStatus{
		dto.BillShareStatusActive: {
			dto.BillShareStatusCompleted,
			dto.BillShareStatusPartiallyPaid,
			dto.BillShareStatusCanceled,
		},
		dto.BillShareStatusCompleted:     {},
		dto.BillShareStatusPartiallyPaid: {},
		dto.BillShareStatusCanceled:      {},
	}

	allowed, exists := allowedTransitions[currentStatus]
	if !exists {
		return fmt.Errorf("unknown current status: %s", currentStatus)
	}

	for _, validStatus := range allowed {
		if newStatus == validStatus {
			return nil
		}
	}

	return fmt.Errorf("transition from %s to %s is not allowed", currentStatus, newStatus)
}

func (b billShareModule) PayBillShare(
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

	billShare, participant, err := b.billSharingStorage.GetBillShareWithParticipant(
		ctx,
		shareUUID,
		participantUser.SsoID,
	)
	if err != nil {
		return nil, err
	}

	if participant.Status == dto.BillShareParticipantStatusPAID {
		b.logger.Error(ctx, "participant has already paid",
			zap.String("participant_id", participant.ID.String()),
			zap.String("bill_share_id", billShare.ID.String()))

		return nil, errors.ErrInvalidUserInput.New("participant has already paid")
	}

	// Check if participant is currently processing payment to prevent concurrent payments
	if participant.Status == dto.BillShareParticipantStatusPROCESSING {
		b.logger.Error(ctx, "participant payment is already being processed",
			zap.String("participant_id", participant.ID.String()),
			zap.String("bill_share_id", billShare.ID.String()))

		return nil, errors.ErrInvalidUserInput.New("payment is already being processed. Please wait.")
	}

	if billShare.Status == dto.BillShareStatusCompleted ||
		billShare.Status == dto.BillShareStatusPartiallyPaid ||
		billShare.Status == dto.BillShareStatusCanceled {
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
		ParticipantUserID: billShare.PayerID,
		PayerUserID:       participantUser.SsoID,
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

func (b billShareModule) ListPayerBillShares(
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
				string(dto.BillShareStatusPartiallyPaid),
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

func (b billShareModule) GetUserBillShareRequests(
	ctx context.Context,
	param pagewave.PgnFltQueryParams,
) ([]dto.BillShareRequest, *response.MetaData, error) {
	user, ok := utils.GetUserFromContext(ctx)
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
			Name: "share_status",
			Type: pagewave.Enum,
			Values: []string{
				string(dto.BillShareStatusActive),
				string(dto.BillShareStatusCompleted),
				string(dto.BillShareStatusCanceled),
			},
			DBName: "bs.status",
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
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "bs.created_at",
		},
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "bs.updated_at",
		},
		// Payer information fields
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
			Name:   "payer_email",
			Type:   pagewave.String,
			DBName: "payer_u.email",
		},
		{
			Name:          "bill_share_id",
			Type:          pagewave.String,
			DBName:        "bs.id",
			DisableSearch: true,
		},
		{
			Name:          "payment_intent_id",
			Type:          pagewave.String,
			DBName:        "bs.payment_intent_id",
			DisableSearch: true,
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 15,
	})
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter parameters for bill share requests")
		b.logger.Error(ctx, "invalid filter parameters for bill share requests", zap.Error(err))

		return nil, nil, err
	}

	return b.billSharingStorage.GetUserBillShareRequests(ctx, user.SsoID, filter)
}

// CancelBillShare allows the payer to cancel their bill share request
func (b billShareModule) CancelBillShare(
	ctx context.Context,
	shareID string,
	param dto.DeclineBillRequest,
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

	// Check if any participants have already paid (prevent cancellation after payments)
	for _, participant := range existingShare.Participants {
		if participant.Status == dto.BillShareParticipantStatusPAID {
			b.logger.Error(ctx, "cannot cancel bill share after participants have paid",
				zap.String("participant_id", participant.ID.String()),
				zap.String("bill_share_id", existingShare.ID.String()))

			return nil, errors.ErrInvalidUserInput.New("cannot cancel bill share after participants have paid")
		}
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

	updateParam.Note = fmt.Sprintf("%s (%s)", existingShare.Note, param.Reason)

	return b.billSharingStorage.UpdateBillShare(ctx, shareUUID, updateParam)
}

func (b billShareModule) DeclineBillShareRequest(
	ctx context.Context,
	shareID string,
	param dto.DeclineBillRequest,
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

	billShare, participant, err := b.billSharingStorage.GetBillShareWithParticipant(
		ctx,
		shareUUID,
		participantUser.SsoID,
	)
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
	if billShare.Status == dto.BillShareStatusCompleted ||
		billShare.Status == dto.BillShareStatusPartiallyPaid ||
		billShare.Status == dto.BillShareStatusCanceled {
		b.logger.Error(ctx, "bill share is no longer active",
			zap.String("status", string(billShare.Status)),
			zap.String("bill_share_id", billShare.ID.String()))

		return nil, errors.ErrInvalidUserInput.New("bill share is no longer active")
	}

	// cannot decline if already processing payment
	if participant.Status == dto.BillShareParticipantStatusPROCESSING {
		b.logger.Error(ctx, "participant payment is already being processed",
			zap.String("participant_id", participant.ID.String()),
			zap.String("bill_share_id", billShare.ID.String()))

		return nil, errors.ErrInvalidUserInput.New("payment is already being processed. Please wait.")
	}

	if param.Reason == "" {
		param.Reason = "Declined by participant"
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

	return b.checkAndUpdateBillShareStatus(ctx, shareUUID)
}

func (b billShareModule) InitiateUserP2PPayment(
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
