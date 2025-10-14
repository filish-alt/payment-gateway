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
	// Configure TLS with proper security settings
	t.TLSClientConfig = &tls.Config{
		// InsecureSkipVerify should NEVER be true in production
		InsecureSkipVerify:       false,
		MinVersion:               tls.VersionTLS12,
		PreferServerCipherSuites: true,
		CipherSuites: []uint16{
			tls.TLS_ECDHE_RSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_ECDSA_WITH_AES_256_GCM_SHA384,
			tls.TLS_ECDHE_RSA_WITH_CHACHA20_POLY1305,
			tls.TLS_ECDHE_ECDSA_WITH_CHACHA20_POLY1305,
		},
	}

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
		cbInstance := cb.(*gobreaker.CircuitBreaker) //nolint:errcheck
		c.log.Warn(ctx, "using existing circuit breaker for host",
			zap.String("host", host),
			zap.String("current_state", cbInstance.State().String()),
			zap.Uint32("total_requests", cbInstance.Counts().Requests),
			zap.Uint32("consecutive_failures", cbInstance.Counts().ConsecutiveFailures),
		)

		return cbInstance
	}

	c.log.Info(ctx, "creating new circuit breaker for host",
		zap.String("host", host),
		zap.Uint32("max_consecutive_failures", c.maxConsecutiveFailures),
		zap.Uint32("half_open_max_requests", c.halfOpenMaxRequests),
		zap.Duration("open_period", c.circuteOpenPeriod),
	)

	settings := gobreaker.Settings{
		Name:        host,
		MaxRequests: c.halfOpenMaxRequests, // Allow 5 requests in half-open state
		Interval:    0,                     // No automatic reset interval
		Timeout:     c.circuteOpenPeriod,   // Time in open state before allowing retries
		ReadyToTrip: func(counts gobreaker.Counts) bool {
			isTripped := counts.ConsecutiveFailures > c.maxConsecutiveFailures
			c.log.Warn(ctx, "circuit breaker trip evaluation",
				zap.String("host", host),
				zap.Uint32("consecutive_failures", counts.ConsecutiveFailures),
				zap.Uint32("max_failures_threshold", c.maxConsecutiveFailures),
				zap.Bool("will_trip", isTripped),
				zap.Uint32("total_requests", counts.Requests),
				zap.Uint32("total_successes", counts.TotalSuccesses),
				zap.Uint32("total_failures", counts.TotalFailures),
			)

			return isTripped
		},
		OnStateChange: func(name string, from, to gobreaker.State) {
			c.log.Info(ctx,
				"circuit breaker state changed",
				zap.String("host", name),
				zap.String("from", from.String()),
				zap.String("to", to.String()),
				zap.Time("changed_at", time.Now()),
			)
		},
	}

	cb := gobreaker.NewCircuitBreaker(settings)
	c.breakers.Store(host, cb)

	c.log.Info(ctx, "circuit breaker created successfully",
		zap.String("host", host),
		zap.String("initial_state", cb.State().String()),
	)

	return cb
}

// CheckHealth checks if the circuit breaker for a given host is open
func (c *client) CheckHealth(ctx context.Context, host string) error {
	c.log.Warn(ctx, "performing circuit breaker health check",
		zap.String("host", host),
	)

	cb := c.getOrCreateBreaker(ctx, host)
	currentState := cb.State()
	counts := cb.Counts()

	c.log.Warn(ctx, "circuit breaker health check details",
		zap.String("host", host),
		zap.String("current_state", currentState.String()),
		zap.Uint32("total_requests", counts.Requests),
		zap.Uint32("consecutive_failures", counts.ConsecutiveFailures),
		zap.Uint32("total_successes", counts.TotalSuccesses),
		zap.Uint32("total_failures", counts.TotalFailures),
	)

	if currentState == gobreaker.StateOpen {
		c.log.Warn(ctx, "circuit breaker health check failed - circuit is OPEN",
			zap.String("host", host),
			zap.Uint32("consecutive_failures", counts.ConsecutiveFailures),
			zap.Uint32("failure_threshold", c.maxConsecutiveFailures),
		)

		return &CircuitBreakerError{
			Host:  host,
			State: "open",
		}
	}

	c.log.Warn(ctx, "circuit breaker health check passed",
		zap.String("host", host),
		zap.String("state", currentState.String()),
	)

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

	// Log request details and circuit breaker state before execution
	c.log.Warn(ctx, "starting HTTP request with circuit breaker",
		zap.String("method", method),
		zap.String("url", url),
		zap.String("host", host),
		zap.String("circuit_breaker_state", cb.State().String()),
		zap.Uint32("cb_total_requests", cb.Counts().Requests),
		zap.Uint32("cb_consecutive_failures", cb.Counts().ConsecutiveFailures),
		zap.Uint32("cb_total_successes", cb.Counts().TotalSuccesses),
		zap.Uint32("cb_total_failures", cb.Counts().TotalFailures),
	)

	var resp *http.Response

	breakerResp, breakerErr := cb.Execute(func() (interface{}, error) {
		c.log.Warn(ctx, "executing HTTP request through circuit breaker",
			zap.String("host", host),
			zap.String("method", method),
			zap.String("url", url),
		)

		// Perform HTTP request
		r, err := c.client.Do(req)
		if err != nil {
			c.log.Error(ctx, "HTTP request failed",
				zap.String("host", host),
				zap.String("method", method),
				zap.String("url", url),
				zap.Error(err),
			)

			return r, err
		}

		c.log.Warn(ctx, "HTTP request completed",
			zap.String("host", host),
			zap.String("method", method),
			zap.String("url", url),
			zap.Int("status_code", r.StatusCode),
		)

		// Treat 5xx responses as errors for circuit breaker
		if r.StatusCode >= 500 {
			c.log.Warn(ctx, "server error response - circuit breaker will count as failure",
				zap.String("host", host),
				zap.String("method", method),
				zap.String("url", url),
				zap.Int("status_code", r.StatusCode),
			)

			return r, &ServerError{StatusCode: r.StatusCode}
		}

		c.log.Warn(ctx, "HTTP request successful - circuit breaker will count as success",
			zap.String("host", host),
			zap.Int("status_code", r.StatusCode),
		)

		return r, nil
	})

	// Log circuit breaker execution completion
	c.log.Warn(ctx, "circuit breaker execution completed",
		zap.String("host", host),
		zap.String("method", method),
		zap.String("url", url),
		zap.Bool("has_error", breakerErr != nil),
		zap.String("cb_state_after", cb.State().String()),
		zap.Uint32("cb_requests_after", cb.Counts().Requests),
		zap.Uint32("cb_consecutive_failures_after", cb.Counts().ConsecutiveFailures),
	)

	// Handle circuit breaker results
	switch {
	case breakerErr != nil:
		if serverErr, ok := breakerErr.(*ServerError); ok {
			// Server error with valid response
			c.log.Warn(ctx, "circuit breaker executed with server error",
				zap.String("host", host),
				zap.String("method", method),
				zap.String("url", url),
				zap.Int("status_code", serverErr.StatusCode),
				zap.String("cb_state", cb.State().String()),
				zap.Uint32("cb_consecutive_failures", cb.Counts().ConsecutiveFailures),
			)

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
		c.log.Error(ctx, "circuit breaker execution failed",
			zap.String("host", host),
			zap.String("method", method),
			zap.String("url", url),
			zap.String("cb_state", cb.State().String()),
			zap.Error(breakerErr),
			zap.Uint32("cb_consecutive_failures", cb.Counts().ConsecutiveFailures),
			zap.Uint32("cb_total_failures", cb.Counts().TotalFailures),
		)

		return nil, breakerErr
	default:
		// Successful request
		c.log.Warn(ctx, "circuit breaker executed successfully",
			zap.String("host", host),
			zap.String("method", method),
			zap.String("url", url),
			zap.String("cb_state", cb.State().String()),
			zap.Uint32("cb_total_successes", cb.Counts().TotalSuccesses),
		)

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
