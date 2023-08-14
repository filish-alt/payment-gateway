package foundation

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/state"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type State struct {
	AuthDomains state.AuthDomains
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

	return State{
		AuthDomains: authDomains,
	}
}
