package telebirr

import (
	"crypto/rsa"
	"encoding/xml"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

/*
*************************************************
TeleBirr Web payment models
*************************************************
*/
//nolint:all
type ToTradeWebData struct {
	AppID          string `json:"appId" url:"appId"`
	AppKey         string `json:"-" url:"appKey"`
	Nonce          string `json:"nonce" url:"nonce"`
	NotifyURL      string `json:"notifyUrl" url:"notifyUrl"`
	OutTradeNo     string `json:"outTradeNo" url:"outTradeNo"`
	ReceiveName    string `json:"receiveName" url:"receiveName"`
	ReturnURL      string `json:"returnUrl" url:"returnUrl"`
	ShortCode      string `json:"shortCode" url:"shortCode"`
	Subject        string `json:"subject" url:"subject"`
	TimeoutExpress string `json:"timeoutExpress" url:"timeoutExpress"`
	Timestamp      string `json:"timestamp" url:"timestamp"`
	TotalAmount    string `json:"totalAmount" url:"totalAmount"`
}

func (c ToTradeWebData) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Nonce, validation.Required.Error("nonce is required")),
		validation.Field(&c.OutTradeNo, validation.Required.Error("OutTradeNo is required")),
		validation.Field(&c.ReturnURL, validation.Required.Error("returnURL is required")),
		validation.Field(&c.Subject, validation.Required.Error("subject is required")),
		validation.Field(&c.Timestamp, validation.Required.Error("time stamp is required")),
		validation.Field(&c.TotalAmount, validation.Required.Error("total amount is required")),
	)
}

type ToTradeWebRequest struct {
	Code string         `json:"code"`
	Msg  string         `json:"msg"`
	Data ToTradeWebData `json:"data"`
}

type ToTradeResponse struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
}

//nolint:all
type ToTradeWebResponse struct {
	Response
	Data struct {
		ToPayURL string `json:"toPayUrl"`
	} `json:"data"`
	Code         int         `json:"code"`
	Message      string      `json:"message"`
	DateTime     int64       `json:"dateTime"`
	Path         string      `json:"path"`
	ErrorDetails interface{} `json:"errorDetails"`
	ExtraData    interface{} `json:"extraData"`
}

//nolint:all
type ToTradeMobileData struct {
	AppID          string `json:"appId," url:"appId,"`
	AppKey         string `json:"-" url:"appKey,"`
	Nonce          string `json:"nonce," url:"nonce,"`
	NotifyURL      string `json:"notifyUrl," url:"notifyUrl,"`
	OutTradeNo     string `json:"outTradeNo," url:"outTradeNo,"`
	ReceiveCode    string `json:"receiveCode," url:"receiveCode,"`
	ReceiveName    string `json:"receiveName," url:"receiveName,"`
	ReturnApp      string `json:"returnApp," url:"returnApp,"`
	ShortCode      string `json:"shortCode," url:"shortCode,"`
	Subject        string `json:"subject," url:"subject,"`
	TimeoutExpress string `json:"timeoutExpress," url:"timeoutExpress,"`
	Timestamp      string `json:"timestamp," url:"timestamp,"`
	TotalAmount    string `json:"totalAmount," url:"totalAmount,"`
}

func (c ToTradeMobileData) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Nonce, validation.Required.Error("nonce is required")),
		validation.Field(&c.OutTradeNo, validation.Required.Error("OutTradeNo is required")),
		validation.Field(&c.ReturnApp, validation.Required.Error("returnAPP is required")),
		validation.Field(&c.Subject, validation.Required.Error("subject is required")),
		validation.Field(&c.Timestamp, validation.Required.Error("time stamp is required")),
		validation.Field(&c.TotalAmount, validation.Required.Error("total amount is required")),
	)
}

//nolint:all
type Request struct {
	AppID string `json:"appid,omitempty"`
	Sign  string `json:"sign,omitempty"`
	USSD  string `json:"ussd,omitempty"`
}

//nolint:all
type ToTradeMobileResponse struct {
	Response
	Data struct {
		ToPayMsg string `json:"toPayMsg"`
	} `json:"data"`
	Code         int         `json:"code"`
	Message      string      `json:"message"`
	DateTime     int64       `json:"dateTime"`
	Path         string      `json:"path"`
	ErrorDetails interface{} `json:"errorDetails"`
	ExtraData    interface{} `json:"extraData"`
}

//nolint:all
type ToTradeCallBackData struct {
	Code    string `json:"code,omitempty"`
	Message string `json:"msg,omitempty"`
	Data    struct {
		OutTradeNumber string `json:"outTradeNo"`
		TradeNumber    string `json:"tradeNo,omitempty"`
	} `json:"data"`
}

//nolint:all
type CallbackNotificationData struct {
	MSISDN        string `json:"msisdn"`
	OutTradeNo    string `json:"outTradeNo"`
	TotalAmount   string `json:"totalAmount"`
	TradeDate     int64  `json:"tradeDate"`
	TradeStatus   int    `json:"tradeStatus"`
	TransactionNo string `json:"transactionNo"`
}

type CallBackResponse struct {
	Code string `json:"code"`
	Msg  string `json:"msg"`
}

func (c ToTradeMobileData) String() string {
	var keys []string
	val := reflect.ValueOf(c)
	// Collect keys from struct fields
	for i := 0; i < val.NumField(); i++ {
		tag := val.Type().Field(i).Tag.Get("url")
		if tag != "" && tag != "-" {
			keys = append(keys, tag)
		}
	}
	// Sort keys in ascending order
	sort.Strings(keys)
	// Construct the string using sorted keys
	var sb strings.Builder
	for _, key := range keys {
		field := val.FieldByName(key)
		sb.WriteString(fmt.Sprintf("%s=%v&", key, field.Interface()))
	}
	result := strings.TrimSuffix(sb.String(), "&")
	return result
}

func (c ToTradeWebData) String() string {
	var keys []string
	val := reflect.ValueOf(c)
	typ := val.Type()

	// Collect keys from struct fields based on the "url" tag
	for i := 0; i < val.NumField(); i++ {
		field := typ.Field(i)
		tag := field.Tag.Get("url")
		if tag != "" && tag != "-" {
			keys = append(keys, tag)
		}
	}

	// Sort keys in ascending order
	sort.Strings(keys)

	// Construct the string using sorted keys
	var sb strings.Builder
	for _, key := range keys {
		// Find the field based on the tag
		for i := 0; i < val.NumField(); i++ {
			field := typ.Field(i)
			if field.Tag.Get("url") == key {
				// Check if the field is valid before accessing its value
				if fieldValue := val.Field(i); fieldValue.IsValid() {
					sb.WriteString(fmt.Sprintf("%s=%v&", key, fmt.Sprint(fieldValue.Interface())))
				} else {
					// Handle the case when the field is not found or not exportable
					// You can choose to skip, log, or handle it in a way that fits your use case
					fmt.Printf("Field %s not found or not exportable\n", key)
				}
				break
			}
		}
	}

	result := strings.TrimSuffix(sb.String(), "&")
	return result
}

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

type TradeWeb struct {
	ShortCode        string         `json:"short_code"`
	AppKey           string         `json:"app_key"`
	AppID            string         `json:"app_id"`
	PublicKey        *rsa.PublicKey `json:"public_key"`
	BaseURL          string         `json:"base_url"`
	ToTradeWebPay    string         `json:"to_trade_web_pay"`
	ToTradeMobilepay string         `json:"to_trade_mobilepay"`
	ToTradeResultURL string         `json:"to_trade_result_url"`
	WebTimeOut       string         `json:"web_time_out"`
	MerchantName     string         `json:"merchant_name"`
}

// Telebirr Config Validator
func ValidateTelebirrConfig(config TLConfig) error {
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
			validation.Required.Error("tradeWeb publicKey is required")),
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

/*
*************************************************
CreatDDM Models
************************************************
*/
//nolint:all
const createDDM = `
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:api="http://cps.huawei.com/cpsinterface/api_requestmgr" xmlns:req="http://cps.huawei.com/cpsinterface/request" xmlns:com="http://cps.huawei.com/cpsinterface/common">
    <soapenv:Header />
    <soapenv:Body>
        <api:Request>
            <req:Header>
                <req:Version>1.0</req:Version>
                <req:CommandID>CreateDirectDebitMandateByCustomer</req:CommandID>
                <req:OriginatorConversationID>%s</req:OriginatorConversationID>
                <req:ConversationID>AG_%s</req:ConversationID>
                <req:Caller>
                    <req:CallerType>%s</req:CallerType>
                    <req:ThirdPartyID>%s</req:ThirdPartyID>
                    <req:Password>%s</req:Password>
                    <req:ResultURL>%s</req:ResultURL>
                </req:Caller>
                <req:KeyOwner>1</req:KeyOwner>
                <req:Timestamp>%s</req:Timestamp>
            </req:Header>
            <req:Body>
                <req:Identity>
                    <req:Initiator>
                        <req:IdentifierType>%s</req:IdentifierType>
                        <req:Identifier>%s</req:Identifier>
                        <req:SecurityCredential>%s</req:SecurityCredential>
                    </req:Initiator>
                    <req:ReceiverParty>
                        <req:IdentifierType>1</req:IdentifierType>
                        <req:Identifier>%s</req:Identifier>
                    </req:ReceiverParty>
                </req:Identity>
                <req:CreateDirectDebitMandateByPayerRequest>
                    <req:Payee>
                        <com:IdentifierType>%s</com:IdentifierType>
                        <com:IdentifierValue>%s</com:IdentifierValue>
                    </req:Payee>
                   %s
                </req:CreateDirectDebitMandateByPayerRequest>
            </req:Body>
        </api:Request>
    </soapenv:Body>
</soapenv:Envelope>`

const createDDMDebitInfo = `
<req:DirectDebitMandateInfo>
    <com:PayerReferenceNumber>%s</com:PayerReferenceNumber>
    <com:AgreedTC>1</com:AgreedTC>
    <com:FirstPaymentDate>%s</com:FirstPaymentDate>
    <com:Frequency>%s</com:Frequency>
    %s
    <com:ExpiryDate>%s</com:ExpiryDate>
</req:DirectDebitMandateInfo>
`

const createDDMDayRange = `
<com:StartRangeOfDays>1</com:StartRangeOfDays>
<com:EndRangeOfDays>31</com:EndRangeOfDays>
`

// Model for Telebir Create Mandate subscription step
type CreateDDMRequest struct {
	// unique identifier for the mandate request
	ID            uuid.UUID `json:"id"`
	TimeStamp     string    `json:"time_stamp"`
	ReceiverParty string    `json:"receiver_party"`
	// payer information like customer ID
	PayerReferenceNumber string `json:"payer_reference_number"`
	FirstPaymentDate     string `json:"first_payment_date"`
	Frequency            string `json:"frequency"`
	ExpiredDate          string `json:"expired_date"`
}

func (c CreateDDMRequest) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.ID, validation.Required, is.UUID.Error("ID Must be type of a valid UUID")),
		validation.Field(&c.TimeStamp, validation.Required.Error("TimeStamp must be a valid")),
		validation.Field(&c.ReceiverParty, validation.Required.Error("ReceiverParty must be a valid")),
		validation.Field(&c.PayerReferenceNumber, validation.Required.Error("payerreference number is required")),
		validation.Field(&c.FirstPaymentDate, validation.Required.Error("first payment date is required")),
		validation.Field(&c.Frequency, validation.Required.Error("frequency is required")),
		validation.Field(&c.ExpiredDate, validation.Required.Error("expired date is required")),
	)
}
func (c *CreateDDMRequest) String(t TLConfig) string {
	var ddmInfo string
	caller := t.Caller
	spInitiator := t.SPInitiator
	payee := t.Payee
	resultURL := fmt.Sprintf(t.DDMUrl.DDMHost+t.DDMUrl.CreateResultURL, c.ID.String())

	switch c.Frequency {
	case "04", "05", "06":
		ddmInfo = fmt.Sprintf(createDDMDebitInfo, c.PayerReferenceNumber,
			c.FirstPaymentDate, c.Frequency, createDDMDayRange, c.ExpiredDate)
	default:
		ddmInfo = fmt.Sprintf(createDDMDebitInfo, c.PayerReferenceNumber,
			c.FirstPaymentDate, c.Frequency, "", c.ExpiredDate)
	}

	return fmt.Sprintf(createDDM,
		c.ID,
		constant.DateString(time.Now()),
		tostr(caller.CallerType),
		caller.ThirdPartyID,
		caller.Password,
		resultURL,
		c.TimeStamp,
		tostr(spInitiator.IdentifierType),
		spInitiator.Identifier,
		spInitiator.SecurityCredential,
		c.ReceiverParty,
		tostr(payee.IdentifierType),
		payee.IdentifierValue,
		ddmInfo,
	)
}
func tostr(n int) string {
	return strconv.Itoa(n)
}

type Body struct {
	Text     string    `xml:",chardata"`
	Response *Response `xml:"Response"`
	Result   *Result   `xml:"Result"`
}

type DDMResponseHeader struct {
	Text                     string `xml:",chardata"`
	Version                  string `xml:"Version"`
	OriginatorConversationID string `xml:"OriginatorConversationID"`
	ConversationID           string `xml:"ConversationID"`
}
type DDMResponseBody struct {
	Text          string `xml:",chardata"`
	ResponseCode  string `xml:"ResponseCode"`
	ResponseDesc  string `xml:"ResponseDesc"`
	ServiceStatus string `xml:"ServiceStatus"`
}

/*
*************************************************
Init Telebirr Subscription Transaction model
*************************************************
*/
//nolint:all
const InitTrans = `
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:api="http://cps.huawei.com/cpsinterface/api_requestmgr" xmlns:req="http://cps.huawei.com/cpsinterface/request" xmlns:com="http://cps.huawei.com/cpsinterface/common"> 
<soapenv:Header/>
<soapenv:Body>
	<api:Request>
		<req:Header>
			<req:Version>1.0</req:Version>
			<req:CommandID>InitTrans_Initiate Direct Debit Transaction</req:CommandID>
			<req:OriginatorConversationID>%s</req:OriginatorConversationID>
			<req:Caller>
				<req:CallerType>%s</req:CallerType>
				<req:ThirdPartyID>%s</req:ThirdPartyID>
				<req:Password>%s</req:Password>
				<req:ResultURL>%s</req:ResultURL>
			</req:Caller>
			<req:KeyOwner>1</req:KeyOwner>
			<req:Timestamp>%s</req:Timestamp>
		</req:Header>
		<req:Body>
			<req:Identity>
				<req:Initiator>
					<req:IdentifierType>%s</req:IdentifierType>
					<req:Identifier>%s</req:Identifier>
					<req:SecurityCredential>%s</req:SecurityCredential>
					<req:ShortCode>%s</req:ShortCode>
				</req:Initiator>
				<req:ReceiverParty>
					<req:IdentifierType>53</req:IdentifierType>
					<req:Identifier>%s</req:Identifier>
				</req:ReceiverParty>
			</req:Identity>
			<req:TransactionRequest>
				<req:Parameters>
					<req:Parameter>
						<com:Key>Amount</com:Key>
						<com:Value>%s</com:Value>
					</req:Parameter>
					<req:Parameter>
						<com:Key>Currency</com:Key>
						<com:Value>ETB</com:Value>
					</req:Parameter>
				</req:Parameters>
			</req:TransactionRequest>
			<req:Remark>%s</req:Remark>
		</req:Body>
	</api:Request>
</soapenv:Body>
</soapenv:Envelope>
`

type DDMInitTransDDMRequest struct {
	ID         uuid.UUID       `json:"id"`
	PayerRefNo string          `json:"payer_ref_no"`
	Amount     decimal.Decimal `json:"amount"`
	Remark     string          `json:"remark"`
}

func (c DDMInitTransDDMRequest) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.ID, validation.Required, is.UUID.Error("ID Must be type of a valid UUID")),
		validation.Field(&c.PayerRefNo, validation.Required),
		validation.Field(&c.Amount, validation.Required),
	)
}
func (c *DDMInitTransDDMRequest) String(t TLConfig) string {

	caller := t.Caller
	opInitiator := t.OpInitiator
	resultURL := fmt.Sprintf(t.DDMUrl.DDMHost+t.DDMUrl.InitTransResultURL, c.ID.String())
	return fmt.Sprintf(InitTrans,
		c.ID.String(),
		tostr(caller.CallerType),
		caller.ThirdPartyID,
		caller.Password,
		resultURL,
		constant.DateString(time.Now())[:8],
		tostr(opInitiator.IdentifierType),
		opInitiator.Identifier,
		opInitiator.SecurityCredential,
		opInitiator.ShortCode,
		c.PayerRefNo,
		c.Amount.String(),
		c.Remark,
	)
}

// Init Transaction Response Object
type DDMInitTransactionResponse struct {
	XMLName xml.Name         `xml:"Envelope"`
	Text    string           `xml:",chardata"`
	Soapenv string           `xml:"soapenv,attr"`
	Body    *InitTransaction `xml:"Body"`
}
type InitTransaction struct {
	Text     string                 `xml:",chardata"`
	Response *Response              `xml:"Response"`
	Result   *InitTransactionResult `xml:"Result"`
}

type InitTransactionResult struct {
	Text   string                     `xml:",chardata"`
	Api    string                     `xml:"api,attr"` //nolint:revive
	Res    string                     `xml:"res,attr"`
	Com    string                     `xml:"com,attr"`
	Header *DDMResponseHeader         `xml:"Header"`
	Body   *InitTransactionResultBody `xml:"Body"`
}

type InitTransactionResultBody struct {
	Text              string                   `xml:",chardata"`
	ResultType        string                   `xml:"ResultType"`
	ResultCode        string                   `xml:"ResultCode"`
	ResultDesc        string                   `xml:"ResultDesc"`
	TransactionResult *InitTransactionResultTR `xml:"TransactionResult"`
}
type InitTransactionResultTR struct {
	Text             string                           `xml:",chardata"`
	TransactionID    string                           `xml:"TransactionID"`
	ResultParameters *InitTransactionResultParameters `xml:"ResultParameters"`
}
type InitTransactionResultParameters struct {
	Text            string                           `xml:",chardata"`
	ResultParameter []InitTransactionResultParameter `xml:"ResultParameter"`
}
type InitTransactionResultParameter struct {
	Text  string `xml:",chardata"`
	Key   string `xml:"Key"`
	Value string `xml:"Value"`
}

/*
*************************************************
Telebirr Cancell Subscribtion Models
*************************************************
*/
//nolint:all
const cancelDDM = `
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:api="http://cps.huawei.com/cpsinterface/api_requestmgr" xmlns:req="http://cps.huawei.com/cpsinterface/request" xmlns:com="http://cps.huawei.com/cpsinterface/common">
    <soapenv:Header />
    <soapenv:Body>
        <api:Request>
            <req:Header>
                <req:Version>1.0</req:Version>
                <req:CommandID>CancelCustomerDirectDebitMandateByPayer</req:CommandID>
                <req:OriginatorConversationID>%s</req:OriginatorConversationID>
                <req:Caller>
                    <req:CallerType>%s</req:CallerType>
                    <req:ThirdPartyID>%s</req:ThirdPartyID>
                    <req:Password>%s</req:Password>
                    <req:ResultURL>%s</req:ResultURL>
                </req:Caller>
                <req:KeyOwner>1</req:KeyOwner>
                <req:Timestamp>%s</req:Timestamp>
            </req:Header>
            <req:Body>
                <req:Identity>
                    <req:Initiator>
                        <req:IdentifierType>%s</req:IdentifierType>
                        <req:Identifier>%s</req:Identifier>
                        <req:SecurityCredential>%s</req:SecurityCredential>
                    </req:Initiator>
                    <req:ReceiverParty>
                        <req:IdentifierType>1</req:IdentifierType>
                        <req:Identifier>%s</req:Identifier>
                    </req:ReceiverParty>
                </req:Identity>
                <req:CancelDirectDebitMandateByPayerRequest>
                <req:MandateID>%s</req:MandateID>
                </req:CancelDirectDebitMandateByPayerRequest>
            </req:Body>
        </api:Request>
    </soapenv:Body>
</soapenv:Envelope>`

// models for Cancel User Subscription Request
type CancelDDMRequest struct {
	ID            uuid.UUID `json:"id"`
	ReceiverParty string    `json:"receiver_party"`
	MandateID     string    `json:"mandate_id"`
}

func (c CancelDDMRequest) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.ID, validation.Required, is.UUID.Error("ID Must be type of a valid UUID")),
		validation.Field(&c.ReceiverParty, validation.Required.Error("ReceiverParty must be")),
		validation.Field(&c.MandateID, validation.Required.Error("MandateID must be")),
	)
}
func (c *CancelDDMRequest) String(t TLConfig) string {
	caller := t.Caller
	spInitiator := t.SPInitiator
	resultURL := fmt.Sprintf(t.DDMUrl.DDMHost+t.DDMUrl.CancelResultURL, c.ID.String())
	return fmt.Sprintf(cancelDDM,
		c.ID.String(),
		tostr(caller.CallerType),
		caller.ThirdPartyID,
		caller.Password,
		resultURL,
		constant.DateString(time.Now()),
		tostr(spInitiator.IdentifierType),
		spInitiator.Identifier,
		spInitiator.SecurityCredential,
		c.ReceiverParty,
		c.MandateID,
	)
}

type ResponseBody struct {
	XMLName xml.Name `xml:"Envelope"`
	Text    string   `xml:",chardata"`
	Soapenv string   `xml:"soapenv,attr"`
	Body    *Body    `xml:"Body"`
}

type Result struct {
	Text   string             `xml:",chardata"`
	Api    string             `xml:"api,attr"` //nolint:revive
	Res    string             `xml:"res,attr"`
	Header *DDMResponseHeader `xml:"Header"`
	Body   *ResultBody        `xml:"Body"`
}

type ResultBody struct {
	Text       string `xml:",chardata"`
	ResultType string `xml:"ResultType"`
	ResultCode string `xml:"ResultCode"`
	ResultDesc string `xml:"ResultDesc"`
}

/*
*************************************************
Telebirr Query Subscription Models
*************************************************
*/
//nolint:all
const queryDDM = ` <soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:api="http://cps.huawei.com/cpsinterface/api_requestmgr" xmlns:req="http://cps.huawei.com/cpsinterface/request" xmlns:com="http://cps.huawei.com/cpsinterface/common">
<soapenv:Header/>
<soapenv:Body>
  <api:Request>
	<req:Header>
	  <req:Version>1.0</req:Version>
	  <req:CommandID>QueryDirectDebitMandateByPayer</req:CommandID>
	  <req:OriginatorConversationID>%s</req:OriginatorConversationID>
	  <req:ConversationID>AG_%s</req:ConversationID>
	  <req:Caller>
	  <req:CallerType>%s</req:CallerType>
	  <req:ThirdPartyID>%s</req:ThirdPartyID>
	  <req:Password>%s</req:Password>
	  <req:ResultURL>%s</req:ResultURL>
	</req:Caller>
	  <req:KeyOwner>1</req:KeyOwner>
	  <req:Timestamp>%s</req:Timestamp>
	</req:Header>
	<req:Body>
	  <req:Identity>
	  <req:Initiator>
	  <req:IdentifierType>%s</req:IdentifierType>
	  <req:Identifier>%s</req:Identifier>
	  <req:SecurityCredential>%s</req:SecurityCredential>
	  <req:ShortCode>%s</req:ShortCode>
	 </req:Initiator>
		<req:ReceiverParty>
		  <req:IdentifierType>1</req:IdentifierType>
		  <req:Identifier>%s</req:Identifier>
		</req:ReceiverParty>
	  </req:Identity>
	  <req:QueryDirectDebitMandateByPayerRequest>
		<req:MandateStatus>03</req:MandateStatus>
		<req:MandateStatus>01</req:MandateStatus>
	  </req:QueryDirectDebitMandateByPayerRequest>
	</req:Body>
  </api:Request>
</soapenv:Body>
</soapenv:Envelope>
`

type QueryDDMRequest struct {
	ID            uuid.UUID `json:"id"`
	ReceiverParty string    `json:"receiver_party"`
}

func (c QueryDDMRequest) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.ID, validation.Required, is.UUID.Error("ID Must be type of a valid UUID")),
		validation.Field(&c.ReceiverParty, validation.Required.Error("Receiver Party must be")),
	)
}
func (c *QueryDDMRequest) String(t TLConfig) string {

	caller := t.Caller
	opInitiator := t.OpInitiator
	resultURL := fmt.Sprintf(t.DDMUrl.DDMHost+t.DDMUrl.QueryResultURL, c.ID.String())
	return fmt.Sprintf(queryDDM,
		c.ID.String(),
		constant.DateString(time.Now())[:8],
		tostr(caller.CallerType),
		caller.ThirdPartyID,
		caller.Password,
		resultURL,
		constant.DateString(time.Now()),
		tostr(opInitiator.IdentifierType),
		opInitiator.Identifier,
		opInitiator.SecurityCredential,
		opInitiator.ShortCode,
		c.ReceiverParty,
	)
}

type DDMQueryResponse struct {
	XMLName xml.Name  `xml:"Envelope"`
	Text    string    `xml:",chardata"`
	Soapenv string    `xml:"soapenv,attr"`
	Body    *DDMQuery `xml:"Body"`
}

type DDMQuery struct {
	Text     string          `xml:",chardata"`
	Response *Response       `xml:"Response"`
	Result   *DDMQueryResult `xml:"Result"`
}

type Response struct {
	Text   string             `xml:",chardata"`
	Api    string             `xml:"api,attr"` //nolint:revive
	Res    string             `xml:"res,attr"`
	Header *DDMResponseHeader `xml:"Header"`
	Body   *DDMResponseBody   `xml:"Body"`
}

type DDMQueryResult struct {
	Text   string              `xml:",chardata"`
	Api    string              `xml:"api,attr"` //nolint:revive
	Res    string              `xml:"res,attr"`
	Com    string              `xml:"com,attr"`
	Header *DDMResponseHeader  `xml:"Header"`
	Body   *DDMQueryResultBody `xml:"Body"`
}

type DDMQueryResultBody struct {
	Text                          string                     `xml:",chardata"`
	ResultType                    string                     `xml:"ResultType"`
	ResultCode                    string                     `xml:"ResultCode"`
	ResultDesc                    string                     `xml:"ResultDesc"`
	QueryDirectDebitMandateResult *DDMQueryResultBodyDDMInfo `xml:"QueryDirectDebitMandateResult"`
}

type DDMQueryResultBodyDDMInfo struct {
	Text                   string                   `xml:",chardata"`
	DirectDebitMandateInfo []DDMDirectDebitMandates `xml:"DirectDebitMandateInfo"`
}
type DDMDirectDebitMandates struct {
	Text                   string              `xml:",chardata"`
	PayeeName              string              `xml:"PayeeName"`
	PayerName              string              `xml:"PayerName"`
	DirectDebitMandateInfo *DirectDebitMandate `xml:"DirectDebitMandateInfo"`
}
type DirectDebitMandate struct {
	Text                 string `xml:",chardata"`
	PayerReferenceNumber string `xml:"PayerReferenceNumber"`
	AgreedTC             string `xml:"AgreedTC"`
	PayeeAccountName     string `xml:"PayeeAccountName"`
	PayerAccountName     string `xml:"PayerAccountName"`
	FirstPaymentDate     string `xml:"FirstPaymentDate"`
	Frequency            string `xml:"Frequency"`
	StartRangeOfDays     string `xml:"StartRangeOfDays"`
	EndRangeOfDays       string `xml:"EndRangeOfDays"`
	MandateID            string `xml:"MandateID"`
	ExpiryDate           string `xml:"ExpiryDate"`
}

/*
*************************************************
Telebirr CallBack Response
*************************************************
*/
//nolint: all
var DDMCallbackResponse = `
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:api="http://cps.huawei.com/cpsinterface/api_resultmgr">
    <soapenv:Body>
        <api:Response>0</api:Response>
    </soapenv:Body>
</soapenv:Envelope>
`

/*
*************************************************
Telebirr PayOut Request
*************************************************
*/
//nolint: all
var TeleBirrB2CRequestTemplate = `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:com="http://cps.huawei.com/cpsinterface/common" xmlns:api="http://cps.huawei.com/cpsinterface/api_requestmgr" xmlns:req="http://cps.huawei.com/cpsinterface/request">
   <soapenv:Header/>
   <soapenv:Body>
      <api:Request>
         <req:Header>
            <req:Version>1.0</req:Version>
            <req:CommandID>InitTrans_2003</req:CommandID>
            <req:OriginatorConversationID>%s</req:OriginatorConversationID>
            <req:Caller>
               <req:CallerType>%s</req:CallerType>
               <req:ThirdPartyID>%s</req:ThirdPartyID>
               <req:Password>%s</req:Password>
               <req:ResultURL>%s</req:ResultURL>
            </req:Caller>
            <req:KeyOwner>1</req:KeyOwner>
            <req:Timestamp>%s</req:Timestamp>
         </req:Header>
         <req:Body>
            <req:Identity>
               <req:Initiator>
                  <req:IdentifierType>%s</req:IdentifierType>
                  <req:Identifier>%s</req:Identifier>
                  <req:SecurityCredential>%s</req:SecurityCredential>
               <req:ShortCode>%s</req:ShortCode>
               </req:Initiator>
               <req:ReceiverParty>
                  <req:IdentifierType>1</req:IdentifierType>
                  <req:Identifier>%s</req:Identifier>
               </req:ReceiverParty>
            </req:Identity>
            <req:TransactionRequest>
               <req:Parameters>
                  <req:Amount>%s</req:Amount>
                  <req:Currency>ETB</req:Currency>
               </req:Parameters>
            </req:TransactionRequest>
            <req:ReferenceData>
               <req:ReferenceItem>
                  <com:Key>Remarks</com:Key>
                  <com:Value>%s</com:Value>
               </req:ReferenceItem>
            </req:ReferenceData>
         </req:Body>
      </api:Request>
   </soapenv:Body>
</soapenv:Envelope>`

type PayOut struct {
	ID              uuid.UUID
	ReceiverParty   string
	Amount          decimal.Decimal
	TransactionName string
}

func (p PayOut) Validate() error {
	return validation.ValidateStruct(&p,
		validation.Field(&p.ID,
			validation.Required.Error("ID is required"),
			validation.By(func(value interface{}) error {

				if ID, err := uuid.Parse(fmt.Sprint(value)); err != nil {
					return err
				} else if ID == uuid.Nil {
					return fmt.Errorf("payout id can not be nil")
				}

				return nil
			})),
		validation.Field(&p.Amount,
			validation.Required.Error("Amount is required"),
			validation.By(dto.ValidateDecimalMin(decimal.NewFromFloat(1),
				fmt.Sprintf("value must be greater than or equal to %v", 1)))),
		validation.Field(&p.ReceiverParty,
			validation.Required.Error("phone number is required"),
			validation.By(dto.ValidatePhone),
		))
}
func (p *PayOut) String(t TLConfig) string {
	caller := t.Caller
	opInitiator := t.OpInitiator
	b2cRequestTemplate := t.B2CRequestTemplate
	resultURL := fmt.Sprintf(t.DDMUrl.DDMHost+t.DDMUrl.B2CResultURL, p.ID.String())
	return fmt.Sprintf(TeleBirrB2CRequestTemplate,
		p.ID.String(),
		tostr(caller.CallerType),
		caller.ThirdPartyID,
		b2cRequestTemplate.Password,
		resultURL,
		constant.DateString(time.Now()),
		tostr(b2cRequestTemplate.IdentifierType),
		b2cRequestTemplate.Identifier,
		opInitiator.SecurityCredential,
		opInitiator.ShortCode,
		p.ReceiverParty,
		p.Amount,
		p.TransactionName,
	)
}

//nolint:lll
var TeleBirrXMLSucessResultResponse = `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">  
   <soapenv:Body>
      <api:Result xmlns:api="http://cps.huawei.com/cpsinterface/api_resultmgr" xmlns:res="http://cps.huawei.com/cpsinterface/result">
         <res:Header>
            <res:Version>1.0</res:Version>
            <res:ConversationID>AG_20210122_0000751e673f05b8a7d2</res:ConversationID>
         </res:Header>
         <res:Body>
            <res:ResultType>0</res:ResultType>
            <res:ResultCode>0</res:ResultCode>
            <res:ResultDesc>Process service request successfully.</res:ResultDesc>
            <res:TransactionResult>
               <res:TransactionID>%s</res:TransactionID>
            </res:TransactionResult>
         </res:Body>
      </api:Result>
   </soapenv:Body>
</soapenv:Envelope>`

//nolint:lll
var TeleBirrXMLErrorResultResponse = `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
   <soapenv:Body>
      <api:Result xmlns:api="http://cps.huawei.com/cpsinterface/api_resultmgr" xmlns:res="http://cps.huawei.com/cpsinterface/result">
         <res:Header>
            <res:Version>1.0</res:Version>
            <res:ConversationID>%s</res:ConversationID>
         </res:Header>
         <res:Body>
            <res:ResultType>%s</res:ResultType>
            <res:ResultCode>%s</res:ResultCode>
            <res:ResultDesc>%s</res:ResultDesc>
            <res:TransactionResult>
               <res:TransactionID>%s</res:TransactionID>
            </res:TransactionResult>
         </res:Body>
      </api:Result>
   </soapenv:Body>
</soapenv:Envelope>`
