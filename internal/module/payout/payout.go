package payout

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"
	"strings"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/dongri/phonenumber"
	"github.com/google/uuid"

	"go.uber.org/zap"
)

type payOut struct {
	payOutPersistence        storage.PayOut
	paymentMethodPersistence storage.PaymentMethod
	log                      logit.Logger
	acc                      accounting_client.AccountingClient
	accountingParams         state.AccountingParams
	merchant                 storage.Merchant
	telebirrPlatform         platform.Telebirr
	enatBankPlatform         platform.EnatBank
	paymentProvider          storage.PaymentProvider
	wallet                   storage.Wallet
}

func Init(
	payOutPersistence storage.PayOut,
	log logit.Logger,
	acc accounting_client.AccountingClient,
	accountingParams state.AccountingParams,
	merchant storage.Merchant,
	telebirrPlatform platform.Telebirr,
	enatBankPlatform platform.EnatBank,
	paymentMethodPersistence storage.PaymentMethod,
	paymentProvider storage.PaymentProvider,
	wallet storage.Wallet,
) module.PayOut {
	return &payOut{
		payOutPersistence:        payOutPersistence,
		log:                      log,
		acc:                      acc,
		accountingParams:         accountingParams,
		merchant:                 merchant,
		telebirrPlatform:         telebirrPlatform,
		enatBankPlatform:         enatBankPlatform,
		paymentMethodPersistence: paymentMethodPersistence,
		paymentProvider:          paymentProvider,
		wallet:                   wallet,
	}
}

func (p *payOut) Payout(ctx context.Context) {
	p.log.Info(ctx, "payout cron started", zap.Any("started_at", time.Now()))

	param := pagewave.PgnFltQueryParams{
		LinkOperator: "AND",
	}

	param.Filter = pagewave.CreateFilter("balance", ">", "0")

	param.Filter = pagewave.AddFilter(
		param.Filter, "status", "=", `"ACTIVE"`)

	param.Filter = pagewave.AddFilter(
		param.Filter, "parent_id", "=", `"`+p.accountingParams.MerchantsAccountParentID+`"`)

	mc, err := p.acc.GetAccounts(ctx, param)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, err.Error())
		p.log.Error(ctx,
			"error occurred getting user personal account",
			zap.Error(err),
		)

		return
	}

	for a := range mc.Data {
		merchantID, err := uuid.Parse(mc.Data[a].AccountHolder)
		if err != nil {
			err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")
			p.log.Error(ctx,
				"invalid merchant id",
				zap.String("merchant-id", mc.Data[a].AccountHolder),
				zap.Error(err),
			)

			continue
		}

		acc, err := p.merchant.GetActiveMerchantBankAccount(ctx, merchantID)
		if err != nil {
			continue
		}

		payout, err := p.payOutPersistence.CreatePayOut(ctx, dto.PayOut{
			CallBackURL: acc.Merchant.CallbackURL,
			PaidTo:      acc.ID,
			Amount:      mc.Data[a].Balance,
		})
		if err != nil {
			continue
		}

		pm, err := p.paymentMethodPersistence.GetPaymentMethodByID(ctx, acc.BankID)
		if err != nil {
			continue
		}

		account := ""

		switch pm.Name {
		case constant.Telebirr:
			account = p.accountingParams.TelebirrCashOutAccount
		case constant.EnatBank:
			account = p.accountingParams.EnatBankCashOutAccount
		}

		wallet, err := p.wallet.GetPrimaryWalletByMerchantID(ctx, acc.Merchant.ID)
		if err != nil {
			continue
		}

		tx, err := p.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
			Ledgers: []accounting_client.Ledgers{
				{
					AccountID:            wallet.WalletID,
					CreditDebitIndicator: accounting_client.BalanceTypeDebit,
					Amount:               payout.Amount,
				},
				{
					AccountID:            account,
					CreditDebitIndicator: accounting_client.BalanceTypeCredit,
					Amount:               payout.Amount,
				},
			},
			Transaction: accounting_client.Transaction{
				ProductPaymentID:       payout.ID.String(),
				Note:                   "Automated Payout",
				Type:                   accounting_client.TransactionTypeWithdraw,
				PaymentReferenceNumber: payout.ID.String(),
				Detail: map[string]interface{}{
					// Core identifiers
					"payout_id":             payout.ID,
					"type":                  constant.TransactionTypeWithdraw,
					"detail_schema_version": "v2.0",

					// Merchant information
					"merchant_id":            acc.Merchant.ID,
					"merchant_name":          acc.Merchant.Name,
					"merchant_business_name": acc.Merchant.MerchantName,
					"merchant_phone":         phonenumber.Parse(acc.Merchant.PhoneNumber, "ET"),
					"merchant_email":         acc.Merchant.Email,
					"merchant_logo":          acc.Merchant.Logo,

					// Payment method details
					"payment_method":       pm.Name,
					"payment_method_id":    pm.ID,
					"payment_method_logo":  pm.Logo,
					"payment_method_label": pm.Label,

					// Financial details
					"amount":       payout.Amount.String(),
					"currency":     constant.ETB,
					"vat_amount":   0,
					"service_fee":  0,
					"provider_cut": 0,
					"net_amount":   payout.Amount.String(),

					"description": "Automated Payout",
					"bill_ref_no": payout.ID.String(),

					// Bank account details
					"bank_account_id":     acc.ID,
					"bank_account_number": acc.AccountNumber,

					// Wallet information
					"wallet_id": wallet.ID,

					// Transaction metadata
					"created_at":        payout.CreatedAt,
					"processing_source": "CRON_JOB",
				},
			},
		})
		if err != nil {
			if _, err := p.payOutPersistence.UpdatePayOut(ctx, dto.PayOut{
				ID:           payout.ID,
				Status:       string(constant.StatusFailed),
				ReasonFailed: err.Error(),
			}); err != nil {
				continue
			}

			if strings.Contains(err.Error(), "insufficient balance") {
				err = errors.ErrInsufficientBalance.Wrap(err, err.Error())
				p.log.Warn(
					ctx,
					"insufficient balance",
					zap.Error(err),
					zap.String("payout-id", payout.ID.String()),
				)

				continue
			}

			err := errors.ErrAccountingClientError.Wrap(err, err.Error())
			p.log.Error(ctx, "error occurred processing payout in accounting", zap.Error(err))

			continue
		}

		if _, err := p.payOutPersistence.UpdatePayOut(ctx, dto.PayOut{
			ID:            payout.ID,
			TransactionID: tx.Data.Transaction.ID,
		}); err != nil {
			continue
		}

		providerConfig, Ok, err := p.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
			MerchantID:        acc.Merchant.ID,
			PaymentMethodID:   pm.ID,
			PaymentMethodName: pm.Name,
		})
		if err != nil {
			return
		}

		switch pm.Name {
		case constant.Telebirr:
			var config *state.TLConfig
			if Ok {
				config, Ok = providerConfig.Config.(*state.TLConfig)
				if !Ok {
					err = errors.ErrBadRequest.New(
						"invalid payment provider configuration")
					p.log.Error(ctx,
						"invalid payment provider configuration",
						zap.String("payment_method", string(constant.Telebirr)),
						zap.String("merchant_id", acc.MerchantID.String()),
						zap.Error(err),
					)

					return
				}
			}

			p.processTelebirrPayout(ctx, *acc, *payout, config)
		case constant.EnatBank:
			var config *state.EnatBankConfig
			if Ok {
				config, Ok = providerConfig.Config.(*state.EnatBankConfig)
				if !Ok {
					err = errors.ErrBadRequest.New(
						"invalid payment provider configuration")
					p.log.Error(ctx,
						"invalid payment provider configuration",
						zap.String("payment_method", string(pm.Name)),
						zap.String("merchant_id", acc.Merchant.ID.String()),
						zap.Error(err),
					)

					return
				}
			}

			p.processEnatBankPayout(ctx, *acc, *payout, tx.Data.Transaction.ID, config)
		}
	}
}

func (p *payOut) processTelebirrPayout(ctx context.Context,
	acc dto.MerchantBankAccount, payout dto.PayOut,
	config *state.TLConfig) {
	if _, err := p.telebirrPlatform.PayOut(ctx, telebirr.PayOut{
		ID:              payout.ID,
		ReceiverParty:   acc.Merchant.PhoneNumber,
		Amount:          payout.Amount,
		TransactionName: string(constant.TransactionTypeWithdraw),
	}, config); err != nil {
		p.reverseTransaction(ctx, payout, err)
	}
}

func (p *payOut) processEnatBankPayout(
	ctx context.Context,
	acc dto.MerchantBankAccount,
	payout dto.PayOut,
	transID uuid.UUID,
	config *state.EnatBankConfig) {
	resp, err := p.enatBankPlatform.Payout(ctx, enatbank.PayOut{
		ID:            payout.ID,
		ReceiverParty: acc.AccountNumber,
		TransactionID: transID,
		Amount:        payout.Amount,
		Narration:     fmt.Sprintf("B2C payment with ID %s", payout.ID.String()),
	}, config)
	if err != nil {
		p.reverseTransaction(ctx, payout, err)
		return
	}

	if _, err := p.payOutPersistence.UpdatePayOut(ctx, dto.PayOut{
		ID:              payout.ID,
		Status:          string(constant.StatusSucceeded),
		ProviderTransID: resp.CBSID,
	}); err != nil {
		return
	}
}

func (p *payOut) reverseTransaction(ctx context.Context, payout dto.PayOut, err error) {
	// reverting transaction
	tx, er := p.acc.Reverse(ctx, payout.TransactionID)
	if er != nil {
		err := errors.ErrAccountingClientError.Wrap(er, er.Error())
		p.log.Error(ctx, "error occurred reverting cash out in accounting", zap.Error(err))

		return
	}

	p.log.Info(ctx,
		"reversed transaction",
		zap.String("transaction_id", payout.TransactionID.String()),
		zap.String("reverse_transaction_id", tx.Data.Transaction.ID.String()),
	)

	if _, err := p.payOutPersistence.UpdatePayOut(ctx, dto.PayOut{
		ID:           payout.ID,
		Status:       string(constant.StatusFailed),
		ReasonFailed: err.Error(),
		Remark:       tx.Data.Transaction.ID.String(),
	}); err != nil {
		return
	}
}

func (p *payOut) PayOutCallBack(ctx context.Context, req telebirr.InitTransactionResult) (*dto.PayOut, error) {
	ID, err := uuid.Parse(req.Header.OriginatorConversationID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "error parsing Originator ConversationID")
		p.log.Error(ctx, "error parsing Originator ConversationID", zap.Any("OriginatorConversation_id",
			req.Header.OriginatorConversationID), zap.Error(err))

		return &dto.PayOut{ID: uuid.Nil, TransactionID: uuid.Nil}, err
	}

	payout, err := p.payOutPersistence.GetPayOut(ctx, ID)
	if err != nil {
		return &dto.PayOut{ID: uuid.Nil, TransactionID: uuid.Nil}, err
	}

	if payout.ProviderTransID != "" && payout.ProviderTransID == req.Body.TransactionResult.TransactionID {
		err := errors.ErrTelebirrError.New("provider transaction id already exist")
		p.log.Error(ctx, "provider exists", zap.Error(err))

		return payout, nil
	}

	if payout.Status == string(constant.StatusSucceeded) {
		return payout, nil
	}

	if req.Body.ResultCode != "0" {
		p.reverseTransaction(ctx, *payout, fmt.Errorf(req.Body.ResultDesc))

		err = errors.ErrBadRequest.New(req.Body.ResultDesc)
		p.log.Error(ctx, req.Body.ResultDesc, zap.Error(err))

		return payout, nil
	}

	payout, err = p.payOutPersistence.UpdatePayOut(ctx, dto.PayOut{
		ID:              payout.ID,
		Status:          string(constant.StatusSucceeded),
		ProviderTransID: req.Body.TransactionResult.TransactionID,
	})
	if err != nil {
		p.reverseTransaction(ctx, *payout, err)
		return payout, err
	}

	return payout, nil
}
