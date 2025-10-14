package paymentprovider

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type PaymentProvider struct {
	logger        logit.Logger
	persistence   storage.PaymentProvider
	paymentMethod storage.PaymentMethod
	merchant      storage.Merchant
	account       storage.Accounts
	acc           accounting_client.AccountingClient
}

func Init(log logit.Logger, persistence storage.PaymentProvider,
	paymentMethod storage.PaymentMethod,
	merchant storage.Merchant,
	account storage.Accounts,
	acc accounting_client.AccountingClient) module.PaymentProvider {
	return &PaymentProvider{
		logger:        log,
		persistence:   persistence,
		paymentMethod: paymentMethod,
		merchant:      merchant,
		account:       account,
		acc:           acc,
	}
}

func (p *PaymentProvider) CreatePaymentProvider(ctx context.Context, merchantID,
	paymentMethodID string, req []byte) (*dto.PaymentProviderConfig, error) {
	merchantIDUUID, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
		p.logger.Error(ctx, "invalid merchant id", zap.Any("merchant-id", merchantID), zap.Error(err))

		return nil, err
	}

	paymentMethodIDUUID, err := uuid.Parse(paymentMethodID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid paymentMethod id")
		p.logger.Error(ctx, "invalid paymentMethod id", zap.Any("payment-method-id",
			paymentMethodID), zap.Error(err))

		return nil, err
	}

	paymentMethod, err := p.paymentMethod.GetPaymentMethodByID(ctx, paymentMethodIDUUID)
	if err != nil {
		return nil, err
	}

	if err := dto.Validate(req, paymentMethod.Name); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input for creating payment provider config")
		p.logger.Error(ctx,
			"invalid user input for creating payment provider config", zap.Error(err))

		return nil, err
	}

	pr, err := p.persistence.CreatePaymentProvider(ctx, dto.CreatePaymentProvider{
		MerchantID:        merchantIDUUID,
		PaymentMethodID:   paymentMethodIDUUID,
		Config:            req,
		PaymentMethodName: paymentMethod.Name,
	})
	if err != nil {
		return nil, err
	}

	merchant, err := p.merchant.GetMerchantByID(ctx, merchantIDUUID)
	if err != nil {
		return nil, err
	}

	account, _, err := p.account.GetAccount(ctx, merchantIDUUID, "")
	if err != nil {
		return nil, err
	}

	promise.PushJob(ctx, p.logger, promise.SetParams(promise.RetryParams{
		InitialInterval: 1 * time.Minute,
	}), promise.Job[*dto.UpdateAccountsParams]{
		Name: fmt.Sprintf("create-merchant-wallet-%v", merchant.ID),
		Operation: func(ctx context.Context) (*dto.UpdateAccountsParams, error) {
			updateParam := &dto.UpdateAccountsParams{
				ID: account.ID,
			}

			in, err := p.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: account.BankIn, AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_%v_cash_in", merchant.Name, paymentMethod.Name), Balance: decimal.Zero})
			if err != nil {
				return nil, err
			}

			out, err := p.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: account.BankOut, AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_%v_cash_out", merchant.Name, paymentMethod.Name), Balance: decimal.Zero})
			if err != nil {
				return nil, err
			}

			switch paymentMethod.Name {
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
		},
		OnSuccess: func(ctx context.Context, account *dto.UpdateAccountsParams) error {
			if _, err := p.account.UpdateAccount(ctx, *account); err != nil {
				return err
			}

			return nil
		},
	})

	return pr, nil
}
