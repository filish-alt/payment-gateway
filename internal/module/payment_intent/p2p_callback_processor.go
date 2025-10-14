package paymentintent

import (
	"context"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"

	accounting_client "dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (p *paymentIntent) processP2PCallback(
	ctx context.Context,
	sc dto.WebPaymentConfirmation,
	intent dto.PaymentIntent,
	method dto.PaymentMethod,
) (*accounting_client.MakeTransactionResponse, error) {
	if intent.PaymentType != constant.PaymentTypeP2P {
		p.logger.Error(ctx, "P2P callback processor invoked for non-P2P payment type",
			zap.String("payment_type", string(intent.PaymentType)))

		return nil, errors.ErrBadRequest.New("P2P callback processor invoked for non-P2P payment type")
	}

	if intent.Status != constant.StatusAccountingTransactionPending {
		return &accounting_client.MakeTransactionResponse{}, nil
	}

	payerUser, err := p.userPersistence.GetUserByID(ctx, intent.PayerUserID)
	if err != nil {
		return nil, err
	}

	participantUser, err := p.userPersistence.GetUserByID(ctx, intent.ParticipantUserID)
	if err != nil {
		return nil, err
	}

	detail := map[string]interface{}{
		"payment_intent_id":     intent.ID,
		"type":                  constant.PaymentTypeP2P,
		"detail_schema_version": "v2.0",

		"participant_user_id":         intent.ParticipantUserID,
		"participant_phone":           participantUser.Phone,
		"participant_first_name":      participantUser.FirstName,
		"participant_last_name":       participantUser.LastName,
		"participant_middle_name":     participantUser.MiddleName,
		"participant_full_name":       participantUser.FirstName + " " + participantUser.LastName,
		"participant_email":           participantUser.Email,
		"participant_profile_picture": participantUser.ProfilePicture,

		"payer_user_id":         intent.PayerUserID,
		"payer_phone":           payerUser.Phone,
		"payer_first_name":      payerUser.FirstName,
		"payer_last_name":       payerUser.LastName,
		"payer_middle_name":     payerUser.MiddleName,
		"payer_full_name":       payerUser.FirstName + " " + payerUser.LastName,
		"payer_email":           payerUser.Email,
		"payer_profile_picture": payerUser.ProfilePicture,

		"payment_method_id":    method.ID,
		"payment_method_type":  method.Name,
		"payment_method_logo":  method.Logo,
		"payment_method_label": method.Label,

		"amount":       intent.Amount.String(),
		"currency":     constant.ETB,
		"vat_amount":   0,
		"service_fee":  0,
		"provider_cut": 0,
		"net_amount":   intent.Amount.String(),

		"description":    intent.Description,
		"channel":        intent.Channel,
		"bill_ref_no":    sc.UniqueRefNo,
		"config_version": intent.ConfigVersion,

		"created_at":       intent.CreatedAt,
		"updated_at":       intent.UpdatedAt,
		"transaction_time": intent.TransTime,
	}

	var recipientWalletID string
	if intent.BillShareID != uuid.Nil {
		recipientWalletID = payerUser.WalletID
		detail["participant_id"] = intent.ParticipantID
		detail["bill_share_id"] = intent.BillShareID
	} else {
		recipientWalletID = participantUser.WalletID
	}

	ledgers := []accounting_client.Ledgers{
		{
			AccountID:            sc.PaymentProviderAccount,
			CreditDebitIndicator: accounting_client.BalanceTypeDebit,
			Amount:               intent.Amount,
		},
		{
			AccountID:            recipientWalletID,
			CreditDebitIndicator: accounting_client.BalanceTypeCredit,
			Amount:               intent.Amount,
		},
	}

	accResp, err := p.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
		Transaction: accounting_client.Transaction{
			Type:                   accounting_client.TransactionTypeTransfer,
			ProductPaymentID:       intent.ID.String(),
			Note:                   intent.Description,
			PaymentReferenceNumber: sc.UniqueRefNo,
			Detail:                 detail,
		},
		Ledgers: ledgers,
	})
	if err != nil {
		p.logger.Error(ctx, "unable to make P2P transaction on accounting system", zap.Error(err))
		return nil, errors.ErrAccountingClientError.Wrap(err, "unable to make P2P transaction on accounting system")
	}

	return accResp, nil
}

func (p *paymentIntent) handleP2PPostProcessing(ctx context.Context, intent dto.PaymentIntent) error {
	if intent.PaymentRequestID != uuid.Nil {
		if err := p.updatePaymentRequestStatus(ctx, intent.PaymentRequestID); err != nil {
			p.logger.Error(ctx, "failed to update payment request status",
				zap.String("payment_request_id", intent.PaymentRequestID.String()),
				zap.Error(err))
		}
	}

	if intent.BillShareID == uuid.Nil {
		return nil
	}

	return p.processBillShareCompletion(ctx, intent)
}

func (p *paymentIntent) updatePaymentRequestStatus(ctx context.Context, paymentRequestID uuid.UUID) error {
	_, err := p.paymentRequestPersistence.UpdatePaymentRequestStatus(ctx, paymentRequestID, dto.PaymentRequestStatusPaid)
	if err != nil {
		return err
	}

	p.logger.Info(ctx, "payment request marked as PAID",
		zap.String("payment_request_id", paymentRequestID.String()))

	return nil
}

func (p *paymentIntent) handlePaymentRequestFailure(ctx context.Context, paymentRequestID uuid.UUID) error {
	_, err := p.paymentRequestPersistence.UpdatePaymentRequestStatus(
		ctx,
		paymentRequestID,
		dto.PaymentRequestStatusPending)

	return err
}

func (p *paymentIntent) handleP2PFailurePostProcessing(ctx context.Context, intent dto.PaymentIntent) error {
	if intent.PaymentRequestID != uuid.Nil {
		return p.handlePaymentRequestFailure(ctx, intent.PaymentRequestID)
	}

	if intent.BillShareID != uuid.Nil {
		return p.handleBillShareFailure(ctx, intent)
	}

	return nil
}

func (p *paymentIntent) handleBillShareFailure(ctx context.Context, intent dto.PaymentIntent) error {
	_, err := p.billSharingPersistence.UpdateBillShareParticipantStatus(
		ctx,
		intent.ParticipantID,
		dto.UpdateBillShareParticipant{
			Status: dto.BillShareParticipantStatusPENDING,
		},
	)
	if err != nil {
		return err
	}

	billShare, err := p.billSharingPersistence.GetBillShareByID(ctx, intent.BillShareID)
	if err != nil {
		return err
	}

	newStatus := p.calculateBillShareStatus(billShare)
	if newStatus != billShare.Status {
		_, err := p.billSharingPersistence.UpdateBillShare(ctx, intent.BillShareID, dto.UpdateBillShare{
			Status: newStatus,
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func (p *paymentIntent) processBillShareCompletion(ctx context.Context, intent dto.PaymentIntent) error {
	_, err := p.billSharingPersistence.UpdateBillShareParticipantStatus(
		ctx,
		intent.ParticipantID,
		dto.UpdateBillShareParticipant{
			Status: dto.BillShareParticipantStatusPAID,
		},
	)
	if err != nil {
		return err
	}

	billShare, err := p.billSharingPersistence.GetBillShareByID(ctx, intent.BillShareID)
	if err != nil {
		return err
	}

	newStatus := p.calculateBillShareStatus(billShare)
	if newStatus != billShare.Status {
		_, err := p.billSharingPersistence.UpdateBillShare(ctx, intent.BillShareID, dto.UpdateBillShare{
			Status: newStatus,
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func (p *paymentIntent) calculateBillShareStatus(billShare *dto.BillShare) dto.BillShareStatus {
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

	if paidCount == totalParticipants {
		return dto.BillShareStatusCompleted
	}

	if (pendingCount + processingCount) == 0 {
		if declinedCount > 0 {
			return dto.BillShareStatusPartiallyPaid
		}

		return dto.BillShareStatusCompleted
	}

	return billShare.Status
}
