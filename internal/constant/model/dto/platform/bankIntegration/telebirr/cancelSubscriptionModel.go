package telebirr

import (
	"encoding/xml"
	"fmt"
	"time"

	"github.com/gofrs/uuid"
)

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

/*
models for Cancel User Subscription Request
*/
type CancelDDMRequest struct {
	ID            uuid.UUID `json:"id"`
	ReceiverParty string    `json:"receiver_party"`
	MandateID     string    `json:"mandate_id"`
}

func (c *CancelDDMRequest) String(T *TelebirrConfig) string {
	caller := T.Caller
	spInitiator := T.SPInitiator
	resultURL := fmt.Sprintf(T.DDMUrl.DDMHost+T.DDMUrl.CancelResultURL, c.ID.String())
	return fmt.Sprintf(cancelDDM,
		c.ID.String(),
		tostr(caller.CallerType),
		caller.ThirdPartyID,
		caller.Password,
		resultURL,
		DateString(time.Now()),
		tostr(spInitiator.IdentifierType),
		spInitiator.Identifier,
		spInitiator.SecurityCredentia,
		c.ReceiverParty,
		c.MandateID,
	)
}

type DDMCancelResponse struct {
	XMLName xml.Name       `xml:"Envelope"`
	Text    string         `xml:",chardata"`
	Soapenv string         `xml:"soapenv,attr"`
	Body    *DDMCancelBody `xml:"Body"`
}

type DDMCancelBody struct {
	Text     string           `xml:",chardata"`
	Response *CancelResponse  `xml:"Response"`
	Result   *DDMCancelResult `xml:"Result"`
}

type CancelResponse struct {
	Text   string             `xml:",chardata"`
	Api    string             `xml:"api,attr"`
	Res    string             `xml:"res,attr"`
	Header *DDMResponseHeader `xml:"Header"`
	Body   *DDMResponseBody   `xml:"Body"`
}

type DDMCancelResult struct {
	Text   string               `xml:",chardata"`
	Api    string               `xml:"api,attr"`
	Res    string               `xml:"res,attr"`
	Header *DDMResponseHeader   `xml:"Header"`
	Body   *DDMCancelResultBody `xml:"Body"`
}

type DDMCancelResultBody struct {
	Text       string `xml:",chardata"`
	ResultType string `xml:"ResultType"`
	ResultCode string `xml:"ResultCode"`
	ResultDesc string `xml:"ResultDesc"`
}
