package foundation

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform/logger"

	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type State struct {
	AuthDomains      state.AuthDomains
	AmharaBankConfig state.AmharaBankConfig
}

func InitState(logger logger.Logger) State {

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

	amharaBankConfig := state.AmharaBankConfig{
		BaseURL:                 viper.GetString("amhara_bank.baseurl"),
		AuthenticatePath:        viper.GetString("amhara_bank.authentication_path"),
		MakeTransactionPath:     viper.GetString("amhara_bank.make_transaction_path"),
		ValidateTransactionPath: viper.GetString("amhara_bank.validate_transaction_path"),
		UserName:                viper.GetString("amhara_bank.username"),
		Password:                viper.GetString("amhara_bank.password"),
	}

	if err := amharaBankConfig.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		logger.Fatal(context.Background(), "invalid amhara bank configuration input",
			zap.Error(err),
		)
	}

	return State{
		AuthDomains:      authDomains,
		AmharaBankConfig: amharaBankConfig,
	}
}
