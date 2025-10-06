package merchant

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (m *merchant) GenerateMerchantPaymentKey(ctx context.Context,
	merchantID, paymentMethodID string) (*dto.MerchantPaymentKey, error) {
	ID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		m.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, err
	}

	pID, err := uuid.Parse(paymentMethodID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid payment method id")

		m.logger.Error(ctx, "invalid payment method id", zap.String("payment-method-id", paymentMethodID))

		return nil, err
	}

	merchant, err := m.merchantPersistence.GetMerchantByID(ctx, ID)
	if err != nil {
		return nil, err
	}

	// Security validation: ensure merchant is active before generating payment keys
	if merchant.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("cannot generate payment keys for inactive merchant")

		m.logger.Error(ctx, "attempted to generate payment key for inactive merchant",
			zap.String("merchant-id", merchantID),
			zap.String("status", string(merchant.Status)))

		return nil, err
	}

	clientID := m.pasetoToken.GenerateRandomKey()
	// generate secret key
	secretToken, tokenID, err := m.pasetoToken.CreatePasetoToken(merchant.ID,
		pID, time.Minute*time.Duration(m.tokenKeyconfig.ExpireAt))
	if err != nil {
		return nil, err
	}

	account, _, err := m.account.GetAccount(ctx, merchant.ID, "")
	if err != nil {
		return nil, err
	}
	// add merchant provider account
	if account.CbeAccountCbeMobileCashIn == "" {
		updateAccount, err := updateAccount(ctx, *account, *merchant, constant.CBEMobile, m.acc)
		if err != nil {
			return nil, err
		}

		if _, err := m.account.UpdateAccount(ctx, *updateAccount); err != nil {
			return nil, err
		}
	}

	merchantPaymentKey, err := m.merchantPersistence.CreateMerchantPaymentKey(ctx,
		dto.CreateMerchantPaymentKeyParams{
			TokenID:         tokenID,
			MerchantID:      ID,
			PaymentMethodID: pID,
			ClientID:        clientID,
		})
	if err != nil {
		return nil, err
	}

	merchant.SecretToken = secretToken
	merchantPaymentKey.Merchant = *merchant
	merchantPaymentKey.SecretKey = secretToken

	return merchantPaymentKey, nil
}
func updateAccount(ctx context.Context,
	account dto.Account, merchant dto.Merchant,
	paymentMethodName constant.PaymentProvider,
	acc accounting_client.AccountingClient) (*dto.UpdateAccountsParams, error) {
	updateParam := &dto.UpdateAccountsParams{
		ID: account.ID,
	}

	in, err := acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
		ParentID: account.BankIn, AccountHolder: merchant.ID.String(),
		Name: fmt.Sprintf("%v_%v_cash_in", merchant.Name, paymentMethodName), Balance: decimal.Zero})
	if err != nil {
		return nil, err
	}

	out, err := acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
		ParentID: account.BankOut, AccountHolder: merchant.ID.String(),
		Name: fmt.Sprintf("%v_%v_cash_out", merchant.Name, paymentMethodName), Balance: decimal.Zero})
	if err != nil {
		return nil, err
	}

	switch paymentMethodName {
	case constant.Telebirr:
		updateParam.TelebirrAccountIn = in.Data.ID
		updateParam.TelebirrAccountOut = out.Data.ID
	case constant.Airtime:
		updateParam.AirtimeAccountIn = in.Data.ID
		updateParam.AirtimeAccountOut = out.Data.ID
	case constant.AmharaBank:
		updateParam.AmharaBankAccountIn = in.Data.ID
	case constant.EnatBank:
		updateParam.EnatBankAccountIn = in.Data.ID
		updateParam.EnatBankAccountOut = out.Data.ID
	case constant.EtSwitch:
		updateParam.EtswitchAccountIn = in.Data.ID
	case constant.MPesa:
		updateParam.MpesaAccountIn = in.Data.ID
	case constant.Zemen:
		updateParam.ZemenBankAccountIn = in.Data.ID
	case constant.CBEMobile:
		updateParam.CbeAccountCbeMobileCashIn = in.Data.ID
	}

	return updateParam, nil
}
