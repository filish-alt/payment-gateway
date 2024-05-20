package telebirr

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type TeleBirr struct {
	httpClient    platform.HTTPClient
	paymentConfig state.TLConfig
	log           logit.Logger
}

func InitTelebirrTest(
	httpClient platform.HTTPClient,
	paymentConfig state.TLConfig,
	log logit.Logger) platform.Telebirr {
	return &TeleBirr{
		httpClient:    httpClient,
		paymentConfig: paymentConfig,
		log:           log,
	}
}
func (t *TeleBirr) Encrypt(v interface{}, _ *state.TLConfig) (string, error) {
	ussdjson, err := json.Marshal(v)
	if err != nil {
		return "", errors.ErrTelebirrInvalidRequest.Wrap(err, "encrypt:")
	}

	maxEncryptBlock := 245
	inputLen := len(ussdjson)
	offset := 0
	i := 0
	out := []byte{}

	rnd := rand.Reader

	for inputLen-offset > 0 {
		var cache, data []byte

		if inputLen-offset > maxEncryptBlock {
			data = ussdjson[offset : offset+maxEncryptBlock]
		} else {
			data = ussdjson[offset:inputLen]
		}
		key, err := utils.PublicKey(t.paymentConfig.TradeWeb.PublicKey)
		if err != nil {
			return "", err
		}
		cache, err = rsa.EncryptPKCS1v15(rnd, key, data)
		if err != nil {
			return "", errors.ErrTelebirrInvalidRequest.Wrap(err, "encrypt:")
		}
		out = append(out, cache...)
		i++
		offset = i * maxEncryptBlock
	}

	s := base64.URLEncoding.EncodeToString(out)

	return s, nil
}
func (t *TeleBirr) CreateDDM(ctx context.Context, createReq telebirr.CreateDDMRequest,
	tl *state.TLConfig) (
	*telebirr.Response, error) {
	if err := createReq.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))
		return nil, err
	}
	createDDMRes := &telebirr.ResponseBody{
		Body: &telebirr.Body{
			Response: &telebirr.Response{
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
	t.CreateMandateCallBackConfirmation(ctx, createReq.ID.String(), tl)
	return createDDMRes.Body.Response, nil
}

func (t *TeleBirr) InitTransDDMRequest(ctx context.Context, initTrans telebirr.DDMInitTransDDMRequest,
	_ *state.TLConfig) (
	*telebirr.Response, error) {
	if err := initTrans.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))
		return nil, err
	}
	InitDDMRes := &telebirr.DDMInitTransactionResponse{
		Body: &telebirr.InitTransaction{
			Response: &telebirr.Response{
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

func (t *TeleBirr) CancelDDMSubscription(ctx context.Context,
	cancelReq telebirr.CancelDDMRequest, _ *state.TLConfig) (
	*telebirr.Response, error) {
	if err := cancelReq.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))
		return nil, err
	}
	res := &telebirr.ResponseBody{
		Body: &telebirr.Body{
			Response: &telebirr.Response{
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

func (t *TeleBirr) QueryDDMSubscription(ctx context.Context,
	query telebirr.QueryDDMRequest, _ *state.TLConfig) (
	*telebirr.Response, error) {
	if err := query.Validate(); err != nil {
		err := errors.ErrTelebirrInvalidRequest.Wrap(err, "All fields are required")
		t.log.Error(ctx, "All fields are required", zap.Error(err))
		return nil, err
	}
	res := &telebirr.DDMQueryResponse{
		Body: &telebirr.DDMQuery{
			Response: &telebirr.Response{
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

func (t *TeleBirr) CreateMandateCallBackConfirmation(_ context.Context,
	mandateID string, _ *state.TLConfig) {
	createDDMRes := &telebirr.ResponseBody{
		Body: &telebirr.Body{
			Result: &telebirr.Result{
				Text: "Create",
				Api:  "telebirr",
				Res:  "",
				Header: &telebirr.DDMResponseHeader{
					OriginatorConversationID: mandateID,
				},
				Body: &telebirr.ResultBody{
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

func (t *TeleBirr) InitTransCallBackConfirmation(ctx context.Context,
	paymentIntentID string, _ *state.TLConfig) {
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
		t.log.Error(ctx,
			"failed to marshal when sending createDDMResponse body callback Notification: ",
			zap.Error(err))
	}
	// Create an io.Reader from the JSON bytes using bytes.Reader
	reader := bytes.NewReader(body)
	req := httptest.NewRequest(http.MethodPost,
		fmt.Sprintf("/subscriptions/telebirrddm/callbacks/%v/init", paymentIntentID), reader)
	Response := httptest.NewRecorder()
	router.ServeHTTP(Response, req)
}

func (t *TeleBirr) PayOut(_ context.Context, req telebirr.PayOut,
	_ *state.TLConfig) (*telebirr.Response, error) {
	return &telebirr.Response{
		Header: &telebirr.DDMResponseHeader{
			OriginatorConversationID: req.ID.String(),
		},
		Body: &telebirr.DDMResponseBody{
			Text:          "text",
			ResponseCode:  "0",
			ResponseDesc:  "telebirr.success",
			ServiceStatus: "0",
		},
	}, nil
}
