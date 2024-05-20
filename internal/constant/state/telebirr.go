package state

import (
	"paymentgateway/platform/utils"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

/*
*************************************************
config models for telebirr Subscription Management
*************************************************
*/
//nolint:all
type TLConfig struct {
	RecurringCut       int64              `json:"recurring_cut"`
	Caller             Caller             `json:"caller,omitempty"`
	SPInitiator        SPInitiator        `json:"sp_initiator,omitempty"`
	OpInitiator        OpInitiator        `json:"op_initiator,omitempty"`
	Payee              Payee              `json:"payee,omitempty"`
	DDMUrl             DDMUrl             `json:"ddm_url,omitempty"`
	B2CRequestTemplate B2CRequestTemplate `json:"b2c_request_template,omitempty"`
	TradeWeb           TradeWeb           `json:"trade_web"`
}

// Telebirr Config Validator
func (config TLConfig) Validate() error {
	// Validate each field in the nested structs
	errCaller := validation.ValidateStruct(&config.Caller,
		validation.Field(&config.Caller.CallerType, validation.Required.Error("Caller type is required")),
		validation.Field(&config.Caller.Password, validation.Required.Error("Caller password is required")),
		validation.Field(&config.Caller.ThirdPartyID, validation.Required.Error("caller thirdpartyID is required")),
	)
	errSPInitiator := validation.ValidateStruct(&config.SPInitiator,
		validation.Field(&config.SPInitiator.Identifier, validation.Required.Error("sp_initiator indentfier is required")),
		validation.Field(&config.SPInitiator.IdentifierType,
			validation.Required.Error("sp_initiator identifiertype is required")),
		validation.Field(&config.SPInitiator.SecurityCredential,
			validation.Required.Error("sp_initiator security credential is required")),
	)

	errOpInitiator := validation.ValidateStruct(&config.OpInitiator,
		validation.Field(&config.OpInitiator.Identifier, validation.Required.Error("op_initiator is required")),
		validation.Field(&config.OpInitiator.IdentifierType, validation.Required.Error("op_initiator identifiertype is")),
		validation.Field(&config.OpInitiator.SecurityCredential,
			validation.Required.Error("op_initiator securitycredential is required")),
		validation.Field(&config.OpInitiator.ShortCode, validation.Required.Error("op_initiator shortcode is required")),
	)

	errPayee := validation.ValidateStruct(&config.Payee,
		validation.Field(&config.Payee.PayeeName, validation.Required.Error("payee-name is required")),
		validation.Field(&config.Payee.IdentifierType, validation.Required.Error("payee is required")),
		validation.Field(&config.Payee.IdentifierValue, validation.Required.Error("payee value is required")),
	)

	errDDMUrl := validation.ValidateStruct(&config.DDMUrl,
		validation.Field(&config.DDMUrl.CancelResultURL, validation.Required.Error("CancelresultURL is required")),
		validation.Field(&config.DDMUrl.CreateResultURL, validation.Required.Error("createresultURL is required")),
		validation.Field(&config.DDMUrl.DDMHost, validation.Required.Error("telebirr DDM host is required")),
		validation.Field(&config.DDMUrl.DDMURL, validation.Required.Error("telebirr DDM URL is required")),
		validation.Field(&config.DDMUrl.InitTransResultURL,
			validation.Required.Error("telebirr DDM inittransresultURL is required")),
		validation.Field(&config.DDMUrl.QueryResultURL, validation.Required.Error("telebirr DDM queryresultURL is required")),
		validation.Field(&config.DDMUrl.B2CResultURL, validation.Required.Error("b2cResultURL is required")),
	)

	b2cRequestTemplate := validation.ValidateStruct(&config.B2CRequestTemplate,
		validation.Field(&config.B2CRequestTemplate.Password, validation.Required.Error("b2c password is required")),
		validation.Field(&config.B2CRequestTemplate.Identifier, validation.Required.Error("b2c identifier is required")),
		validation.Field(&config.B2CRequestTemplate.IdentifierType,
			validation.Required.Error("b2c identifier type is required")),
		validation.Field(&config.B2CRequestTemplate.SecurityCredential,
			validation.Required.Error("b2c security credential is required")),
		validation.Field(&config.B2CRequestTemplate.ShortCode, validation.Required.Error("b2c shortcode is required")),
	)
	errTradeweb := validation.ValidateStruct(&config.TradeWeb,
		validation.Field(&config.TradeWeb.AppID,
			validation.Required.Error("tradeWeb appID is required")),
		validation.Field(&config.TradeWeb.AppKey,
			validation.Required.Error("tradeWeb appKey is required")),
		validation.Field(&config.TradeWeb.ShortCode,
			validation.Required.Error("tradeWeb shortcode is required")),
		validation.Field(&config.TradeWeb.PublicKey,
			validation.Required.Error("tradeWeb publicKey is required"),
			validation.By(func(value interface{}) error {
				_, err := utils.PublicKey(value.(string))
				if err != nil {
					return err
				}
				return nil
			})),
		validation.Field(&config.TradeWeb.BaseURL,
			validation.Required.Error("tradeWeb BaseURL is required")),
		validation.Field(&config.TradeWeb.ToTradeWebPay,
			validation.Required.Error("tradeWeb toTradeWebPay is required")),
		validation.Field(&config.TradeWeb.ToTradeWebPay,
			validation.Required.Error("tradeWeb toTradeWebPay is required")),
		validation.Field(&config.TradeWeb.ToTradeResultURL,
			validation.Required.Error("tradeWeb toTradeResultURL is required")),
		validation.Field(&config.TradeWeb.MerchantName,
			validation.Required.Error("tradeWeb MerchantName is required")),
		validation.Field(&config.TradeWeb.WebTimeOut,
			validation.Required.Error("tradeWeb WebTimeOut is required")),
	)

	// Combine all validation errors into one
	return validation.Errors{
		"caller":             errCaller,
		"spinitiator":        errSPInitiator,
		"opinitiator":        errOpInitiator,
		"payee":              errPayee,
		"ddmUrl":             errDDMUrl,
		"b2cRequestTemplate": b2cRequestTemplate,
		"tradeweb":           errTradeweb,
	}.Filter()
}

type Caller struct {
	CallerType   int    `mapstructure:"caller_type" json:"caller_type"`
	ThirdPartyID string `mapstructure:"third_party_id" json:"third_party_id"`
	Password     string `mapstructure:"password" json:"password"`
}

type SPInitiator struct {
	IdentifierType     int    `mapstructure:"identifier_type" json:"identifier_type"`
	Identifier         string `mapstructure:"identifier" json:"identifier"`
	SecurityCredential string `mapstructure:"security_credential" json:"security_credential"`
}

type OpInitiator struct {
	IdentifierType     int    `mapstructure:"identifier_type" json:"identifier_type"`
	Identifier         string `mapstructure:"identifier" json:"identifier"`
	SecurityCredential string `mapstructure:"security_credential" json:"security_credential"`
	ShortCode          string `mapstructure:"short_code" json:"short_code"`
}

type Payee struct {
	PayeeName       string `json:"payee_name"`
	IdentifierType  int    `mapstructure:"identifier_type" json:"identifier_type"`
	IdentifierValue string `mapstructure:"identifier_value" json:"identifier_value"`
}

//nolint:all
type DDMUrl struct {
	InitTransResultURL string `mapstructure:"result_url" json:"result_url"`
	QueryResultURL     string `mapstructure:"result_url" json:"query_url"`
	CancelResultURL    string `mapstructure:"result_url" json:"cancel_url"`
	CreateResultURL    string `mapstructure:"result_url" json:"create_url"`
	B2CResultURL       string `json:"b2c_result_url"`
	DDMURL             string `mapstructure:"url" json:"url"`
	DDMHost            string `mapstructure:"host" json:"host"`
}

//nolint:all
type B2CRequestTemplate struct {
	Password           string `json:"pasword"`
	IdentifierType     int    `json:"identifier_type"`
	Identifier         string `json:"identifier"`
	SecurityCredential string `json:"security_credential"`
	ShortCode          string `json:"short_code"`
}

type TradeWeb struct {
	ShortCode        string `json:"short_code"`
	AppKey           string `json:"app_key"`
	AppID            string `json:"app_id"`
	PublicKey        string `json:"public_key"`
	BaseURL          string `json:"base_url"`
	ToTradeWebPay    string `json:"to_trade_web_pay"`
	ToTradeMobilepay string `json:"to_trade_mobilepay"`
	ToTradeResultURL string `json:"to_trade_result_url"`
	WebTimeOut       string `json:"web_time_out"`
	MerchantName     string `json:"merchant_name"`
}
