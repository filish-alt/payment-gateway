package httpclient

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"net/http"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"sync"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/sony/gobreaker"
	"go.uber.org/zap"
)

// ServerError represents a 5xx server error
type ServerError struct {
	StatusCode int
}

func (e *ServerError) Error() string {
	return fmt.Sprintf("server error: %d", e.StatusCode)
}

// CircuitBreakerError represents a circuit breaker state error
type CircuitBreakerError struct {
	Host  string
	State string
}

func (e *CircuitBreakerError) Error() string {
	return fmt.Sprintf("circuit breaker for host %s is %s", e.Host, e.State)
}

type client struct {
	client                 *http.Client
	log                    logit.Logger
	breakers               *sync.Map     // Key: host (string), Value: *gobreaker.CircuitBreaker
	maxConsecutiveFailures uint32        // Trip after 20 consecutive failures
	halfOpenMaxRequests    uint32        // Allow 5 requests in half-open state
	circuteOpenPeriod      time.Duration // Time in open state before allowing retries
}

func Init(clientconfig state.HTTPTransport,
	log logit.Logger,
	maxConsecutiveFailures,
	halfOpenMaxRequests uint32,
	circuteOpenPeriod time.Duration) platform.HTTPClient {
	t := http.DefaultTransport.(*http.Transport).Clone() //nolint: all
	t.MaxIdleConns = clientconfig.MaxIdleConns
	t.MaxConnsPerHost = clientconfig.MaxIdleConns
	t.MaxIdleConnsPerHost = clientconfig.MaxIdleConnsPerHost
	t.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:all

	return &client{
		client: &http.Client{
			Transport: t,
			Timeout:   clientconfig.Timeout,
		},
		log:                    log,
		breakers:               &sync.Map{},
		maxConsecutiveFailures: maxConsecutiveFailures,
		halfOpenMaxRequests:    halfOpenMaxRequests,
		circuteOpenPeriod:      circuteOpenPeriod,
	}
}

// getOrCreateBreaker retrieves or creates a circuit breaker for a host
func (c *client) getOrCreateBreaker(ctx context.Context, host string) *gobreaker.CircuitBreaker {
	if cb, ok := c.breakers.Load(host); ok {
		return cb.(*gobreaker.CircuitBreaker) //nolint:errcheck
	}

	settings := gobreaker.Settings{
		Name:        host,
		MaxRequests: c.halfOpenMaxRequests, // Allow 5 requests in half-open state
		Interval:    0,                     // No automatic reset interval
		Timeout:     c.circuteOpenPeriod,   // Time in open state before allowing retries
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			return counts.ConsecutiveFailures > c.maxConsecutiveFailures // Trip after 20 consecutive failures
		},
		OnStateChange: func(name string, from, to gobreaker.State) {
			c.log.Info(ctx,
				"circuit breaker state changed",
				zap.String("host", name),
				zap.String("from", from.String()),
				zap.String("to", to.String()),
			)
		},
	}

	cb := gobreaker.NewCircuitBreaker(settings)
	c.breakers.Store(host, cb)

	return cb
}

// CheckHealth checks if the circuit breaker for a given host is open
func (c *client) CheckHealth(ctx context.Context, host string) error {
	cb := c.getOrCreateBreaker(ctx, host)
	if cb.State() == gobreaker.StateOpen {
		return &CircuitBreakerError{
			Host:  host,
			State: "open",
		}
	}

	return nil
}

func (c *client) DoRequest(
	ctx context.Context,
	method,
	url string,
	contentTypeAccept string,
	modifyRequest func(*http.Request),
	body interface{},
	response interface{},
) (*http.Response, error) {
	// Convert body to []byte
	var reqBody []byte

	if body != nil {
		var ok bool

		reqBody, ok = body.([]byte)
		if !ok {
			jsonBody, err := json.Marshal(body)
			if err != nil {
				return nil, err
			}

			reqBody = jsonBody
		}
	}
	// Create a new request object
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(reqBody))
	if err != nil {
		return nil, err
	}
	// Set headers
	if modifyRequest != nil {
		modifyRequest(req)
	}

	if len(req.Header["Content-Type"]) < 1 {
		req.Header.Set("Content-Type", "application/json")
	}
	// Get circuit breaker for host
	host := req.URL.String()
	cb := c.getOrCreateBreaker(ctx, host)

	var resp *http.Response

	breakerResp, breakerErr := cb.Execute(func() (interface{}, error) {
		// Perform HTTP request
		r, err := c.client.Do(req)
		if err != nil {
			return r, err
		}

		// Treat 5xx responses as errors for circuit breaker
		if r.StatusCode >= 500 {
			return r, &ServerError{StatusCode: r.StatusCode}
		}

		return r, nil
	})

	// Handle circuit breaker results
	switch {
	case breakerErr != nil:
		if serverErr, ok := breakerErr.(*ServerError); ok {
			// Server error with valid response
			resp, ok = breakerResp.(*http.Response)
			if !ok {
				c.log.Error(ctx, "unexpected response type from circuit breaker",
					zap.String("host", host),
					zap.Error(breakerErr),
				)

				return nil, fmt.Errorf("unexpected response type from circuit breaker: %w", breakerErr)
			}

			return c.handleResponse(resp, contentTypeAccept, response, serverErr)
		}
		// Circuit breaker open or other errors
		return nil, breakerErr
	default:
		// Successful request
		resp, ok := breakerResp.(*http.Response)
		if !ok {
			c.log.Error(ctx, "unexpected response type from circuit breaker",
				zap.String("host", host),
				zap.Error(breakerErr),
			)

			return nil, fmt.Errorf("unexpected response type from circuit breaker: %w", breakerErr)
		}

		return c.handleResponse(resp, contentTypeAccept, response, nil)
	}
}

// handleResponse processes the HTTP response (body reading and unmarshaling)
func (c *client) handleResponse(
	resp *http.Response,
	contentTypeAccept string,
	response interface{},
	cbErr error,
) (*http.Response, error) {
	// Early return if no response processing needed
	if response == nil {
		return resp, cbErr
	}

	// Capture response body
	var responseBodyBuffer bytes.Buffer

	teeReader := io.TeeReader(resp.Body, &responseBodyBuffer)

	respBody, err := io.ReadAll(teeReader)
	if err != nil {
		resp.Body.Close()
		return nil, err
	}

	resp.Body = io.NopCloser(&responseBodyBuffer)

	// Unmarshal based on content type
	var unmarshalErr error

	switch contentTypeAccept {
	case "text/json", "", "application/json":
		unmarshalErr = json.Unmarshal(respBody, response)
	default:
		unmarshalErr = xml.Unmarshal(respBody, response)
	}

	// Prioritize errors: circuit breaker error > unmarshal error
	if cbErr != nil {
		return resp, cbErr
	}

	return resp, unmarshalErr
}
