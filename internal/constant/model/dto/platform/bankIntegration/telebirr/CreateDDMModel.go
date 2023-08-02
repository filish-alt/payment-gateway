package telebirr

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"time"

	"github.com/gofrs/uuid"
)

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

func (c *CreateDDMRequest) String(T *TelebirrConfig) string {
	var ddmInfo string
	caller := T.Caller
	spInitiator := T.SPInitiator
	payee := T.Payee
	resultURL := fmt.Sprintf(T.DDMUrl.DDMHost+T.DDMUrl.CreateResultURL, c.ID.String())

	switch c.Frequency {
	case "04", "05", "06":
		ddmInfo = fmt.Sprintf(createDDMDebitInfo, c.PayerReferenceNumber, c.FirstPaymentDate, c.Frequency, createDDMDayRange, c.ExpiredDate)
	default:
		ddmInfo = fmt.Sprintf(createDDMDebitInfo, c.PayerReferenceNumber, c.FirstPaymentDate, c.Frequency, "", c.ExpiredDate)
	}

	return fmt.Sprintf(createDDM,
		c.ID,
		DateString(time.Now()),
		tostr(caller.CallerType),
		caller.ThirdPartyID,
		caller.Password,
		resultURL,
		c.TimeStamp,
		tostr(spInitiator.IdentifierType),
		spInitiator.Identifier,
		spInitiator.SecurityCredentia,
		c.ReceiverParty,
		tostr(payee.IdentifierType),
		payee.IdentifierValue,
		ddmInfo,
	)
}
func tostr(n int) string {
	return strconv.Itoa(n)
}

type DDMCreateResponse struct {
	XMLName xml.Name   `xml:"Envelope"`
	Text    string     `xml:",chardata"`
	Soapenv string     `xml:"soapenv,attr"`
	Body    *CreateDDM `xml:"Body"`
}

type CreateDDM struct {
	Text     string             `xml:",chardata"`
	Response *CreateDDMResponse `xml:"Response"`
	Result   *CreateDDMResult   `xml:"Result"`
}

type CreateDDMResponse struct {
	Text   string             `xml:",chardata"`
	Api    string             `xml:"api,attr"`
	Res    string             `xml:"res,attr"`
	Header *DDMResponseHeader `xml:"Header"`
	Body   *DDMResponseBody   `xml:"Body"`
}

type CreateDDMResult struct {
	Text   string               `xml:",chardata"`
	Api    string               `xml:"api,attr"`
	Res    string               `xml:"res,attr"`
	Header *DDMResponseHeader   `xml:"Header"`
	Body   *CreateDDMResultBody `xml:"Body"`
}
type CreateDDMResultBody struct {
	Text       string `xml:",chardata"`
	ResultType string `xml:"ResultType"`
	ResultCode string `xml:"ResultCode"`
	ResultDesc string `xml:"ResultDesc"`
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
