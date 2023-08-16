package telebirr

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type TeleBirr struct {
	httpClient    platform.HTTPClient
	paymentConfig telebirr.TelebirrConfig
	log           logit.Logger
}

func InitTelebirrTest(
	httpClient platform.HTTPClient,
	paymentConfig telebirr.TelebirrConfig,
	log logit.Logger) platform.Telebirr {
	return &TeleBirr{
		httpClient:    httpClient,
		paymentConfig: paymentConfig,
		log:           log,
	}
}

func (t *TeleBirr) CreateDDM(ctx context.Context, createReq telebirr.CreateDDMRequest) (
	*telebirr.CreateDDMResponse, error) {
	if err := createReq.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))
		return nil, err
	}
	createDDMRes := &telebirr.DDMCreateResponse{
		Body: &telebirr.CreateDDM{
			Response: &telebirr.CreateDDMResponse{
				Text:   "Create",
				Api:    "telebirr",
				Res:    "",
				Header: &telebirr.DDMResponseHeader{},
				Body: &telebirr.DDMResponseBody{
					Text:          "",
					ResponseCode:  "0",
					ResponseDesc:  "Successfully Created mandate",
					ServiceStatus: "Active",
				},
			},
		},
	}
	t.CreateMandateCallBackConfirmation(ctx, createReq.ID.String())
	return createDDMRes.Body.Response, nil
}

func (t *TeleBirr) InitTransDDMRequest(ctx context.Context, initTrans telebirr.DDMInitTransDDMRequest) (
	*telebirr.InitTransactionResponse, error) {
	if err := initTrans.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))
		return nil, err
	}
	InitDDMRes := &telebirr.DDMInitTransactionResponse{
		Body: &telebirr.InitTransaction{
			Response: &telebirr.InitTransactionResponse{
				Text:   "Init transaction",
				Api:    "telebirr",
				Res:    "",
				Header: &telebirr.DDMResponseHeader{},
				Body: &telebirr.DDMResponseBody{
					Text:          "",
					ResponseCode:  "0",
					ResponseDesc:  "Successfully Complet payment",
					ServiceStatus: "Active",
				},
			},
		},
	}
	return InitDDMRes.Body.Response, nil
}

func (t *TeleBirr) CancelDDMSubscription(ctx context.Context, cancelReq telebirr.CancelDDMRequest) (
	*telebirr.CancelResponse, error) {
	if err := cancelReq.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))
		return nil, err
	}
	res := &telebirr.DDMCancelResponse{
		Body: &telebirr.DDMCancelBody{
			Response: &telebirr.CancelResponse{
				Text:   "cancel Subscription",
				Api:    "telebirr",
				Res:    "",
				Header: &telebirr.DDMResponseHeader{},
				Body: &telebirr.DDMResponseBody{
					Text:          "",
					ResponseCode:  "0",
					ResponseDesc:  "Successfully Cancel Subscription",
					ServiceStatus: "Active",
				},
			},
		},
	}

	return res.Body.Response, nil
}

func (t *TeleBirr) QueryDDMSubscription(ctx context.Context, query telebirr.QueryDDMRequest) (*telebirr.QueryResponse, error) {
	if err := query.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))
		return nil, err
	}
	res := &telebirr.DDMQueryResponse{
		Body: &telebirr.DDMQuery{
			Response: &telebirr.QueryResponse{
				Text:   "",
				Api:    "telebirr",
				Res:    "",
				Header: &telebirr.DDMResponseHeader{},
				Body: &telebirr.DDMResponseBody{
					Text:          "",
					ResponseCode:  "0",
					ResponseDesc:  "Successfully Complete payment",
					ServiceStatus: "Active",
				},
			},
		},
	}
	return res.Body.Response, nil
}

func (t *TeleBirr) CreateMandateCallBackConfirmation(ctx context.Context, mandateID string) {
	createDDMRes := &telebirr.DDMCreateResponse{
		Body: &telebirr.CreateDDM{
			Result: &telebirr.CreateDDMResult{
				Text: "Create",
				Api:  "telebirr",
				Res:  "",
				Header: &telebirr.DDMResponseHeader{
					OriginatorConversationID: mandateID,
				},
				Body: &telebirr.CreateDDMResultBody{
					Text:       "Success",
					ResultType: "telebirr.DDMResult",
					ResultCode: "0",
					ResultDesc: "Test successful",
				},
			},
		},
	}
	router := gin.Default()
	body, err := json.Marshal(createDDMRes)
	if err != nil {
		panic("failed to marshal when sending createDDMResponse body callback Notification: " + err.Error())
	}
	// Create an io.Reader from the JSON bytes using bytes.Reader
	reader := bytes.NewReader(body)
	req := httptest.NewRequest(http.MethodPost,
		fmt.Sprintf("/v2/subscriptions/telebirrddm/callbacks/%v/create", mandateID), reader)
	Response := httptest.NewRecorder()
	router.ServeHTTP(Response, req)
}

func (t *TeleBirr) InitTransCallBackConfirmation(ctx context.Context, paymentIntentID string) {
	InitDDMRes := &telebirr.DDMInitTransactionResponse{
		Body: &telebirr.InitTransaction{
			Result: &telebirr.InitTransactionResult{
				Text: "Create",
				Api:  "telebirr",
				Res:  "",
				Header: &telebirr.DDMResponseHeader{
					OriginatorConversationID: paymentIntentID,
				},
				Body: &telebirr.InitTransactionResultBody{
					Text:       "Success",
					ResultType: "telebirr.DDMResult",
					ResultCode: "0",
					ResultDesc: "Test successful",
				},
			},
		},
	}
	router := gin.Default()
	body, err := json.Marshal(InitDDMRes)
	if err != nil {
		panic("failed to marshal when sending createDDMResponse body callback Notification: " + err.Error())
	}
	// Create an io.Reader from the JSON bytes using bytes.Reader
	reader := bytes.NewReader(body)
	req := httptest.NewRequest(http.MethodPost,
		fmt.Sprintf("/subscriptions/telebirrddm/callbacks/%v/init", paymentIntentID), reader)
	Response := httptest.NewRecorder()
	router.ServeHTTP(Response, req)
}
