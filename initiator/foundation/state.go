package foundation

import (
	"context"
	"fmt"
	"log"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	bankintegration "paymentgateway/internal/constant/model/dto/bankIntegration"
	"paymentgateway/internal/constant/state"

	"github.com/spf13/viper"
	"go.uber.org/zap"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type State struct {
	AuthDomains    state.AuthDomains
	Mpesa          state.MPesaConfig
	TelebirrConfig bankintegration.TelebirrConfig
	HTTPConfig     state.HTTPTransport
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
		SubscriptionPath:         viper.GetString("platforms.banks.enatbank.subscription_path"),
		BaseURL:                  viper.GetString("platforms.banks.enatbank.base_url"),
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

	telebirrconfig := bankintegration.TelebirrConfig{
		Caller: bankintegration.Caller{
			CallerType:   viper.GetInt("payments.telebirr.ddm.caller.caller_type"),
			ThirdPartyID: viper.GetString("payments.telebirr.ddm.caller.third_party_id"),
			Password:     viper.GetString("payments.telebirr.ddm.caller.password"),
		},
		SPInitiator: bankintegration.SPInitiator{
			IdentifierType:    viper.GetInt("payments.telebirr.ddm.sp_initiator.identifier_type"),
			Identifier:        viper.GetString("payments.telebirr.ddm.sp_initiator.identifier"),
			SecurityCredentia: viper.GetString("payments.telebirr.ddm.sp_initiator.security_credential"), // Corrected field name
		},
		OpInitiator: bankintegration.OpInitiator{
			IdentifierType:    viper.GetInt("payments.telebirr.ddm.op_initiator.identifier_type"),
			Identifier:        viper.GetString("payments.telebirr.ddm.op_initiator.identifier"),
			SecurityCredentia: viper.GetString("payments.telebirr.ddm.op_initiator.security_credential"), // Corrected field name
			ShortCode:         viper.GetString("payments.telebirr.ddm.op_initiator.short_code"),          // Added line
		},
		Payee: bankintegration.Payee{
			IdentifierType:  viper.GetInt("payments.telebirr.ddm.create.payee.identifier_type"),
			IdentifierValue: viper.GetString("payments.telebirr.ddm.create.payee.identifier_value"),
		},
		DDMUrl: bankintegration.DDMUrl{
			DDMURL:             viper.GetString("payments.telebirr.ddm.url"),
			DDMHost:            viper.GetString("payments.telebirr.ddm.host"),
			CreateResultURL:    viper.GetString("payments.telebirr.ddm.create.result_url"),
			CancelResultURL:    viper.GetString("payments.telebirr.ddm.cancel.result_url"),
			QueryResultURL:     viper.GetString("payments.telebirr.ddm.query.result_url"),
			InitTransResultURL: viper.GetString("payments.telebirr.ddm.init_trans.result_url"),
		},
	}

	if err := bankintegration.ValidateTelebirrConfig(telebirrconfig); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		log.Fatal(context.Background(), "All fields are required", zap.Error(err))
		log.Fatal(context.Background(), fmt.Sprintf("Telebirr Config is mandatory: %v", err))
	}

	httpconfig := state.HTTPTransport{
		MaxIdleConnsPerHost: viper.GetInt("http.max_idle_conns_per_host"),
		MaxIdleConns:        viper.GetInt("http.max_idle_conns"),
		MaxConnsPerHost:     viper.GetInt("http.max_conns_per_host"),
	}
	if err := httpconfig.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All http fields are required")
		log.Fatal(context.Background(), "All http fields are required", zap.Error(err))
		log.Fatal(context.Background(), fmt.Sprintf("http Config is mandatory: %v", err))
	}

	return State{
		AuthDomains:    authDomains,
		Mpesa:          MPesaConfig,
		HTTPConfig:     httpconfig,
		TelebirrConfig: telebirrconfig,
		EnatbankConfig: enatbankConfig,
	}
}
