package awash

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"paymentgateway/internal/constant/model/dto/BankIntegration/awash"
	"paymentgateway/internal/constant/state"

	"go.uber.org/zap"
)

// MerchantCustomerDebitRequest initiates a debit request from bank to wallet
func (a *AwashClient) MerchantCustomerDebitRequest(ctx context.Context,
	req awash.DebitRequest, providerConfig *state.AwashConfig) (*awash.DebitResponse, error) {
	// Default to client config if none provided
	if providerConfig == nil {
		providerConfig = &a.config
	}

	// Build request
	body := a.createDebitRequest(ctx, req, providerConfig)

	// Validate the request
	if err := body.Validate(); err != nil {
		a.log.Error(ctx, "invalid debit request", zap.Error(err))
		return nil, fmt.Errorf("invalid debit request: %w", err)
	}

	// Validate the config
	if err := providerConfig.Validate(); err != nil {
		a.log.Error(ctx, "invalid awash config", zap.Error(err))
		return nil, fmt.Errorf("invalid awash config: %w", err)
	}

	a.log.Info(ctx, "initiating merchant customer debit request",
		zap.String("request_id", req.Authorization.RequestID),
		zap.String("payer_phone", req.PaymentRequest.PayerPhone),
		zap.String("amount", req.PaymentRequest.Amount),
		zap.String("external_reference", req.PaymentRequest.ExternalReference),
	)

	var response awash.DebitResponse

	// Make the HTTP request
	resp, err := a.httpClient.DoRequest(
		ctx,
		http.MethodPost,
		providerConfig.GetDebitRequestURL(),
		"application/json",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("Accept", "application/json")
		},
		body,
		&response,
	)
	if err != nil {
		a.log.Error(ctx, "failed to send debit request", zap.Error(err))
		return nil, fmt.Errorf("failed to send debit request: %w", err)
	}

	defer func() {
		if resp != nil && resp.Body != nil {
			if closeErr := resp.Body.Close(); closeErr != nil {
				a.log.Error(ctx, "failed to close response body", zap.Error(closeErr))
			}
		}
	}()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		a.log.Error(ctx, "debit request failed with non-OK status",
			zap.Int("status_code", resp.StatusCode),
			zap.String("request_id", req.Authorization.RequestID))

		return nil, fmt.Errorf("debit request failed with status %d", resp.StatusCode)
	}

	// Log the response
	a.log.Info(ctx, "debit request completed",
		zap.String("request_id", req.Authorization.RequestID),
		zap.Int("return_code", response.ReturnCode),
		zap.String("return_message", response.ReturnMessage),
		zap.Float64("amount", response.Amount),
	)

	// Check if the request was successful
	if !response.IsSuccess() {
		a.log.Error(ctx, "debit request failed",
			zap.String("request_id", req.Authorization.RequestID),
			zap.Int("return_code", response.ReturnCode),
			zap.String("return_message", response.ReturnMessage))

		return &response, fmt.Errorf("debit request failed: %s", response.GetErrorMessage())
	}

	return &response, nil
}

// MerchantCustomerDebitStatus checks the status of a debit transaction
func (a *AwashClient) MerchantCustomerDebitStatus(ctx context.Context,
	req awash.DebitStatusRequest) (*awash.DebitStatusResponse, error) {
	// Validate the request
	if err := req.Validate(); err != nil {
		a.log.Error(ctx, "invalid debit status request", zap.Error(err))
		return nil, fmt.Errorf("invalid debit status request: %w", err)
	}

	// Validate the config
	if err := a.config.Validate(); err != nil {
		a.log.Error(ctx, "invalid awash config", zap.Error(err))
		return nil, fmt.Errorf("invalid awash config: %w", err)
	}

	a.log.Info(ctx, "checking debit status",
		zap.String("request_id", req.Authorization.RequestID),
		zap.String("external_reference", req.PaymentRequest.ExternalReference),
	)

	body, err := a.CreateDebitStatusRequest(ctx, req.PaymentRequest.ExternalReference)
	if err != nil {
		a.log.Error(ctx, "failed to create debit status request", zap.Error(err))
		return nil, fmt.Errorf("failed to create debit status request: %w", err)
	}

	var response awash.DebitStatusResponse

	// Make the HTTP request
	resp, err := a.httpClient.DoRequest(
		ctx,
		http.MethodPost,
		a.config.GetDebitStatusURL(),
		"application/json",
		func(r *http.Request) {
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("Accept", "application/json")
		},
		body,
		&response,
	)
	if err != nil {
		a.log.Error(ctx, "failed to send debit status request", zap.Error(err))
		return nil, fmt.Errorf("failed to send debit status request: %w", err)
	}

	defer func() {
		if resp != nil && resp.Body != nil {
			if closeErr := resp.Body.Close(); closeErr != nil {
				a.log.Error(ctx, "failed to close response body", zap.Error(closeErr))
			}
		}
	}()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		a.log.Error(ctx, "debit status request failed with non-OK status",
			zap.Int("status_code", resp.StatusCode),
			zap.String("request_id", req.Authorization.RequestID))

		return nil, fmt.Errorf("debit status request failed with status %d", resp.StatusCode)
	}

	// Log the response
	a.log.Info(ctx, "debit status request completed",
		zap.String("request_id", req.Authorization.RequestID),
		zap.Int("return_code", response.ReturnCode),
		zap.String("return_message", response.ReturnMessage),
		zap.String("status", response.Status),
		zap.String("transaction_id", response.TransactionID),
	)

	// Check if the request was successful
	if !response.IsSuccess() {
		a.log.Error(ctx, "debit status request failed",
			zap.String("request_id", req.Authorization.RequestID),
			zap.Int("return_code", response.ReturnCode),
			zap.String("return_message", response.ReturnMessage))

		return &response, fmt.Errorf("debit status request failed: %s", response.GetErrorMessage())
	}

	return &response, nil
}

// CreateDebitRequest creates a debit request with proper authorization
func (a *AwashClient) createDebitRequest(_ context.Context,
	req awash.DebitRequest, config *state.AwashConfig) *awash.DebitRequest {
	// Generate a unique request ID using UnixNano to avoid collisions
	requestID := fmt.Sprintf("AWPEEU-%d", time.Now().UnixNano())

	// Generate the signature
	signature := awash.GenerateSignature(config.Password, requestID)

	// Create the authorization
	authorization := awash.Authorization{
		MerchantCode:       config.MerchantCode,
		MerchantTillNumber: config.MerchantTill,
		RequestID:          requestID,
		RequestSignature:   signature,
	}

	// Create the payment request
	paymentRequest := awash.PaymentRequest{
		PayerPhone:        req.PaymentRequest.PayerPhone,
		Reason:            req.PaymentRequest.Reason,
		Amount:            req.PaymentRequest.Amount,
		ExternalReference: req.PaymentRequest.ExternalReference,
		CallbackURL:       config.CallbackURL,
	}

	// Create and return the complete request
	request := &awash.DebitRequest{
		Authorization:  authorization,
		PaymentRequest: paymentRequest,
	}

	return request
}

// CreateDebitStatusRequest creates a status request for checking transaction status
func (a *AwashClient) CreateDebitStatusRequest(ctx context.Context,
	externalReference string) (*awash.DebitStatusRequest, error) {
	// Generate a unique request ID using UnixNano to avoid collisions
	requestID := fmt.Sprintf("AWPEEU-%d", time.Now().UnixNano())

	// Generate the signature
	signature := awash.GenerateSignature(a.config.Password, requestID)

	// Create the authorization
	authorization := awash.Authorization{
		MerchantCode:       a.config.MerchantCode,
		MerchantTillNumber: a.config.MerchantTill,
		RequestID:          requestID,
		RequestSignature:   signature,
	}

	// Create the payment request (only external reference is needed for status check)
	paymentRequest := awash.PaymentRequest{
		ExternalReference: externalReference,
	}

	// Create and return the complete request
	request := &awash.DebitStatusRequest{
		Authorization:  authorization,
		PaymentRequest: paymentRequest,
	}

	return request, nil
}

// ParseDebitCallback parses and validates an incoming callback request from Awash
func (a *AwashClient) ParseDebitCallback(r *http.Request) (*awash.CallbackPayload, error) {
	var callback awash.CallbackPayload

	if err := json.NewDecoder(r.Body).Decode(&callback); err != nil {
		return nil, fmt.Errorf("failed to decode callback payload: %w", err)
	}

	// Log the callback for debugging
	a.log.Info(context.Background(), "received debit callback",
		zap.String("transaction_id", callback.TransactionID),
		zap.String("external_reference", callback.ExternalReference),
		zap.String("status", callback.Status),
		zap.Float64("amount", callback.Amount),
		zap.Int("return_code", callback.ReturnCode),
	)

	return &callback, nil
}
