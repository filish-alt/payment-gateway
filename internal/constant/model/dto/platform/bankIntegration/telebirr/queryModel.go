package telebirr

import (
	"encoding/xml"
	"fmt"
	"time"

	"github.com/gofrs/uuid"
)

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

func (q *QueryDDMRequest) String(T *TelebirrConfig) string {

	caller := T.Caller
	opInitiator := T.OpInitiator
	resultURL := fmt.Sprintf(T.DDMUrl.DDMHost+T.DDMUrl.QueryResultURL, q.ID.String())
	return fmt.Sprintf(queryDDM,
		q.ID.String(),
		DateString(time.Now())[:8],
		tostr(caller.CallerType),
		caller.ThirdPartyID,
		caller.Password,
		resultURL,
		DateString(time.Now()),
		tostr(opInitiator.IdentifierType),
		opInitiator.Identifier,
		opInitiator.SecurityCredentia,
		opInitiator.ShortCode,
		q.ReceiverParty,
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
	Response *QueryResponse  `xml:"Response"`
	Result   *DDMQueryResult `xml:"Result"`
}

type QueryResponse struct {
	Text   string             `xml:",chardata"`
	Api    string             `xml:"api,attr"`
	Res    string             `xml:"res,attr"`
	Header *DDMResponseHeader `xml:"Header"`
	Body   *DDMResponseBody   `xml:"Body"`
}

type DDMQueryResult struct {
	Text   string              `xml:",chardata"`
	Api    string              `xml:"api,attr"`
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
