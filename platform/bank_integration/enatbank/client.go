package enatbank

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	dto "paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
	"time"

	"github.com/shopspring/decimal"
)

type enatBank struct {
	httpclient    platform.HttpClient
	errorsp       platform.Errors
	paymentConfig *EnatBankConfig
	log           logger.Logger
}
type EnatBankConfig struct {
	MerchantCode string
	//SourceAccount            string
	BaseURL                  string
	TransactionAuthorization string
	CashoutAuthorization     string
	SignKey                  string
	HMAC                     string
}
type SubscriptionRequest struct {
	PhoneNumber      string          `json:"phone_number"`
	SubscriptionID   string          `json:"subscription_id"`
	MerchantCode     string          `json:"merchant_code"`
	ConversationID   string          `json:"conversation_id"`
	Frequency        string          `json:"frequency"`
	Amount           decimal.Decimal `json:"amount"`
	Currency         string          `json:"currency"`
	RequestDateTime  string          `json:"requestdatetime"`
	Remark           string          `json:"remark"`
	ReturnURL        string          `json:"return_url"`
	ServiceCode      string          `json:"service_code"`
	NumberOfDays     string          `json:"noofdays"`
	SubscriptionType string          `json:"subscription_type"`
	EffectiveDate    time.Time       `json:"effective_date"`
	NumberOfCycles   int             `json:"numberofcycles"`
}
type EnatBankSubscriptionRespone struct {
	URL              string `json:"url"`
	ErrorCode        int    `json:"error_code"`
	ErrorDescription string `json:"error_desc"`
}

func (e *enatBank) CreateMandate(ctx context.Context, param SubscriptionRequest) (*EnatBankSubscriptionRespone, error) {
	payload, err := json.Marshal(param)
	if err != nil {
		return nil, e.errorsp.WrapError(ctx, e.log, dto.ErrorParams{
			Error:    err,
			Msg:      "unable to send create DDM request to Enat Bank Subscription",
			ErrType:  dto.ErrEnatBankConn,
			LogLevel: dto.ERROR,
		})
	}
	createMandateRes := &EnatBankSubscriptionRespone{}
	if err := e.httpclient.DoRequest(
		ctx,
		http.MethodPost,
		fmt.Sprintf("%s/%s", e.paymentConfig.BaseURL, "enatbillapi/PGSubscriptionRequest.aspx"),
		"",
		func(r *http.Request) {
			r.Header.Add("Authorization", e.paymentConfig.TransactionAuthorization)
			r.Header.Set("Content-Type", "application/json")
			r.Header["HMAC"] = []string{e.paymentConfig.HMAC}
			r.Header["MCODE"] = []string{e.paymentConfig.MerchantCode}
			r.Header.Set("Authorization", e.paymentConfig.CashoutAuthorization)
		},
		payload,
		createMandateRes,
		nil,
	); err != nil {
		return nil, e.errorsp.WrapError(ctx, e.log, dto.ErrorParams{
			Error:    err,
			Msg:      "unable to send create DDM request",
			ErrType:  dto.ErrTelebirrConn,
			LogLevel: dto.ERROR,
		})
	}
	return createMandateRes, nil
}
