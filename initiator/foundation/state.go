package foundation

import (
	"context"

	"log"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/state"

	"paymentgateway/platform/asset"
	"time"

	"dev.azure.com/2f-capital/testproject/merchantportalclient.git"
	"github.com/spf13/viper"
	"go.uber.org/zap"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type State struct {
	AuthDomains            state.AuthDomains
	Mpesa                  state.MPesaConfig
	TelebirrConfig         state.TLConfig
	HTTPConfig             state.HTTPTransport
	EnatbankConfig         state.EnatBankConfig
	AmharaBankConfig       state.AmharaBankConfig
	ZemenBankConfig        state.Zemen
	TokenConfig            state.TokenKey
	AccountingParams       state.AccountingParams
	Zemen                  state.Zemen
	SSOConfig              state.SSOConfig
	OpaConfig              state.OpaConfigs
	UploadParams           state.UploadParams
	EtSwitch               state.EtSwitchConfig
	RedisConfig            state.RedisConfig
	AirtimeConfig          state.AirtimeConfig
	SMSCred                state.SMSCred
	SMSMessage             state.SMSMessage
	Cbemobile              state.Cbemobile
	CallBackConfig         state.CallBackConfig
	QRCode                 state.QRCodeConfig
	ActivityLog            state.ActivityLogConfig
	PartnerMerchantConfigs state.PartnerMerchantConfigs
	AuthConfig             state.AuthConfig
	AwashConfig            state.AwashConfig
	BiometricConfig        state.BiometricConfig
}

func InitState(logger logit.Logger, privateKeyPath string) State {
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
			Name: string(constant.User),
			ID:   viper.GetString("service.authorization.domain.user"),
		},
		CheckOut: state.Domain{
			Name: string(constant.CheckOut),
		},
		Internal: state.Domain{
			Name: string(constant.Internal),
		},
		Provider: state.Domain{
			Name: string(constant.Provider),
		},
	}
	if err := authDomains.Validate(); err != nil {
		logger.Fatal(context.Background(), "invalid domain input",
			zap.Error(err),
		)
	}

	enatbankConfig := state.EnatBankConfig{
		PaymentRequestURL:          viper.GetString("platforms.banks.enatbank.payment_request_url"),
		CashoutAuthorization:       viper.GetString("platforms.banks.enatbank.cash_out_authorization"),
		SignKey:                    viper.GetString("platforms.banks.enatbank.sign_key"),
		MerchantCode:               viper.GetString("platforms.banks.enatbank.merchant_code"),
		ServiceCode:                viper.GetString("platforms.banks.enatbank.service_code"),
		SubscriptionPath:           viper.GetString("platforms.banks.enatbank.subscription_path"),
		BaseURL:                    viper.GetString("platforms.banks.enatbank.base_url"),
		ReturnURL:                  viper.GetString("platforms.banks.enatbank.return_url"),
		TransactionAuthorization:   viper.GetString("platforms.banks.enatbank.transaction_authorization"),
		CallBackNotificationHour:   viper.GetInt("platforms.banks.enatbank.call_back_notification_hour"),
		CallBackNotificationMinute: viper.GetInt("platforms.banks.enatbank.call_back_notification_minute"),
		CancellationPath:           viper.GetString("platforms.banks.enatbank.cancellation_path"),
		WebPath:                    viper.GetString("platforms.banks.enatbank.web_payment_path"),
		FacilitationFee:            viper.GetString("platforms.banks.enatbank.facilitation_fee"),
		SourceAccount:              viper.GetString("platforms.banks.enatbank.source_account"),
		RecurringCut:               viper.GetInt64("platforms.banks.enatbank.recurring_cut"),
	}
	if err := enatbankConfig.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid enat bank configuration")
		logger.Fatal(context.Background(), "invalid enat bank configuration",
			zap.Error(err),
		)
	}

	amharaBankConfig := state.AmharaBankConfig{
		BaseURL:                 viper.GetString("platforms.banks.amhara_bank.baseurl"),
		AuthenticatePath:        viper.GetString("platforms.banks.amhara_bank.authentication_path"),
		MakeTransactionPath:     viper.GetString("platforms.banks.amhara_bank.make_transaction_path"),
		ValidateTransactionPath: viper.GetString("platforms.banks.amhara_bank.validate_transaction_path"),
		UserName:                viper.GetString("platforms.banks.amhara_bank.username"),
		Password:                viper.GetString("platforms.banks.amhara_bank.password"),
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
		TransactionType:           viper.GetString("platforms.banks.mpesa.transaction_type"),
	}

	if err := MPesaConfig.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid mpesa configuration")
		logger.Fatal(context.Background(), "missing configs", zap.Error(err))
	}

	telebirrconfig := state.TLConfig{
		RecurringCut: viper.GetInt64("platforms.banks.telebirr.recurring_cut"),
		Caller: state.Caller{
			CallerType:   viper.GetInt("platforms.banks.telebirr.ddm.caller.caller_type"),
			ThirdPartyID: viper.GetString("platforms.banks.telebirr.ddm.caller.third_party_id"),
			Password:     viper.GetString("platforms.banks.telebirr.ddm.caller.password"),
		},
		SPInitiator: state.SPInitiator{
			IdentifierType:     viper.GetInt("platforms.banks.telebirr.ddm.sp_initiator.identifier_type"),
			Identifier:         viper.GetString("platforms.banks.telebirr.ddm.sp_initiator.identifier"),
			SecurityCredential: viper.GetString("platforms.banks.telebirr.ddm.sp_initiator.security_credential"),
		},
		OpInitiator: state.OpInitiator{
			IdentifierType:     viper.GetInt("platforms.banks.telebirr.ddm.op_initiator.identifier_type"),
			Identifier:         viper.GetString("platforms.banks.telebirr.ddm.op_initiator.identifier"),
			SecurityCredential: viper.GetString("platforms.banks.telebirr.ddm.op_initiator.security_credential"),
			ShortCode:          viper.GetString("platforms.banks.telebirr.ddm.op_initiator.short_code"), // Added line
		},
		Payee: state.Payee{
			PayeeName:       viper.GetString("platforms.banks.telebirr.ddm.create.payee.payee_name"),
			IdentifierType:  viper.GetInt("platforms.banks.telebirr.ddm.create.payee.identifier_type"),
			IdentifierValue: viper.GetString("platforms.banks.telebirr.ddm.create.payee.identifier_value"),
		},
		DDMUrl: state.DDMUrl{
			DDMURL:             viper.GetString("platforms.banks.telebirr.ddm.url"),
			DDMHost:            viper.GetString("platforms.banks.telebirr.ddm.host"),
			CreateResultURL:    viper.GetString("platforms.banks.telebirr.ddm.create.result_url"),
			CancelResultURL:    viper.GetString("platforms.banks.telebirr.ddm.cancel.result_url"),
			QueryResultURL:     viper.GetString("platforms.banks.telebirr.ddm.query.result_url"),
			InitTransResultURL: viper.GetString("platforms.banks.telebirr.ddm.init_trans.result_url"),
			B2CResultURL:       viper.GetString("platforms.banks.telebirr.ddm.b2cRequest.result_url"),
		},
		B2CRequestTemplate: state.B2CRequestTemplate{
			Password:           viper.GetString("platforms.banks.telebirr.ddm.b2cRequest.password"),
			ShortCode:          viper.GetString("platforms.banks.telebirr.ddm.b2cRequest.short_code"),
			IdentifierType:     viper.GetInt("platforms.banks.telebirr.ddm.b2cRequest.identifier_type"),
			Identifier:         viper.GetString("platforms.banks.telebirr.ddm.b2cRequest.identifier"),
			SecurityCredential: viper.GetString("platforms.banks.telebirr.ddm.b2cRequest.security_credential"),
		},
		C2BWebCheckOut: state.C2BWebCheckOut{
			BaseURL:        viper.GetString("platforms.banks.telebirr.web.base_url"),
			FabricAppID:    viper.GetString("platforms.banks.telebirr.web.fabric_app_id"),
			AppSecret:      viper.GetString("platforms.banks.telebirr.web.app_secret"),
			MerchantCode:   viper.GetString("platforms.banks.telebirr.web.merchant_code"),
			MerchantAppID:  viper.GetString("platforms.banks.telebirr.web.merchant_app_id"),
			WebBaseURL:     viper.GetString("platforms.banks.telebirr.web.web_base_url"),
			PrivateKey:     privateKeyPath,
			TradeType:      viper.GetString("platforms.banks.telebirr.web.trade_type"),
			TimeoutExpress: viper.GetString("platforms.banks.telebirr.web.timeout_express"),
			NotifyURL:      viper.GetString("platforms.banks.telebirr.web.notify_url"),
		},
		USSD: state.USSD{
			ThirdPartyID:       viper.GetString("platforms.banks.telebirr.ussd.third_party_id"),
			Password:           viper.GetString("platforms.banks.telebirr.ussd.password"),
			Initiator:          viper.GetString("platforms.banks.telebirr.ussd.initiator"),
			SecurityCredential: viper.GetString("platforms.banks.telebirr.ussd.security_credential"),
			ShortCode:          viper.GetString("platforms.banks.telebirr.ussd.short_code"),
			ResultURL:          viper.GetString("platforms.banks.telebirr.ussd.result_url"),
			ServiceCode:        viper.GetString("platforms.banks.telebirr.ussd.service_code"),
			BaseURL:            viper.GetString("platforms.banks.telebirr.ussd.base_url"),
			KeyOwner:           viper.GetString("platforms.banks.telebirr.ussd.key_owner"),
			CallerType:         viper.GetString("platforms.banks.telebirr.ussd.caller_type"),
		},
	}

	if err := telebirrconfig.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid telebirr configuration")
		log.Fatal(context.Background(), "all fields are required", zap.Error(err))
	}

	zemen := state.Zemen{
		Biller: state.Biller{
			Username: viper.GetString("platforms.banks.zemen.biller.username"),
			Password: viper.GetString("platforms.banks.zemen.biller.password"),
			Secret:   viper.GetString("platforms.banks.zemen.biller.secret"),
		},
		ID:      viper.GetString("platforms.banks.zemen.id"),
		BaseURL: viper.GetString("platforms.banks.zemen.base_url"),
		ValidateCustomerPath: viper.GetString(
			"platforms.banks.zemen.validate_customer_path",
		),
		RequestPaymentPath: viper.GetString(
			"platforms.banks.zemen.request_payment_path",
		),
	}

	if err := zemen.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid zemen configuration")
		log.Fatal(context.Background(), "all zemenconfigs are required", zap.Error(err))
	}

	httpconfig := state.HTTPTransport{
		MaxIdleConnsPerHost: viper.GetInt("http.max_idle_conns_per_host"),
		MaxIdleConns:        viper.GetInt("http.max_idle_conns"),
		MaxConnsPerHost:     viper.GetInt("http.max_conns_per_host"),
		Timeout:             viper.GetDuration("http.timeout"),
	}
	if err := httpconfig.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid http configuration")
		log.Fatal(context.Background(), "all http fields are required", zap.Error(err))
	}

	tokenConfig := state.TokenKey{
		SymmetricKey: viper.GetString("security_credential.symmetric_key"),
		Issuer:       viper.GetString("security_credential.issuer"),
		Footer:       viper.GetString("security_credential.footer"),
		KeyLength:    viper.GetInt("security_credential.key_length"),
		ExpireAt: time.Minute * time.Duration(
			viper.GetInt64("security_credential.expire_at")),
	}
	if err := tokenConfig.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid token config configuration")
		log.Fatal(context.Background(), "all tokenKey fields are required", zap.Error(err))
	}

	coa := state.AccountingParams{
		VatAccount:             viper.GetString("service.accounting.chart_of_account.vat_account"),
		TelebirrCashInAccount:  viper.GetString("service.accounting.chart_of_account.bank.telebirr_account.in"),
		TelebirrCashOutAccount: viper.GetString("service.accounting.chart_of_account.bank.telebirr_account.out"),
		AirtimeCashInAccount:   viper.GetString("service.accounting.chart_of_account.bank.airtime_account.in"),
		AirtimeCashOutAccount:  viper.GetString("service.accounting.chart_of_account.bank.airtime_account.out"),
		EnatBankCashInAccount:  viper.GetString("service.accounting.chart_of_account.bank.enat_bank_account.in"),
		ReceivableAccount: viper.GetString(
			"service.accounting.chart_of_account.receivable_account",
		),
		EnatBankCashOutAccount: viper.GetString(
			"service.accounting.chart_of_account.bank.enat_bank_account.out",
		),
		CBEBirrCashInAccount:   viper.GetString("service.accounting.chart_of_account.bank.cbe_account.cbe_birr_cash_in"),
		CBEMobileCashInAccount: viper.GetString("service.accounting.chart_of_account.bank.cbe_account.cbe_mobile_cash_in"),
		MpesaCashInAccount:     viper.GetString("service.accounting.chart_of_account.bank.mpesa_account.in"),
		AwashCashInAccount:     viper.GetString("service.accounting.chart_of_account.bank.awash_account.in"),
		MerchantsAccountParentID: viper.GetString(
			"service.accounting.chart_of_account.merchant_account",
		),
		RetainedBalance: viper.GetString(
			"service.accounting.chart_of_account.retained_earnings_account",
		),
		OperationalCost: viper.GetString(
			"service.accounting.chart_of_account.operational_cost_account",
		),
		Gift: viper.GetString(
			"service.accounting.chart_of_account.gift_account",
		),
		Reimbursement: viper.GetString(
			"service.accounting.chart_of_account.reimbursement_account",
		),

		ServiceCharge: viper.GetString(
			"service.accounting.chart_of_account.service_charge_account",
		),
		AmharaBankCashInAccount: viper.GetString(
			"service.accounting.chart_of_account.bank.amhara_bank_account.in",
		),
		ZemenBankCashInAccount: viper.GetString(
			"service.accounting.chart_of_account.bank.zemen_bank_account.in",
		),
		EtSwitchCashInAccount: viper.GetString(
			"service.accounting.chart_of_account.bank.etswitch_account.in",
		),

		ServiceChargeCustom: viper.GetString(
			"service.accounting.chart_of_account.service_charge_account_custom",
		),
		UserWalletParentAccount: viper.GetString(
			"service.accounting.chart_of_account.user_wallet_parent_account",
		),
		UserPgReceivableAccount: viper.GetString(
			"service.accounting.chart_of_account.user_pg_receivable_account",
		),
	}
	if err := coa.Validate(); err != nil {
		logger.Fatal(context.Background(), "missing some account values",
			zap.Error(err),
		)
	}

	SSOConfig := state.SSOConfig{
		AccessToken:     viper.GetString("service.sso.access_token_url"),
		UserInfoURL:     viper.GetString("service.sso.user_info_url"),
		ClientID:        viper.GetString("service.sso.client_id"),
		ClientSecret:    viper.GetString("service.sso.client_secret"),
		RsID:            viper.GetString("service.sso.rs_id"),
		RsSecret:        viper.GetString("service.sso.rs_secret"),
		UserByPhoneURL:  viper.GetString("service.sso.data_urls.user_by_phone_url"),
		UserByIDURL:     viper.GetString("service.sso.data_urls.user_by_id_url"),
		UsersByPhoneURL: viper.GetString("service.sso.data_urls.users_by_phone_url"),
		UsersByIDURL:    viper.GetString("service.sso.data_urls.users_by_id_url"),
	}
	if err := SSOConfig.Validate(); err != nil {
		logger.Fatal(context.Background(), "missing some sso values",
			zap.Error(err),
		)
	}

	opa := state.OpaConfigs{
		ServiceID: viper.GetString("service.authorization.service_id"),
		Password:  viper.GetString("service.authorization.password"),
		Host:      viper.GetString("service.authorization.host"),
		Admin:     viper.GetString("service.authorization.admin"),
	}
	if err := opa.Validate(); err != nil {
		logger.Fatal(context.Background(), "missing some opa configs",
			zap.Error(err),
		)
	}

	assets := GetMapSlice("assets")
	fileTypes := make([]state.FileType, 0, len(assets))

	for _, v := range assets {
		var fileType state.FileType

		fileType.SetValues(v)
		fileTypes = append(fileTypes, fileType)
	}

	etswitchConfig := state.EtSwitchConfig{
		UserName:               viper.GetString("platforms.banks.etswitch.user_name"),
		Password:               viper.GetString("platforms.banks.etswitch.password"),
		BaseURL:                viper.GetString("platforms.banks.etswitch.base_url"),
		RegisterOrderPath:      viper.GetString("platforms.banks.etswitch.register_order_path"),
		GetOrderStatusPath:     viper.GetString("platforms.banks.etswitch.get_order_status_path"),
		RecurrenceType:         viper.GetString("platforms.banks.etswitch.recurrence_type"),
		RecurringRequestPath:   viper.GetString("platforms.banks.etswitch.recurring_request_path"),
		UpdateRecurringPath:    viper.GetString("platforms.banks.etswitch.update_recurring_path"),
		GetRecurringReportPath: viper.GetString("platforms.banks.etswitch.get_recurrent_report_path"),
		RecurringCut:           viper.GetInt64("platforms.banks.etswitch.recurring_cut"),
		ReturnURL:              viper.GetString("platforms.checkout_base_url") + viper.GetString("platforms.return_url"),
	}
	if err := etswitchConfig.Validate(); err != nil {
		logger.Fatal(context.Background(), "missing some etswitch configs",
			zap.Error(err),
		)
	}

	redisConfig := state.RedisConfig{
		RedisURL: viper.GetString("redis.redis_url"),
	}
	if err := redisConfig.Validate(); err != nil {
		logger.Fatal(context.Background(), "missing some redis configs",
			zap.Error(err),
		)
	}

	airtimeconf := state.AirtimeConfig{
		SpID:         viper.GetString("platforms.airtime.sp_id"),
		SpPassword:   viper.GetString("platforms.airtime.sp_password"),
		ChargeCode:   viper.GetString("platforms.airtime.charge_code"),
		SDPChargeURL: viper.GetString("platforms.airtime.sdp_charge_url"),
		RecurringCut: viper.GetInt64("platforms.airtime.recurring_cut"),
	}
	if err := airtimeconf.Validate(); err != nil {
		logger.Fatal(context.Background(), "missing some airtime configs",
			zap.Error(err),
		)
	}

	smsCred := state.SMSCred{
		Token: viper.GetString("platforms.sms.token"),
		URL:   viper.GetString("platforms.sms.url"),
	}

	smsMessage := state.SMSMessage{
		Message:     viper.GetString("platforms.message"),
		UserURL:     viper.GetString("platforms.inivitation_url_user"),
		MerchantURL: viper.GetString("platforms.inivitation_url_merchant"),
	}

	if err := smsMessage.Validate(); err != nil {
		logger.Fatal(context.Background(), "missing some sms message configs",
			zap.Error(err),
		)
	}

	cbemobile := state.Cbemobile{
		ExpireAt: time.Second * time.Duration(viper.GetInt64(
			"platforms.biller.cbe_mobile.expire_time")),
	}
	if err := cbemobile.Validate(); err != nil {
		logger.Fatal(context.Background(), "missing some cbemobile configs",
			zap.Error(err),
		)
	}

	if err := smsCred.Validate(); err != nil {
		logger.Fatal(context.Background(), "missing some sms configs",
			zap.Error(err),
		)
	}

	callBackConfig := state.CallBackConfig{
		MaxDelay:     time.Second * time.Duration(viper.GetInt64("callback.max_delay")),
		BaseDelay:    time.Second * time.Duration(viper.GetInt64("callback.base_delay")),
		TriggerLimit: viper.GetInt64("callback.trigger_limit"),
	}
	if err := callBackConfig.Validate(); err != nil {
		logger.Fatal(context.Background(), "missing some callback configs",
			zap.Error(err),
		)
	}

	qrCodeConfig := state.QRCodeConfig{
		Secret:          viper.GetString("qr_code.secret"),
		Logo:            viper.GetString("qr_code.logo"),
		ProcessURL:      viper.GetString("qr_code.process_url"),
		PaymentURL:      viper.GetString("qr_code.payment_url"),
		TokenExpireTime: viper.GetDuration("qr_code.token_expire_time"),
	}
	if err := qrCodeConfig.Validate(); err != nil {
		logger.Fatal(context.Background(), "missing some qr code configs",
			zap.Error(err),
		)
	}

	partnerMerchantConfigs := state.PartnerMerchantConfigs{
		MessageTemplate:    viper.GetString("partner_merchant.message_template"),
		AdminInvitationURL: viper.GetString("partner_merchant.admin_invitation_url"),
	}
	if err := partnerMerchantConfigs.Validate(); err != nil {
		logger.Fatal(context.Background(), "missing some partner merchant configs",
			zap.Error(err),
		)
	}

	authConfig := state.AuthConfig{
		LoginLockDuration:        viper.GetDuration("auth_config.login_lock_duration"),
		TrackedPins:              viper.GetInt32("auth_config.tracked_pins"),
		SessionTimeout:           viper.GetDuration("auth_config.session_timeout"),
		MaxLoginAttempts:         viper.GetInt32("auth_config.max_login_attempts"),
		EnableSessionExtension:   viper.GetBool("auth_config.enable_session_extension"),
		EnforceUniqueSession:     viper.GetBool("auth_config.enforce_unique_session"),
		EnforceClientConsistency: viper.GetBool("auth_config.enforce_client_consistency"),
		PinOtpDuration:           viper.GetDuration("auth_config.pin_otp_duration"),
		IdleTimeout:              viper.GetDuration("auth_config.idle_timeout"),
		RequirePinAfterIdle:      viper.GetBool("auth_config.require_pin_after_idle"),
	}
	if err := authConfig.Validate(); err != nil {
		logger.Fatal(context.Background(), "missing some auth configs",
			zap.Error(err),
		)
	}

	merchantportalclient.API_URL = viper.GetString("merchant_portal.merchant_portal_url")
	merchantportalclient.KEY = viper.GetString("merchant_portal.secret_key")
	merchantportalclient.BranchID = viper.GetString("merchant_portal.branch_id")
	merchantportalclient.ProductID = viper.GetString("merchant_portal.product_id")

	awashConfig := state.AwashConfig{
		PaymentInitiateURL: viper.GetString("platforms.banks.awash.payment_initiate_url"),
		PaymentStatusURL:   viper.GetString("platforms.banks.awash.payment_status_url"),
		MerchantCode:       viper.GetString("platforms.banks.awash.merchant_code"),
		MerchantTill:       viper.GetString("platforms.banks.awash.merchant_till"),
		Password:           viper.GetString("platforms.banks.awash.password"),
		TimeoutSeconds:     viper.GetInt("platforms.banks.awash.timeout_seconds"),
		CallbackURL:        viper.GetString("platforms.banks.awash.callback_url"),
	}
	if err := awashConfig.Validate(); err != nil {
		logger.Fatal(context.Background(), "missing some awash configs",
			zap.Error(err),
		)
	}

	biometricConfig := state.BiometricConfig{
		RPID:             viper.GetString("biometric_config.rp_id"),
		RPDisplayName:    viper.GetString("biometric_config.rp_display_name"),
		RPOrigins:        viper.GetStringSlice("biometric_config.rp_origins"),
		ChallengeTimeout: viper.GetDuration("biometric_config.challenge_timeout"),
	}
	if err := biometricConfig.Validate(); err != nil {
		logger.Fatal(context.Background(), "missing some biometric configs",
			zap.Error(err),
		)
	}

	return State{
		AuthDomains:      authDomains,
		Mpesa:            MPesaConfig,
		HTTPConfig:       httpconfig,
		TelebirrConfig:   telebirrconfig,
		EnatbankConfig:   enatbankConfig,
		TokenConfig:      tokenConfig,
		AccountingParams: coa,
		Zemen:            zemen,
		SSOConfig:        SSOConfig,
		AmharaBankConfig: amharaBankConfig,
		OpaConfig:        opa,
		UploadParams: asset.SetParams(logger, state.UploadParams{
			FileTypes: fileTypes,
		}),
		EtSwitch:        etswitchConfig,
		ZemenBankConfig: zemen,
		RedisConfig:     redisConfig,
		AirtimeConfig:   airtimeconf,
		SMSCred:         smsCred,
		SMSMessage:      smsMessage,
		Cbemobile:       cbemobile,
		CallBackConfig:  callBackConfig,
		QRCode:          qrCodeConfig,
		ActivityLog: state.ActivityLogConfig{
			ConfidentialFields:  viper.GetStringSlice("activity_log.confidential_fields"),
			SkipPaths:           viper.GetStringSlice("activity_log.skip_paths"),
			SkipRegexPaths:      viper.GetStringSlice("activity_log.skip_regex_paths"),
			SkipMethods:         viper.GetStringSlice("activity_log.skip_methods"),
			AsyncSave:           viper.GetBool("activity_log.async_save"),
			MaxRequestBodySize:  viper.GetInt64("activity_log.max_request_body_size"),
			MaxResponseBodySize: viper.GetInt64("activity_log.max_response_body_size"),
		},
		PartnerMerchantConfigs: partnerMerchantConfigs,
		AuthConfig:             authConfig,
		AwashConfig:            awashConfig,
		BiometricConfig:        biometricConfig,
	}
}

func GetMapSlice(path string) []map[string]any {
	value := viper.Get(path)

	mapInterfaceSlice, ok := value.([]any)
	if !ok {
		return nil
	}

	var mapStringAny []map[string]any

	for _, v := range mapInterfaceSlice {
		v, ok := v.(map[string]any)
		if ok {
			mapStringAny = append(mapStringAny, v)
		}
	}

	return mapStringAny
}
