package bdd

import (
	"fmt"
	"time"

	"golang.org/x/exp/rand"
)

//nolint:all
const CreateDDMCallback = `<?xml version='1.0' encoding='UTF-8'?>
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
    <soapenv:Body>
        <api:Result xmlns:api="http://cps.huawei.com/cpsinterface/api_resultmgr" xmlns:res="http://cps.huawei.com/cpsinterface/result">
            <res:Header>
                <res:Version>1.0</res:Version>
                <res:OriginatorConversationID>%v</res:OriginatorConversationID>
                <res:ConversationID>AG_20230817070629</res:ConversationID>
            </res:Header>
            <res:Body>
                <res:ResultType>%v</res:ResultType>
                <res:ResultCode>%v</res:ResultCode>
                <res:ResultDesc>%v</res:ResultDesc>
            </res:Body>
        </api:Result>
    </soapenv:Body>
</soapenv:Envelope>
`

func BindCreateDDMCallBack(OriginatorConversationID, resultType, ResultCode, ResultDesc string) string {
	return fmt.Sprintf(CreateDDMCallback,
		OriginatorConversationID,
		resultType,
		ResultCode,
		ResultDesc,
	)
}

//nolint:all
const InitTransDDmCallBack = `<?xml version='1.0' encoding='UTF-8'?>
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
    <soapenv:Body>
        <api:Result xmlns:api="http://cps.huawei.com/cpsinterface/api_resultmgr" xmlns:res="http://cps.huawei.com/cpsinterface/result" xmlns:com="http://cps.huawei.com/cpsinterface/common">
            <res:Header>
                <res:Version>1.0</res:Version>
                <res:OriginatorConversationID>%v</res:OriginatorConversationID>
                <res:ConversationID>AG_20221101_70104877dad2e5caa21c</res:ConversationID>
            </res:Header>
            <res:Body>
                <res:ResultType>%v</res:ResultType>
                <res:ResultCode>%v</res:ResultCode>
                <res:ResultDesc>%v</res:ResultDesc>
                <res:TransactionResult>
                    <res:TransactionID>9K120NSC2C</res:TransactionID>
                    <res:ResultParameters>
                        <res:ResultParameter>
                            <com:Key>DebitBalance</com:Key>
                            <com:Value>{"total":[{"amount":"1225974.71","currency":"ETB"}],"list":[{"amount":"0.00","accountno":"100000000111325021","currency":"ETB"},{"amount":"4041.85","accountno":"100000000110941240","currency":"ETB","accounttypename":"Customer Incentive Account"},{"amount":"720932.86","accountno":"100000000110261011","currency":"ETB","accounttypename":"Customer E-Money Account"},{"amount":"0.00","accountno":"100000000110941232","currency":"ETB","accounttypename":"Incentive Account"},{"amount":"1000.00","accountno":"100000000111442800","currency":"ETB","accounttypename":"Customer E money Account"},{"amount":"500000.00","accountno":"100000000111121768","currency":"ETB"},{"amount":"0.00","accountno":"100000000111043129","currency":"ETB"}]}</com:Value>
                        </res:ResultParameter>
                        <res:ResultParameter>
                            <com:Key>CreditBalance</com:Key>
                            <com:Value />
                        </res:ResultParameter>
                    </res:ResultParameters>
                </res:TransactionResult>
            </res:Body>
        </api:Result>
    </soapenv:Body>
</soapenv:Envelope>

`

func BindInitTransactDDMCallBack(OriginatorConversationID, resultType, ResultCode, ResultDesc string) string {
	return fmt.Sprintf(InitTransDDmCallBack,
		OriginatorConversationID,
		resultType,
		ResultCode,
		ResultDesc,
	)
}

//nolint:all
const QueryDDMCallBack = `<?xml version='1.0' encoding='UTF-8'?>
<soapenv:Envelope xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
    <soapenv:Body>
        <api:Result xmlns:api="http://cps.huawei.com/cpsinterface/api_resultmgr" xmlns:res="http://cps.huawei.com/cpsinterface/result" xmlns:com="http://cps.huawei.com/cpsinterface/common">
            <res:Header>
                <res:Version>1.0</res:Version>
                <res:OriginatorConversationID>%v</res:OriginatorConversationID>
                <res:ConversationID>AG_20230817</res:ConversationID>
            </res:Header>
            <res:Body>
                <res:ResultType>%v</res:ResultType>
                <res:ResultCode>%v</res:ResultCode>
                <res:ResultDesc>%v</res:ResultDesc>
                <res:QueryDirectDebitMandateResult>
                    <res:DirectDebitMandateInfo>
                        <res:PayeeName>%v</res:PayeeName>
                        <res:PayerName>Wubshet Taye WMariam</res:PayerName>
                        <res:DirectDebitMandateInfo>
                            <com:PayerReferenceNumber>%v</com:PayerReferenceNumber>
                            <com:AgreedTC>1</com:AgreedTC>
                            <com:PayeeAccountName/>
                            <com:PayerAccountName/>
                            <com:FirstPaymentDate>20230817</com:FirstPaymentDate>
                            <com:Frequency>04</com:Frequency>
                            <com:StartRangeOfDays>1</com:StartRangeOfDays>
                            <com:EndRangeOfDays>31</com:EndRangeOfDays>
                            <com:MandateID>%v</com:MandateID>
                            <com:ExpiryDate>20330817</com:ExpiryDate>
                        </res:DirectDebitMandateInfo>
                    </res:DirectDebitMandateInfo>
                </res:QueryDirectDebitMandateResult>
            </res:Body>
        </api:Result>
    </soapenv:Body>
</soapenv:Envelope>

`

func BindQueryDDMCallBack(OriginatorConversationID, resultType, ResultCode, ResultDesc, PayeeName,
	PayerReferenceNumber, mandateID string) string {
	return fmt.Sprintf(QueryDDMCallBack,
		OriginatorConversationID,
		resultType,
		ResultCode,
		ResultDesc,
		PayeeName,
		PayerReferenceNumber,
		mandateID,
	)
}

const DataSync = `
<soapenv:Envelope
	xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/"
	xmlns:xsi="http://www.w3.org/2001/XMLSchema-instance">
	<soapenv:Body>
		<ns1:syncOrderRelation
			xmlns:ns1="http://www.csapi.org/schema/parlayx/data/sync/v1_0/local">
			<ns1:userID>
				<ID>251915297421</ID>
				<type>0</type>
			</ns1:userID>
			<ns1:spID>001100</ns1:spID>
			<ns1:productID>1000000423</ns1:productID>
			<ns1:serviceID>0011002000001100</ns1:serviceID>
			<ns1:serviceList>0011002000001100</ns1:serviceList>
			<ns1:updateType>1</ns1:updateType>
			<ns1:updateTime>20130723082551</ns1:updateTime>
			<ns1:updateDesc>Addition</ns1:updateDesc>
			<ns1:effectiveTime>20130723082551</ns1:effectiveTime>
			<ns1:expiryTime>20361231160000</ns1:expiryTime>
			<ns1:extensionInfo>
				<item>
					<key>accessCode</key>
					<value>20086</value>
				</item>
				<item>
					<key>chargeMode</key>
					<value>0</value>
				</item>
				<item>
					<key>MDSPSUBEXPMODE</key>
					<value>1</value>
				</item>
				<item>
					<key>objectType</key>
					<value>1</value>
				</item>
				<item>
					<key>isFreePeriod</key>
					<value>false</value>
				</item>
				<item>
					<key>payType</key>
					<value>0</value>
				</item>
				<item>
					<key>transactionID</key>
					<value>504016000001307231624304170004</value>
				</item>
				<item>
					<key>orderKey</key>
					<value>999000000000000194</value>
				</item>
				<item>
					<key>keyword</key>
					<value>sub</value>
				</item>
				<item>
					<key>cycleEndTime</key>
					<value>20130822160000</value>
				</item>
				<item>
					<key>durationOfGracePeriod</key>
					<value>-1</value>
				</item>
				<item>
					<key>serviceAvailability</key>
					<value>0</value>
				</item>
				<item>
					<key>channelID</key>
					<value>1</value>
				</item>
				<item>
					<key>TraceUniqueID</key>
					<value>504016000001307231624304170005</value>
				</item>
				<item>
					<key>operCode</key>
					<value>zh</value>
				</item>
				<item>
					<key>rentSuccess</key>
					<value>true</value>
				</item>
				<item>
					<key>try</key>
					<value>false</value>
				</item>
				<item>
					<key>shortMessage</key>
					<value>Hello world.</value>
				</item>
			</ns1:extensionInfo>
		</ns1:syncOrderRelation>
	</soapenv:Body>
</soapenv:Envelope>
`
const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

// Seed the random number generator
func init() {
	rand.Seed(uint64(time.Now().UnixNano()))
}

// GenerateRandomString generates a random string of the specified length
func GenerateRandomString(length int) string {
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}
