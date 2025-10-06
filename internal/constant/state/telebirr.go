package state

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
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
	C2BWebCheckOut     C2BWebCheckOut     `json:"c2b_web_checkout"`
	USSD               USSD               `json:"ussd_push,omitempty"`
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

	errC2bWebCheckout := validation.ValidateStruct(&config.C2BWebCheckOut,
		validation.Field(&config.C2BWebCheckOut.BaseURL, validation.Required.Error("base url is required")),
		validation.Field(&config.C2BWebCheckOut.FabricAppID, validation.Required.Error("fabric app id is required")),
		validation.Field(&config.C2BWebCheckOut.AppSecret, validation.Required.Error("app secret is required")),
		validation.Field(&config.C2BWebCheckOut.MerchantAppID, validation.Required.Error("merchant app id is required")),
		validation.Field(&config.C2BWebCheckOut.MerchantCode, validation.Required.Error("merchant code is required")),
		validation.Field(&config.C2BWebCheckOut.WebBaseURL, validation.Required.Error("web base url is required")),
		validation.Field(&config.C2BWebCheckOut.PrivateKey, validation.Required.Error("private key is required")),
		validation.Field(&config.C2BWebCheckOut.TradeType, validation.Required.Error("trade type is required")),
		validation.Field(&config.C2BWebCheckOut.TimeoutExpress, validation.Required.Error("timeout express is required")),
		validation.Field(&config.C2BWebCheckOut.NotifyURL, validation.Required.Error("notify url is required")),
	)

	// Combine all validation errors into one
	return validation.Errors{
		"caller":             errCaller,
		"spinitiator":        errSPInitiator,
		"opinitiator":        errOpInitiator,
		"payee":              errPayee,
		"ddmUrl":             errDDMUrl,
		"b2cRequestTemplate": b2cRequestTemplate,
		"c2bwebcheckout":     errC2bWebCheckout,
		"ussd":               config.USSD.Validate(),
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

type C2BWebCheckOut struct {
	BaseURL        string `json:"baseUrl"`        //nolint:tagliatelle
	FabricAppID    string `json:"fabricAppId"`    //nolint:tagliatelle
	AppSecret      string `json:"appSecret"`      //nolint:tagliatelle
	MerchantAppID  string `json:"merchantAppId"`  //nolint:tagliatelle
	MerchantCode   string `json:"merchantCode"`   //nolint:tagliatelle
	WebBaseURL     string `json:"webBaseUrl"`     //nolint:tagliatelle
	PrivateKey     string `json:"privateKey"`     //nolint:tagliatelle
	TradeType      string `json:"tradeType"`      //nolint:tagliatelle
	TimeoutExpress string `json:"timeoutExpress"` //nolint:tagliatelle
	NotifyURL      string `json:"NotifyURL"`      //nolint:tagliatelle
}

/*
*************************************************
Configuration models for USSD Push Integration (Telebirr)
*************************************************
*/

// USSDPushConfig represents the configuration for USSD Push integration with Telebirr
type USSD struct {
	ThirdPartyID       string `json:"third_party_id"`      // SP identification in Telebirr system
	Password           string `json:"password"`            // Encrypted password for authentication
	Initiator          string `json:"initiator"`           // SP operator identifier
	SecurityCredential string `json:"security_credential"` // Encrypted security credential
	ShortCode          string `json:"short_code"`          // SP short code
	ResultURL          string `json:"result_url"`          // Callback URL for transaction results
	ServiceCode        string `json:"service_code"`        // Service code (e.g., BuyGoodsForCustomer)
	BaseURL            string `json:"base_url"`            // USSD Push API base URL
	KeyOwner           string `json:"key_owner"`           // Key owner identifier (default: "1")
	CallerType         string `json:"caller_type"`         // Caller type identifier (default: "2")
}

// Validate validates the USSDPushConfig
func (config USSD) Validate() error {
	return validation.ValidateStruct(&config,
		validation.Field(&config.ThirdPartyID,
			validation.Required.Error("third party ID is required"),
			validation.Length(1, 50).Error("third party ID must be between 1 and 50 characters")),
		validation.Field(&config.Password,
			validation.Required.Error("password is required")),
		validation.Field(&config.Initiator,
			validation.Required.Error("initiator is required"),
			validation.Length(1, 20).Error("initiator must be between 1 and 20 characters")),
		validation.Field(&config.SecurityCredential,
			validation.Required.Error("security credential is required")),
		validation.Field(&config.ShortCode,
			validation.Required.Error("short code is required"),
			validation.Length(1, 15).Error("short code must be between 1 and 15 characters")),
		validation.Field(&config.ResultURL,
			validation.Required.Error("result URL is required"),
			is.URL.Error("result URL must be a valid URL")),
		validation.Field(&config.ServiceCode,
			validation.Required.Error("service code is required"),
			validation.In("BuyGoodsForCustomer", "PayBill", "CustomerPayBillOnline").Error("invalid service code")),
		validation.Field(&config.BaseURL,
			validation.Required.Error("base URL is required"),
			is.URL.Error("base URL must be a valid URL")),
		validation.Field(&config.KeyOwner,
			validation.Required.Error("key owner is required")),
		validation.Field(&config.CallerType,
			validation.Required.Error("caller type is required")),
	)
}
