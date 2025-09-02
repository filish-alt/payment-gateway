package awash

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant/model/dto/BankIntegration/awash"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"strconv"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"go.uber.org/zap"
)

type AwashClient struct {
	httpClient platform.HTTPClient
	config     state.AwashConfig
	log        logit.Logger
}

// InitAwashMock initializes and returns a new mock Awash client
func InitAwashMock(httpClient platform.HTTPClient, config state.AwashConfig,
	log logit.Logger) platform.Awash {
	return &AwashClient{
		httpClient: httpClient,
		config:     config,
		log:        log,
	}
}

// MerchantCustomerDebitRequest initiates a debit request from bank to wallet
func (a *AwashClient) MerchantCustomerDebitRequest(ctx context.Context,
	req awash.DebitRequest, _ *state.AwashConfig) (*awash.DebitResponse, error) {
	// Build request
	body := a.createDebitRequest(ctx, req)

	// Validate the request
	if err := body.Validate(); err != nil {
		a.log.Error(ctx, "invalid debit request", zap.Error(err))
		return nil, fmt.Errorf("invalid debit request: %w", err)
	}

	// Validate the config
	if err := a.config.Validate(); err != nil {
		a.log.Error(ctx, "invalid awash config", zap.Error(err))
		return nil, fmt.Errorf("invalid awash config: %w", err)
	}

	// Convert string to float64
	amount, err := strconv.ParseFloat(req.PaymentRequest.Amount, 64)
	if err != nil {
		err = fmt.Errorf("failed to parse amount %q as float64: %v", req.PaymentRequest.Amount, err)
		return nil, err
	}

	return &awash.DebitResponse{
		Amount:        amount,
		Instructions:  "Your payment was processed successfully",
		RequestID:     "REQ-20250902-987654",
		ReturnCode:    0,
		ReturnMessage: "Success",
	}, nil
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

	// Convert string to float64
	amount, err := strconv.ParseFloat(req.PaymentRequest.Amount, 64)
	if err != nil {
		fmt.Println("Error:", err)
	}

	return &awash.DebitStatusResponse{
		Amount:            amount,
		DateApproved:      time.Now().Format("2006-01-02 15:04:05"),
		DateRequested:     time.Now().Format("2006-01-02 15:04:05"),
		ExternalReference: req.PaymentRequest.ExternalReference,
		PayerPhone:        req.PaymentRequest.PayerPhone,
		ReturnCode:        0,
		ReturnMessage:     "Transaction approved successfully",
		Status:            "APPROVED",
		TransactionID:     "TXN-20250902-67890",
	}, nil
}

// CreateDebitRequest creates a debit request with proper authorization
func (a *AwashClient) createDebitRequest(_ context.Context,
	req awash.DebitRequest) *awash.DebitRequest {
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

	// Create the payment request
	paymentRequest := awash.PaymentRequest{
		PayerPhone:        req.PaymentRequest.PayerPhone,
		Reason:            req.PaymentRequest.Reason,
		Amount:            req.PaymentRequest.Amount,
		ExternalReference: req.PaymentRequest.ExternalReference,
		CallbackURL:       a.config.CallbackURL,
	}

	// Create and return the complete request
	request := &awash.DebitRequest{
		Authorization:  authorization,
		PaymentRequest: paymentRequest,
	}

	return request
}
