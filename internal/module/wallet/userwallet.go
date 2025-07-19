package wallet

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (w *wallet) Deposit(ctx context.Context, uID string,
	param dto.InitDeposit) (*dto.PaymentIntent, error) {
	pm, _, err := w.paymentMethodPersistence.GetAllPaymentMethods(ctx, pagewave.FilterParams{})
	if err != nil {
		return nil, err
	}

	if err := param.Validate(pm); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		w.logger.Error(ctx,
			"Invalid Input", zap.Error(err))

		return nil, err
	}
	user, err := w.userPersistence.GetUserByID(ctx, uID)
	if err != nil {
		return nil, err
	}
	currency, err := w.currencyPersistence.GetCurrenciesByID(ctx, param.CurrencyID)
	if err != nil {
		return nil, err
	}
	customer, err := p.customerPersistence.CreateCustomer(ctx, dto.Customer{})
	if err != nil {
		return nil, err
	}
	if param.ReturnURL == "" {
		param.ReturnURL = merchant.ReturnURL
	}

	hash, err := utils.GenerateHash(uuid.NewString()+time.Now().String()+utils.CapitalLetters, 8)
	if err != nil {
		return nil, err
	}

	config, err := p.config.GetConfig(ctx)
	if err != nil {
		return nil, err
	}

	wallet, err := p.getTargetWallet(ctx, merchant.ID, param.WalletID)
	if err != nil {
		return nil, err
	}

	if wallet.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("the selected wallet is not active")
		p.logger.Error(ctx,
			"the selected wallet is not active", zap.String("wallet status",
				string(wallet.Status)), zap.Error(err))

		return nil, err
	}

	if wallet.Type == constant.WalletTypeGig {
		pc := []uuid.UUID{}

		for _, p := range wallet.PaymentChannels {
			pc = append(pc, p.ID)
		}

		param.PaymentMethodList = pc
	}

	pay, err := p.paymentPersistence.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ThirdPartyPaymentID: param.ThirdPartyPaymentID,
		PaymentType:         constant.PaymentTypeOneTime,
		Status:              constant.StatusPending,
		Amount:              param.Amount,
		CallBackURL:         param.CallBackURL,
		ReturnURL:           param.ReturnURL,
		BranchID:            param.BranchID,
		MerchantID:          merchant.ID,
		Description:         param.Description,
		Extra:               param.Extra,
		BillRefNO:           hash,
		SplitBill:           param.SplitBill,
		CurrencyID:          param.CurrencyID,
		CustomerID:          customer.ID,
		ConfigVersion:       config.Version,
		PaymentMethodList:   param.PaymentMethodList,
		SplitPaymentRules:   param.SplitPaymentRules,
		WalletID:            wallet.ID,
	})
	if err != nil {
		return nil, err
	}

	pay.Customer = customer
	pay.Merchant = *merchant
	pay.Currency = *currency
	pay.Wallet = *wallet
	pay.TopayURL = fmt.Sprintf(p.topayURL, pay.ID.String())

	return pay, nil
}
