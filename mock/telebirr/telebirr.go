package telebirr

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"paymentgateway/internal/constant/errors"
	bankintegration "paymentgateway/internal/constant/model/dto/bankIntegration"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type TeleBirr struct {
	httpClient    platform.HTTPClient
	paymentConfig bankintegration.TelebirrConfig
	log           logit.Logger
}

func InitTelebirrTest(
	httpClient platform.HTTPClient,
	paymentConfig bankintegration.TelebirrConfig,
	log logit.Logger) platform.Telebirr {
	return &TeleBirr{
		httpClient:    httpClient,
		paymentConfig: paymentConfig,
		log:           log,
	}
}

func (t *TeleBirr) CreateDDM(ctx context.Context, createReq bankintegration.CreateDDMRequest) (
	*bankintegration.CreateDDMResponse, error) {
	if err := createReq.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))
		return nil, err
	}
	createDDMRes := &bankintegration.DDMCreateResponse{
		Body: &bankintegration.CreateDDM{
			Response: &bankintegration.CreateDDMResponse{
				Text:   "Create",
				Api:    "telebirr",
				Res:    "",
				Header: &bankintegration.DDMResponseHeader{},
				Body: &bankintegration.DDMResponseBody{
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

func (t *TeleBirr) InitTransDDMRequest(ctx context.Context, initTrans bankintegration.DDMInitTransDDMRequest) (
	*bankintegration.InitTransactionResponse, error) {
	if err := initTrans.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))
		return nil, err
	}
	InitDDMRes := &bankintegration.DDMInitTransactionResponse{
		Body: &bankintegration.InitTransaction{
			Response: &bankintegration.InitTransactionResponse{
				Text:   "Init transaction",
				Api:    "telebirr",
				Res:    "",
				Header: &bankintegration.DDMResponseHeader{},
				Body: &bankintegration.DDMResponseBody{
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

func (t *TeleBirr) CancelDDMSubscription(ctx context.Context, cancelReq bankintegration.CancelDDMRequest) (
	*bankintegration.CancelResponse, error) {
	if err := cancelReq.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))
		return nil, err
	}
	res := &bankintegration.DDMCancelResponse{
		Body: &bankintegration.DDMCancelBody{
			Response: &bankintegration.CancelResponse{
				Text:   "cancel Subscription",
				Api:    "telebirr",
				Res:    "",
				Header: &bankintegration.DDMResponseHeader{},
				Body: &bankintegration.DDMResponseBody{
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

func (t *TeleBirr) QueryDDMSubscription(ctx context.Context, query bankintegration.QueryDDMRequest) (
	*bankintegration.QueryResponse, error) {
	if err := query.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))
		return nil, err
	}
	res := &bankintegration.DDMQueryResponse{
		Body: &bankintegration.DDMQuery{
			Response: &bankintegration.QueryResponse{
				Text:   "",
				Api:    "telebirr",
				Res:    "",
				Header: &bankintegration.DDMResponseHeader{},
				Body: &bankintegration.DDMResponseBody{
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
	createDDMRes := &bankintegration.DDMCreateResponse{
		Body: &bankintegration.CreateDDM{
			Result: &bankintegration.CreateDDMResult{
				Text: "Create",
				Api:  "telebirr",
				Res:  "",
				Header: &bankintegration.DDMResponseHeader{
					OriginatorConversationID: mandateID,
				},
				Body: &bankintegration.CreateDDMResultBody{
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
	InitDDMRes := &bankintegration.DDMInitTransactionResponse{
		Body: &bankintegration.InitTransaction{
			Result: &bankintegration.InitTransactionResult{
				Text: "Create",
				Api:  "telebirr",
				Res:  "",
				Header: &bankintegration.DDMResponseHeader{
					OriginatorConversationID: paymentIntentID,
				},
				Body: &bankintegration.InitTransactionResultBody{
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
