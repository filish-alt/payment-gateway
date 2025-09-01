package awash

import (
	"context"
	"fmt"
	"time"

	"paymentgateway/internal/constant/model/dto/BankIntegration/awash"
	"paymentgateway/internal/constant/state"

	"go.uber.org/zap"
)

// Helper functions for the Awash package

// ProcessCallback processes the callback payload from Jupiter
func (a *AwashClient) ProcessCallback(ctx context.Context, callbackPayload awash.CallbackPayload) error {
	a.log.Info(ctx, "processing callback from Jupiter",
		zap.String("transaction_id", callbackPayload.TransactionID),
		zap.String("external_reference", callbackPayload.ExternalReference),
		zap.String("status", callbackPayload.Status),
		zap.Float64("amount", callbackPayload.Amount),
		zap.String("payer_phone", callbackPayload.PayerPhone),
	)

	// Check if the callback indicates success
	if callbackPayload.ReturnCode != 0 {
		a.log.Error(ctx, "callback indicates failure",
			zap.String("transaction_id", callbackPayload.TransactionID),
			zap.Int("return_code", callbackPayload.ReturnCode),
			zap.String("return_message", callbackPayload.ReturnMessage))
		return fmt.Errorf("callback indicates failure: %s", callbackPayload.ReturnMessage)
	}

	// Check if the transaction was approved
	if !callbackPayload.IsApproved() {
		a.log.Warn(ctx, "callback indicates transaction not approved",
			zap.String("transaction_id", callbackPayload.TransactionID),
			zap.String("status", callbackPayload.Status))
		return fmt.Errorf("transaction not approved, status: %s", callbackPayload.Status)
	}

	// Log successful callback
	a.log.Info(ctx, "callback processed successfully",
		zap.String("transaction_id", callbackPayload.TransactionID),
		zap.String("external_reference", callbackPayload.ExternalReference),
		zap.String("status", callbackPayload.Status),
		zap.String("date_approved", callbackPayload.DateApproved),
	)

	// Here you would typically:
	// 1. Update your database with the transaction status
	// 2. Notify other parts of your system
	// 3. Process the successful payment
	// 4. Send confirmation to the customer

	return nil
}

// ValidateCallbackPayload validates the callback payload from Jupiter
func ValidateCallbackPayload(payload awash.CallbackPayload) error {
	if payload.TransactionID == "" {
		return fmt.Errorf("transaction ID is required")
	}
	if payload.ExternalReference == "" {
		return fmt.Errorf("external reference is required")
	}
	if payload.Status == "" {
		return fmt.Errorf("status is required")
	}
	if payload.PayerPhone == "" {
		return fmt.Errorf("payer phone is required")
	}
	if payload.Amount <= 0 {
		return fmt.Errorf("amount must be greater than 0")
	}
	return nil
}

// FormatAmount formats the amount as a string with proper decimal places
func FormatAmount(amount float64) string {
	return fmt.Sprintf("%.2f", amount)
}

// ParseAmount parses the amount string to float64
func ParseAmount(amountStr string) (float64, error) {
	var amount float64
	_, err := fmt.Sscanf(amountStr, "%f", &amount)
	if err != nil {
		return 0, fmt.Errorf("failed to parse amount: %w", err)
	}
	return amount, nil
}

// GenerateRequestID generates a unique request ID for Awash
func GenerateRequestID() string {
	return fmt.Sprintf("AWPEEU%d", time.Now().Unix())
}

// IsValidPhoneNumber checks if the phone number is in valid format (matches Postman collection)
func IsValidPhoneNumber(phone string) bool {
	// Phone number should be 10-15 digits (e.g., "251966453047")
	if len(phone) < 10 || len(phone) > 15 {
		return false
	}
	// Check if all characters are digits
	for _, char := range phone {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

// LogTransaction logs transaction details for audit purposes
func (a *AwashClient) LogTransaction(ctx context.Context, 
	transactionType string, 
	requestID string, 
	externalReference string, 
	amount string, 
	status string) {
	
	a.log.Info(ctx, "transaction logged",
		zap.String("type", transactionType),
		zap.String("request_id", requestID),
		zap.String("external_reference", externalReference),
		zap.String("amount", amount),
		zap.String("status", status),
		zap.Time("timestamp", time.Now()),
	)
}

// GetDefaultTimeout returns the default timeout for HTTP requests
func (a *AwashClient) GetDefaultTimeout() time.Duration {
	if a.config.TimeoutSeconds > 0 {
		return time.Duration(a.config.TimeoutSeconds) * time.Second
	}
	return 30 * time.Second // Default 30 seconds
}

// ValidateConfig validates the Awash configuration
func (a *AwashClient) ValidateConfig() error {
	return a.config.Validate()
}

// GetConfig returns the current configuration
func (a *AwashClient) GetConfig() state.AwashConfig {
	return a.config
}
