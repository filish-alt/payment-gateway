package telebirr

import (
	"encoding/xml"
	"fmt"
	"time"

	"github.com/gofrs/uuid"
	"github.com/shopspring/decimal"
)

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

/*
models for TeleBirr INIT Transaction
*/
type DDMInitTransDDMRequest struct {
	ID         uuid.UUID       `json:"id"`
	PayerRefNo string          `json:"payer_ref_no"`
	Amount     decimal.Decimal `json:"amount"`
	Remark     string          `json:"remark"`
}

func (it *DDMInitTransDDMRequest) String(T *TelebirrConfig) string {

	caller := T.Caller
	opInitiator := T.OpInitiator
	resultURL := fmt.Sprintf(T.DDMUrl.DDMHost+T.DDMUrl.InitTransResultURL, it.ID.String())
	return fmt.Sprintf(InitTrans,
		it.ID.String(),
		tostr(caller.CallerType),
		caller.ThirdPartyID,
		caller.Password,
		resultURL,
		DateString(time.Now())[:8],
		tostr(opInitiator.IdentifierType),
		opInitiator.Identifier,
		opInitiator.SecurityCredentia,
		opInitiator.ShortCode,
		it.PayerRefNo,
		it.Amount.String(),
		it.Remark,
	)
}

// INIT Transaction Response Object
type DDMInitTransactionResponse struct {
	XMLName xml.Name         `xml:"Envelope"`
	Text    string           `xml:",chardata"`
	Soapenv string           `xml:"soapenv,attr"`
	Body    *InitTransaction `xml:"Body"`
}
type InitTransaction struct {
	Text     string                   `xml:",chardata"`
	Response *InitTransactionResponse `xml:"Response"`
	Result   *InitTransactionResult   `xml:"Result"`
}

type InitTransactionResponse struct {
	Text   string             `xml:",chardata"`
	Api    string             `xml:"api,attr"`
	Res    string             `xml:"res,attr"`
	Header *DDMResponseHeader `xml:"Header"`
	Body   *DDMResponseBody   `xml:"Body"`
}

type InitTransactionResult struct {
	Text   string                     `xml:",chardata"`
	Api    string                     `xml:"api,attr"`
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
