package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"paymentgateway/internal/constant/state"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/sony/gobreaker"
	"go.uber.org/zap"
)

type testResponse struct {
	Message string `json:"message" xml:"message"`
}

func newTestClient(handler http.Handler) (*client, string) {
	server := httptest.NewServer(handler)

	c, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		return nil, "failed to cast DefaultTransport to *http.Transport"
	}

	t := c.Clone()
	t.DialContext = func(_ context.Context, _, _ string) (net.Conn, error) {
		return nil, errors.New("should not be called")
	}

	return &client{
		client: &http.Client{
			Transport: server.Client().Transport,
			Timeout:   2 * time.Second,
		},
		log:      logit.New(zap.New(zap.L().Core(), zap.AddCaller()), logit.Options{}),
		breakers: &sync.Map{},
	}, server.URL
}

func TestDoRequestJSON_Success(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)

		_, err := io.WriteString(w, `{"message":"hello"}`)
		if err != nil {
			http.Error(w, "failed to write response", http.StatusInternalServerError)
			return
		}
	})
	c, url := newTestClient(handler)

	var resp testResponse

	httpResp, err := c.DoRequest(context.Background(), "GET", url+"/test", "application/json", nil, nil, &resp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	defer httpResp.Body.Close()

	if resp.Message != "hello" {
		t.Errorf("expected message 'hello', got '%s'", resp.Message)
	}
}

func TestDoRequestXML_Success(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/xml")
		w.WriteHeader(http.StatusOK)

		_, err := io.WriteString(w, `<testResponse><message>hi</message></testResponse>`)
		if err != nil {
			http.Error(w, "failed to write response", http.StatusInternalServerError)
			return
		}
	})
	c, url := newTestClient(handler)

	var resp testResponse

	httpResp, err := c.DoRequest(context.Background(), "GET", url, "application/xml", nil, nil, &resp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	defer httpResp.Body.Close()

	if resp.Message != "hi" {
		t.Errorf("expected message 'hi', got '%s'", resp.Message)
	}
}

func TestDoRequestWithBody(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var req testResponse
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		w.Header().Set("Content-Type", "application/json")

		err := json.NewEncoder(w).Encode(testResponse{Message: req.Message + " world"})
		if err != nil {
			http.Error(w, "failed to write response", http.StatusInternalServerError)
			return
		}
	})
	c, url := newTestClient(handler)
	body := testResponse{Message: "hello"}

	var resp testResponse

	httpResp, err := c.DoRequest(context.Background(), "POST", url, "application/json", nil, body, &resp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	defer httpResp.Body.Close()

	if resp.Message != "hello world" {
		t.Errorf("expected message 'hello world', got '%s'", resp.Message)
	}
}

func TestDoRequestServerError(t *testing.T) {
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)

		_, err := io.WriteString(w, `{"message":"fail"}`)
		if err != nil {
			http.Error(w, "failed to write response", http.StatusInternalServerError)
			return
		}
	})
	c, url := newTestClient(handler)

	var resp testResponse

	httpResp, err := c.DoRequest(context.Background(), "GET", url, "application/json", nil, nil, &resp)
	if err == nil {
		t.Fatal("expected error, got nil")
	}

	var serverErr *ServerError
	if !errors.As(err, &serverErr) {
		t.Fatalf("expected ServerError, got %T", err)
	}

	if httpResp == nil {
		t.Fatal("expected http response, got nil")
		return
	}

	defer httpResp.Body.Close()

	if resp.Message != "fail" {
		t.Errorf("expected message 'fail', got '%s'", resp.Message)
	}
}

func TestDoRequest_CircuitBreakerOpen(t *testing.T) {
	// Create a client with very low failure threshold
	c := &client{
		client: &http.Client{
			Timeout: 1 * time.Second,
		},
		log:                    logit.New(zap.New(zap.L().Core(), zap.AddCaller()), logit.Options{}),
		breakers:               &sync.Map{},
		maxConsecutiveFailures: 1, // Trip after 1 failure
		halfOpenMaxRequests:    1,
		circuteOpenPeriod:      1 * time.Second,
	}

	// Create a server that always returns 500 errors
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	// First request should fail and trip the circuit breaker
	var resp testResponse

	_, err := c.DoRequest(context.Background(), "GET", server.URL, "application/json", nil, nil, &resp)
	if err == nil {
		t.Fatal("expected error from 500 response, got nil")
	}

	// Second request should be blocked by circuit breaker
	_, err = c.DoRequest(context.Background(), "GET", server.URL, "application/json", nil, nil, &resp)
	if err == nil {
		t.Fatal("expected circuit breaker to block request, got nil error")
	}

	// Check if it's a circuit breaker open error
	if !errors.Is(err, gobreaker.ErrOpenState) {
		t.Fatalf("expected circuit breaker open error, got %T: %v", err, err)
	}
}

func TestHandleResponseUnmarshalError(t *testing.T) {
	c, _ := newTestClient(nil)
	resp := &http.Response{
		Body: io.NopCloser(bytes.NewBufferString("notjson")),
	}

	var out testResponse

	_, err := c.handleResponse(resp, "application/json", &out, nil)
	if err == nil {
		t.Error("expected unmarshal error, got nil")
	}
}

func TestHandleResponseNoResponseStruct(t *testing.T) {
	c, _ := newTestClient(nil)
	resp := &http.Response{
		Body: io.NopCloser(bytes.NewBufferString("anything")),
	}

	r, err := c.handleResponse(resp, "application/json", nil, nil)
	if err != nil {
		t.Errorf("expected nil error, got %v", err)
	}

	if r != resp {
		t.Error("expected same response to be returned")
	}
}

func TestInit(t *testing.T) {
	cfg := state.HTTPTransport{
		MaxIdleConns:        10,
		MaxIdleConnsPerHost: 5,
		Timeout:             2 * time.Second,
	}
	log := logit.New(zap.New(zap.L().Core(), zap.AddCaller()), logit.Options{})

	hc := Init(cfg, log, 20, 5, 2*time.Hour)
	if hc == nil {
		t.Fatal("expected non-nil HTTPClient")
	}
}
