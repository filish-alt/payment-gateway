package foundation

import (
	"context"
	"log"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/state"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type State struct {
	AuthDomains      state.AuthDomains
	AmharaBankConfig state.AmharaBankConfig
	Mpesa            state.MPesaConfig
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

	amharaBankConfig := state.AmharaBankConfig{
		BaseURL:                 viper.GetString("amhara_bank.baseurl"),
		AuthenticatePath:        viper.GetString("amhara_bank.authentication_path"),
		MakeTransactionPath:     viper.GetString("amhara_bank.make_transaction_path"),
		ValidateTransactionPath: viper.GetString("amhara_bank.validate_transaction_path"),
		UserName:                viper.GetString("amhara_bank.username"),
		Password:                viper.GetString("amhara_bank.password"),
	}

	if err := amharaBankConfig.Validate(); err != nil {
		logger.Fatal(context.Background(), "invalid amhara bank configuration input",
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
		log.Fatal(context.Background(), "missing configs", zap.Error(err))
	}
	return State{
		AuthDomains:      authDomains,
		Mpesa:            MPesaConfig,
		AmharaBankConfig: amharaBankConfig,
	}
}
