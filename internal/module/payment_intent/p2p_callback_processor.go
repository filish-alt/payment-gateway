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

// processP2PCallback handles P2P payment confirmation and returns accounting response
func (p *paymentIntent) processP2PCallback(
	ctx context.Context,
	sc dto.WebPaymentConfirmation,
	intent dto.PaymentIntent,
	method dto.PaymentMethod,
) (*accounting_client.MakeTransactionResponse, error) {
	// Type guard: only handle P2P payments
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

	ParticipantUser, err := p.userPersistence.GetUserByID(ctx, intent.ParticipantUserID)
	if err != nil {
		return nil, err
	}

	detail := map[string]interface{}{
		// Core identifiers
		"payment_intent_id":     intent.ID,
		"type":                  constant.PaymentTypeP2P,
		"detail_schema_version": "v2.0",

		// Participant (recipient) information
		"participant_user_id":         intent.ParticipantUserID,
		"participant_phone":           ParticipantUser.Phone,
		"participant_first_name":      ParticipantUser.FirstName,
		"participant_last_name":       ParticipantUser.LastName,
		"participant_middle_name":     ParticipantUser.MiddleName,
		"participant_full_name":       ParticipantUser.FirstName + " " + ParticipantUser.LastName,
		"participant_email":           ParticipantUser.Email,
		"participant_profile_picture": ParticipantUser.ProfilePicture,

		// Payer (sender) information
		"payer_user_id":         intent.PayerUserID,
		"payer_phone":           payerUser.Phone,
		"payer_first_name":      payerUser.FirstName,
		"payer_last_name":       payerUser.LastName,
		"payer_middle_name":     payerUser.MiddleName,
		"payer_full_name":       payerUser.FirstName + " " + payerUser.LastName,
		"payer_email":           payerUser.Email,
		"payer_profile_picture": payerUser.ProfilePicture,

		// Payment method details
		"payment_method_id":    method.ID,
		"payment_method_type":  method.Name,
		"payment_method_logo":  method.Logo,
		"payment_method_label": method.Label,

		// Financial details
		"amount":       intent.Amount.String(),
		"currency":     constant.ETB,
		"vat_amount":   0,
		"service_fee":  0,
		"provider_cut": 0,
		"net_amount":   intent.Amount.String(),

		// Transaction context
		"description":    intent.Description,
		"channel":        intent.Channel,
		"bill_ref_no":    sc.UniqueRefNo,
		"config_version": intent.ConfigVersion,

		// Timestamps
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
		recipientWalletID = ParticipantUser.WalletID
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

// handleP2PPostProcessing handles post-processing for successful P2P payments
func (p *paymentIntent) handleP2PPostProcessing(ctx context.Context, intent dto.PaymentIntent) error {
	if intent.BillShareID == uuid.Nil {
		return nil
	}

	// Bill Share scenario: Update participant status and check completion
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

	// Check if bill share is now complete
	completed, err := p.billSharingPersistence.CheckBillShareCompletion(ctx, intent.BillShareID)
	if err != nil {
		return err
	} else if completed {
		// Update the main bill share status to completed
		_, err := p.billSharingPersistence.UpdateBillShare(ctx, intent.BillShareID, dto.UpdateBillShare{
			Status: dto.BillShareStatusCompleted,
		})
		if err != nil {
			p.logger.Error(ctx, "failed to update bill share status to completed", zap.Error(err))
			return err
		}
	}

	return nil
}
