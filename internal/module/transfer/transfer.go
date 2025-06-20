package transfer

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

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/dongri/phonenumber"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type transfer struct {
	transferStorage          storage.Transfer
	paymentMethodStorage     storage.PaymentMethod
	merchantPersistence      storage.Merchant
	paymentIntentPersistence storage.PaymentIntent
	log                      logit.Logger
	telebirrPlatform         platform.Telebirr
	enatBankPlatform         platform.EnatBank
	acc                      accounting_client.AccountingClient
	accountingParams         state.AccountingParams
	paymentProvider          storage.PaymentProvider
	wallet                   storage.Wallet
}

func Init(transferStorage storage.Transfer,
	paymentMethodStorage storage.PaymentMethod,
	merchantPersistence storage.Merchant,
	paymentIntentPersistence storage.PaymentIntent,
	log logit.Logger,
	acc accounting_client.AccountingClient,
	accountingParams state.AccountingParams,
	telebirrPlatform platform.Telebirr,
	enatBankPlatform platform.EnatBank,
	paymentProvider storage.PaymentProvider,
	wallet storage.Wallet,
) module.Transfer {
	return &transfer{
		transferStorage:          transferStorage,
		paymentMethodStorage:     paymentMethodStorage,
		log:                      log,
		merchantPersistence:      merchantPersistence,
		paymentIntentPersistence: paymentIntentPersistence,
		acc:                      acc,
		accountingParams:         accountingParams,
		telebirrPlatform:         telebirrPlatform,
		enatBankPlatform:         enatBankPlatform,
		paymentProvider:          paymentProvider,
		wallet:                   wallet,
	}
}

func (t *transfer) Create(ctx context.Context, param dto.CreateTransfer) (*dto.Transfer, error) {
	paymentmethods, _, err := t.paymentMethodStorage.GetAllPaymentMethods(ctx, pagewave.FilterParams{})
	if err != nil {
		return nil, err
	}

	if err := param.Validate(paymentmethods); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		t.log.Error(ctx,
			"Invalid Input", zap.Error(err))

		return nil, err
	}

	transferSource := constant.TransferSourceExternal

	var merchant *dto.Merchant

	if domain, ok := ctx.Value("x-domain").(string); ok {
		switch domain {
		case string(constant.Merchant):
			mID, ok := ctx.Value("x-tenant").(string)
			if !ok {
				err = errors.ErrInvalidUserInput.New("invalid merchant id")
				t.log.Error(ctx, "invalid merchant id", zap.Error(err))

				return nil, err
			}

			merchantID, err := uuid.Parse(mID)
			if err != nil {
				err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
				t.log.Error(ctx, "invalid merchant id", zap.Any("merchant-id", ctx.Value("x-tenant")), zap.Error(err))

				return nil, err
			}

			merchant, err = t.merchantPersistence.GetMerchantByID(ctx, merchantID)
			if err != nil {
				return nil, err
			}

			transferSource = constant.TransferSourceInternal

		case string(constant.User):
			m, ok := ctx.Value("x-merchant").(dto.Merchant)
			if !ok {
				err = errors.ErrInvalidUserInput.New("invalid merchant ")
				t.log.Error(ctx, "invalid merchant id", zap.Any("merchant", ctx.Value("x-merchant")), zap.Error(err))

				return nil, err
			}

			merchant = &m
		}
	}

	if param.CallBackURL == "" {
		param.CallBackURL = merchant.CallbackURL
	}

	if param.ReturnURL == "" {
		param.ReturnURL = merchant.ReturnURL
	}

	return t.transferStorage.Create(ctx, merchant.ID, param, transferSource)
}

func (t *transfer) Confirm(ctx context.Context, param string) (*dto.Transfer, error) {
	requestID, err := uuid.Parse(param)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid transfer request id")
		t.log.Error(ctx, "invalid transfer request id", zap.Any("transfer-request-id", param), zap.Error(err))

		return nil, err
	}

	var merchant *dto.Merchant

	if domain, ok := ctx.Value("x-domain").(string); ok {
		switch domain {
		case string(constant.Merchant):
			mID, ok := ctx.Value("x-tenant").(string)
			if !ok {
				err = errors.ErrInvalidUserInput.New("invalid merchant id")
				t.log.Error(ctx, "invalid merchant id", zap.Error(err))

				return nil, err
			}

			merchantID, err := uuid.Parse(mID)
			if err != nil {
				err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
				t.log.Error(ctx, "invalid merchant id", zap.Any("merchant-id", ctx.Value("x-tenant")), zap.Error(err))

				return nil, err
			}

			merchant, err = t.merchantPersistence.GetMerchantByID(ctx, merchantID)
			if err != nil {
				return nil, err
			}

		case string(constant.User):
			m, ok := ctx.Value("x-merchant").(dto.Merchant)
			if !ok {
				err = errors.ErrInvalidUserInput.New("invalid merchant ")
				t.log.Error(ctx, "invalid merchant id", zap.Any("merchant", ctx.Value("x-merchant")), zap.Error(err))

				return nil, err
			}

			merchant = &m
		}
	}

	request, err := t.transferStorage.GetTransferRequest(ctx, requestID, merchant.ID)
	if err != nil {
		return nil, err
	}

	if request.Status == constant.StatusProcessing {
		err := errors.ErrBadRequest.New("your request is being processed")
		t.log.Error(ctx, "transfer is on process",
			zap.Any("transfer-request-id", request.ID), zap.Error(err))

		return nil, err
	}

	if request.Status == constant.StatusFailed || request.Status == constant.StatusSucceeded {
		err := errors.ErrBadRequest.New("request exists")
		t.log.Error(ctx, "request exists",
			zap.Any("transfer-request-id", request.ID), zap.Error(err))

		return nil, err
	}

	bankIdentifier, err := uuid.Parse(request.BankIdentifier)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid bank identifier")
		t.log.Error(ctx, "invalid bank identifier", zap.Any("bank-id", request.BankIdentifier), zap.Error(err))

		return nil, err
	}

	paymentMethod, err := t.paymentMethodStorage.GetPaymentMethodByID(ctx, bankIdentifier)
	if err != nil {
		return nil, err
	}

	if paymentMethod.PayoutSupport != constant.StatusBoolYes {
		err := errors.ErrBadRequest.New("payout is not supported with the chosen payment method")
		t.log.Error(ctx,
			"payout is supported with the chosen payment method", zap.Error(err))

		return nil, err
	}

	if paymentMethod.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("the payment method is not active")
		t.log.Error(ctx,
			"the payment method is not active", zap.String("method status",
				string(paymentMethod.Status)), zap.Error(err))

		return nil, err
	}

	method := map[constant.PaymentProvider]func(
		ctx context.Context,
		transfer dto.Transfer,
		pm dto.PaymentMethod,
	) error{
		constant.EnatBank: t.processEnatBankPayout,
		constant.Telebirr: t.processTelebirrPayout,
	}

	py, ok := method[paymentMethod.Name]
	if !ok {
		err := errors.ErrBadRequest.New("unsupported payment method provided")
		t.log.Error(ctx,
			"unsupported payment method provided",
			zap.String("payment-method", string(paymentMethod.Name)),
			zap.Error(err))

		return nil, err
	}

	if _, err := t.transferStorage.UpdateTransferRequest(ctx, dto.Transfer{
		ID:     requestID,
		Status: constant.StatusProcessing,
	}); err != nil {
		return nil, err
	}

	account := ""

	switch paymentMethod.Name {
	case constant.Telebirr:
		account = t.accountingParams.TelebirrCashOutAccount
	case constant.EnatBank:
		account = t.accountingParams.EnatBankCashOutAccount
	}

	wallet, err := t.wallet.GetPrimaryWalletByMerchantID(ctx, merchant.ID)
	if err != nil {
		return nil, err
	}

	tx, err := t.acc.MakeTransaction(ctx, accounting_client.MakeTransactionRequest{
		Ledgers: []accounting_client.Ledgers{
			{
				AccountID:            wallet.WalletID,
				CreditDebitIndicator: accounting_client.BalanceTypeDebit,
				Amount:               request.TransferAmount,
			},
			{
				AccountID:            account,
				CreditDebitIndicator: accounting_client.BalanceTypeCredit,
				Amount:               request.TransferAmount,
			},
		},
		Transaction: accounting_client.Transaction{
			ProductPaymentID: request.ID.String(),
			Note:             string(constant.TransactionTypeTransfer),
			Type:             accounting_client.TransactionTypeWithdraw,
			Detail: map[string]interface{}{
				"payment_method":      paymentMethod.Name,
				"merchant_id":         merchant.ID,
				"merchant_name":       merchant.Name,
				"merchant_phone":      phonenumber.Parse(merchant.PhoneNumber, "ET"),
				"merchant_email":      merchant.Email,
				"beneficiary_name":    request.RecipientName,
				"beneficiary_account": request.RecipientAccount,
				"amount":              request.TransferAmount,
				"type":                constant.TransactionTypeTransfer,
			},
		},
	})
	if err != nil {
		if _, err := t.transferStorage.UpdateTransferRequest(ctx, dto.Transfer{
			ID:           request.ID,
			Status:       constant.StatusFailed,
			ReasonFailed: err.Error(),
		}); err != nil {
			return nil, err
		}

		if strings.Contains(err.Error(), "insufficient balance") {
			err := errors.ErrInsufficientBalance.Wrap(err, err.Error())
			t.log.Warn(
				ctx,
				"insufficient balance",
				zap.Error(err),
				zap.String("transfer-id", request.ID.String()),
			)

			return nil, err
		}

		err = errors.ErrAccountingClientError.Wrap(err, err.Error())
		t.log.Error(ctx, "error occurred processing payout in accounting", zap.Error(err))

		return nil, err
	}

	request, err = t.transferStorage.UpdateTransferRequest(ctx, dto.Transfer{
		ID:            request.ID,
		TransactionID: tx.Data.Transaction.ID,
	})
	if err != nil {
		return nil, err
	}

	if err := py(ctx, *request, *paymentMethod); err != nil {
		return nil, err
	}

	return request, nil
}

func (t *transfer) processTelebirrPayout(ctx context.Context,
	trans dto.Transfer, pm dto.PaymentMethod) error {
	providerConfig, Ok, err := t.paymentProvider.CheckPaymentProvider(ctx,
		dto.CheckMerchantProviderConfig{
			MerchantID:        trans.MerchantID,
			PaymentMethodID:   pm.ID,
			PaymentMethodName: pm.Name,
		})
	if err != nil {
		return err
	}

	var config *state.TLConfig
	if Ok {
		config, Ok = providerConfig.Config.(*state.TLConfig)
		if !Ok {
			err = errors.ErrBadRequest.New(
				"invalid payment provider configuration")
			t.log.Error(ctx,
				"invalid payment provider configuration",
				zap.String("payment_method", string(pm.Name)),
				zap.String("merchant_id", trans.MerchantID.String()),
				zap.Error(err),
			)

			return err
		}
	}

	if _, err := t.telebirrPlatform.PayOut(ctx, telebirr.PayOut{
		ID:              trans.ID,
		ReceiverParty:   phonenumber.Parse(trans.RecipientAccount, "ET"),
		Amount:          trans.TransferAmount,
		TransactionName: string(constant.Payout),
	}, config); err != nil {
		t.reverseTransaction(ctx, trans, err)
		return err
	}

	return nil
}

func (t *transfer) processEnatBankPayout(
	ctx context.Context,
	transfer dto.Transfer, pm dto.PaymentMethod) error {
	providerConfig, ok, err := t.paymentProvider.CheckPaymentProvider(ctx,
		dto.CheckMerchantProviderConfig{
			MerchantID:        transfer.MerchantID,
			PaymentMethodID:   pm.ID,
			PaymentMethodName: pm.Name,
		})
	if err != nil {
		return err
	}

	var config *state.EnatBankConfig
	if ok {
		config, ok = providerConfig.Config.(*state.EnatBankConfig)
		if !ok {
			err = errors.ErrBadRequest.New(
				"invalid payment provider configuration")
			t.log.Error(ctx,
				"invalid payment provider configuration",
				zap.String("payment_method", string(pm.Name)),
				zap.String("merchant_id", transfer.MerchantID.String()),
				zap.Error(err),
			)

			return err
		}
	}

	resp, err := t.enatBankPlatform.Payout(ctx, enatbank.PayOut{
		ID:            transfer.ID,
		ReceiverParty: transfer.RecipientAccount,
		TransactionID: transfer.TransactionID,
		Amount:        transfer.TransferAmount,
		Narration:     fmt.Sprintf("B2C payment with ID %s", transfer.ID.String()),
	}, config)
	if err != nil {
		t.reverseTransaction(ctx, transfer, err)
		return err
	}

	if _, err := t.transferStorage.UpdateTransferRequest(ctx, dto.Transfer{
		ID:              transfer.ID,
		Status:          constant.StatusSucceeded,
		ProviderTransID: resp.CBSID,
	}); err != nil {
		return err
	}

	return nil
}

func (t *transfer) reverseTransaction(ctx context.Context, transfer dto.Transfer, err error) {
	// reverting transaction
	tx, er := t.acc.Reverse(ctx, transfer.TransactionID)
	if er != nil {
		err := errors.ErrAccountingClientError.Wrap(er, er.Error())
		t.log.Error(ctx, "error occurred reverting cash out in accounting", zap.Error(err))

		return
	}

	t.log.Info(ctx,
		"reversed transaction",
		zap.String("transaction_id", transfer.TransactionID.String()),
		zap.String("reverse_transaction_id", tx.Data.Transaction.ID.String()),
	)

	if _, err := t.transferStorage.UpdateTransferRequest(ctx, dto.Transfer{
		ID:           transfer.ID,
		Status:       constant.StatusFailed,
		ReasonFailed: err.Error(),
		Remark:       tx.Data.Transaction.ID.String(),
	}); err != nil {
		return
	}
}

func (t *transfer) PayOutCallBack(ctx context.Context,
	req telebirr.InitTransactionResult) (*dto.Transfer, error) {
	ID, err := uuid.Parse(req.Header.OriginatorConversationID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "error parsing Originator ConversationID")
		t.log.Error(ctx, "error parsing Originator ConversationID", zap.Any("OriginatorConversation_id",
			req.Header.OriginatorConversationID), zap.Error(err))

		return &dto.Transfer{ID: uuid.Nil, TransactionID: uuid.Nil}, err
	}

	transfer, err := t.transferStorage.GetTransferRequest(ctx, ID, uuid.Nil)
	if err != nil {
		return &dto.Transfer{ID: uuid.Nil, TransactionID: uuid.Nil}, err
	}

	if transfer.ProviderTransID != "" && transfer.ProviderTransID == req.Body.TransactionResult.TransactionID {
		err := errors.ErrTelebirrError.New("provider transaction id already exist")
		t.log.Error(ctx, "provider exists", zap.Error(err))

		return transfer, nil
	}

	if transfer.Status == constant.StatusSucceeded {
		return transfer, nil
	}

	if req.Body.ResultCode != "0" {
		t.reverseTransaction(ctx, *transfer, fmt.Errorf(req.Body.ResultDesc))

		err = errors.ErrBadRequest.New(req.Body.ResultDesc)
		t.log.Error(ctx, req.Body.ResultDesc, zap.Error(err))

		return transfer, nil
	}

	transfer, err = t.transferStorage.UpdateTransferRequest(ctx, dto.Transfer{
		ID:              transfer.ID,
		Status:          constant.StatusSucceeded,
		ProviderTransID: req.Body.TransactionResult.TransactionID,
	})

	if err != nil {
		t.reverseTransaction(ctx, *transfer, err)
		return transfer, err
	}

	return transfer, nil
}
