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
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		logger.Fatal(context.Background(), "invalid domain input",
			zap.Error(err),
		)
	}
	enatbankConfig := state.EnatBankConfig{
		MerchantCode:             viper.GetString("payments.enatbank.merchant_code"),
		SubscriptionPath:         viper.GetString("payments.enatbank.subscription_path"),
		BaseURL:                  viper.GetString("payments.enatbank.base_url"),
		TransactionAuthorization: viper.GetString("payments.enatbank.transaction_authorization"),
	}
	if err := enatbankConfig.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid enat bank configuration")
		logger.Fatal(context.Background(), "invalid enat bank configuration",
			zap.Error(err),
		)
	}
	return State{
		AuthDomains:    authDomains,
		EnatbankConfig: enatbankConfig,
	}
}
