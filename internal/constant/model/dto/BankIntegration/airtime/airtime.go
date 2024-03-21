package airtime

import (
	"encoding/xml"
	"fmt"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/shopspring/decimal"
)

type AirtimeChargeRequest struct {
	ServiceID        string          `json:"service_id"`
	MSISDN           string          `json:"customer_phone_number"`
	Currency         string          `json:"currency"`
	Amount           decimal.Decimal `json:"amount"`
	AcknowledgmentID string          `json:"acknowledgment_id"`
}

func (s AirtimeChargeRequest) Validate() error {
	return validation.ValidateStruct(&s,
		validation.Field(&s.ServiceID, validation.Required.Error("service_id is required")),
		validation.Field(&s.MSISDN, validation.Required.Error("client_secret is required")),
		validation.Field(&s.Currency, validation.Required.Error("rs_id is required")),
		validation.Field(&s.Amount, validation.Required.Error("rs_secret is required")),
		validation.Field(&s.AcknowledgmentID, validation.Required.Error("user_by_id_url is required")),
	)
}

type Envelope struct {
	XMLName xml.Name     `xml:"Envelope"`
	Text    string       `xml:",chardata"`
	Soapenv string       `xml:"soapenv,attr"`
	Xsi     string       `xml:"xsi,attr"`
	Body    *AirtimeBody `xml:"Body"`
}
type AirtimeBody struct {
	Text              string             `xml:",chardata"`
	SyncOrderRelation *SyncOrderRelation `xml:"syncOrderRelation"`
}
type SyncOrderRelation struct {
	Text          string         `xml:",chardata"`
	Ns1           string         `xml:"ns1,attr"`
	UserID        *AirtimeUser   `xml:"userID"`
	SpID          string         `xml:"spID"`
	ProductID     string         `xml:"productID"`
	ServiceID     string         `xml:"serviceID"`
	ServiceList   string         `xml:"serviceList"`
	UpdateType    int            `xml:"updateType"`
	UpdateTime    string         `xml:"updateTime"`
	UpdateDesc    string         `xml:"updateDesc"`
	EffectiveTime string         `xml:"effectiveTime"`
	ExpiryTime    string         `xml:"expiryTime"`
	ExtensionInfo *ExtensionInfo `xml:"extensionInfo"`
}
type AirtimeUser struct {
	Text string `xml:",chardata"`
	ID   string `xml:"ID"`
	Type int    `xml:"type"`
}
type ExtensionInfo struct {
	Text  string              `xml:",chardata"`
	Items []ExtensionInfoItem `xml:"item"`
}

type ExtensionInfoItem struct {
	Text  string `xml:",chardata"`
	Key   string `xml:"key"`
	Value string `xml:"value"`
}

const errorResponse = `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
<soapenv:Body>
	<soapenv:Fault>
		<faultcode>%s</faultcode>
		<faultstring>%s</faultstring>
		<detail>
			<ns1:ServiceException
				xmlns:ns1="http://www.csapi.org/schema/parlayx/common/v2_1">
				<messageId>%s</messageId>
				<text>%s</text>
			</ns1:ServiceException>
		</detail>
	</soapenv:Fault>
</soapenv:Body>
</soapenv:Envelope>`
const successResponse = `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
xmlns:loc="http://www.csapi.org/schema/parlayx/data/sync/v1_0/local">
<soapenv:Header />
<soapenv:Body>
	<loc:syncOrderRelationResponse>
		<loc:result>0</loc:result>
		<loc:resultDescription>OK</loc:resultDescription>
	</loc:syncOrderRelationResponse>
</soapenv:Body>
</soapenv:Envelope>`

func GenerateErrorResponse(code string, message string) string {
	return fmt.Sprintf(errorResponse, code, message, code, message)
}
func GenerateSuccessResponse() string {
	return successResponse
}

const ChargeRequest = `<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/" xmlns:loc="http://www.csapi.org/schema/parlayx/payment/amount_charging/v3_1/local">
<soapenv:Header> 
	<tns:RequestSOAPHeader xmlns:tns='http://www.huawei.com.cn/schema/common/v2_1'>
	  <tns:spId>%s</tns:spId>
	  <tns:spPassword>%s</tns:spPassword>
	  <tns:serviceId>%s</tns:serviceId>
	  <tns:timeStamp>%s</tns:timeStamp>
	  <tns:OA>%s</tns:OA>
	  <tns:FA>%s</tns:FA>
	  <tns:token></tns:token>
</tns:RequestSOAPHeader> 
</soapenv:Header> 
<soapenv:Body> 
   <loc:chargeAmount> 
	  <loc:endUserIdentifier>%s</loc:endUserIdentifier> 
	  <loc:charge> 
		 <description>%s</description> 
		 <currency>%s</currency> 
		 <amount>%s</amount> 
		 <code>%s</code> 
	  </loc:charge> 
	  <loc:referenceCode></loc:referenceCode> 
   </loc:chargeAmount> 
</soapenv:Body> 
</soapenv:Envelope>`

type AirtimeChargeResponse struct {
	XMLName xml.Name             `xml:"Envelope"`
	Text    string               `xml:",chardata"`
	Soapenv string               `xml:"soapenv,attr"`
	Xsi     string               `xml:"xsi,attr"`
	Body    *AirtimeResponseBody `xml:"Body"`
}

type AirtimeResponseBody struct {
	Text  string                `xml:",chardata"`
	Fault *AirtimeResponseFault `xml:"Fault"`
}

type AirtimeResponseFault struct {
	Text        string                 `xml:",chardata"`
	Faultcode   string                 `xml:"faultcode"`
	Faultstring string                 `xml:"faultstring"`
	Detail      *AirtimeResponseDetail `xml:"detail"`
}

type AirtimeResponseDetail struct {
	Text             string                   `xml:",chardata"`
	ServiceException *AirtimeServiceException `xml:"ServiceException"`
	PolicyException  *AirtimePolicyException  `xml:"PolicyException"`
}

type AirtimeServiceException struct {
	Chardata  string `xml:",chardata"`
	Ns1       string `xml:"ns1,attr"`
	MessageId string `xml:"messageId"`
	Text      string `xml:"text"`
	Variables string `xml:"variables"`
}

type AirtimePolicyException struct {
	Chardata  string `xml:",chardata"`
	Ns1       string `xml:"ns1,attr"`
	MessageId string `xml:"messageId"`
	Text      string `xml:"text"`
	Variables string `xml:"variables"`
}
