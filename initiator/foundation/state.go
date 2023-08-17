package foundation

import (
	"context"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/state"

	"github.com/spf13/viper"
	"go.uber.org/zap"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type State struct {
	AuthDomains    state.AuthDomains
	Mpesa          state.MPesaConfig
	EnatbankConfig state.EnatBankConfig
}

func InitState(logger logit.Logger) State {

	authDomains := state.AuthDomains{
		Merchant: state.Domain{
			ID:   viper.GetString("service.authorization.domain.merchant"),
			Name: string(constant.Merchant),
		},
		System: state.Domain{
			ID:   viper.GetString("service.authorization.domain.system"),
			Name: string(constant.System),
		},
		User: state.Domain{
			ID:   viper.GetString("service.authorization.domain.user"),
			Name: string(constant.User),
		},
	}
	if err := authDomains.Validate(); err != nil {
		logger.Fatal(context.Background(), "invalid domain input",
			zap.Error(err),
		)
	}
	enatbankConfig := state.EnatBankConfig{
		MerchantCode:             viper.GetString("platforms.banks.enatbank.merchant_code"),
		ServiceCode:              viper.GetString("platforms.banks.enatbank.service_code"),
		SubscriptionPath:         viper.GetString("platforms.banks.enatbank.subscription_path"),
		BaseURL:                  viper.GetString("platforms.banks.enatbank.base_url"),
		ReturnURL:                viper.GetString("platforms.banks.enatbank.return_url"),
		TransactionAuthorization: viper.GetString("platforms.banks.enatbank.transaction_authorization"),
	}
	if err := enatbankConfig.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid enat bank configuration")
		logger.Fatal(context.Background(), "invalid enat bank configuration",
			zap.Error(err),
		)
	}
	MPesaConfig := state.MPesaConfig{
		Username:                  viper.GetString("platforms.banks.mpesa.username"),
		Password:                  viper.GetString("platforms.banks.mpesa.password"),
		BusinessShortCode:         viper.GetString("platforms.banks.mpesa.business_short_code"),
		Passkey:                   viper.GetString("platforms.banks.mpesa.pass_key"),
		OnlineCheckoutCallbackURL: viper.GetString("platforms.banks.mpesa.online_checkout_callback_url"),
		OnlineCheckoutInitiateURL: viper.GetString("platforms.banks.mpesa.online_checkout_initiate_url"),
	}

	if err := MPesaConfig.Validate(); err != nil {
		logger.Fatal(context.Background(), "missing configs", zap.Error(err))
	}
	return State{
		AuthDomains:    authDomains,
		Mpesa:          MPesaConfig,
		EnatbankConfig: enatbankConfig,
	}
}
