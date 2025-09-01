package awash

import (
	"testing"

	"paymentgateway/internal/constant/model/dto/BankIntegration/awash"
	"paymentgateway/internal/constant/state"
)

func TestAwashConfigValidation(t *testing.T) {
	// Test valid config
	validConfig := state.AwashConfig{
		BaseURL:        "http://test.com/",
		MerchantCode:   "123456",
		MerchantTill:   "12345678",
		Password:       "testpassword",
		TimeoutSeconds: 30,
	}

	if err := validConfig.Validate(); err != nil {
		t.Errorf("Valid config should not have validation errors: %v", err)
	}

	// Test invalid config
	invalidConfig := state.AwashConfig{
		BaseURL:        "invalid-url",
		MerchantCode:   "",
		MerchantTill:   "",
		Password:       "",
		TimeoutSeconds: 0,
	}

	if err := invalidConfig.Validate(); err == nil {
		t.Error("Invalid config should have validation errors")
	}
}

func TestDebitRequestValidation(t *testing.T) {
	// Test valid request
	validRequest := awash.DebitRequest{
		Authorization: awash.Authorization{
			MerchantCode:       "123456",
			MerchantTillNumber: "12345678",
			RequestID:          "TEST001",
			RequestSignature:   "signature123",
		},
		PaymentRequest: awash.PaymentRequest{
			PayerPhone:        "251966453047",
			Reason:            "test transfer",
			Amount:            "100.00",
			ExternalReference: "test123",
			CallbackURL:       "http://test.com/callback",
		},
	}

	if err := validRequest.Validate(); err != nil {
		t.Errorf("Valid request should not have validation errors: %v", err)
	}

	// Test invalid request
	invalidRequest := awash.DebitRequest{
		Authorization: awash.Authorization{},
		PaymentRequest: awash.PaymentRequest{},
	}

	if err := invalidRequest.Validate(); err == nil {
		t.Error("Invalid request should have validation errors")
	}
}

func TestSignatureGeneration(t *testing.T) {
	password := "testpassword"
	requestID := "TEST001"
	
	expectedSignature := "c84c2f41a6b4410d352f9ba8a8aff249ddef30b5babe907a85ed8b3f0827e402"
	actualSignature := awash.GenerateSignature(password, requestID)
	
	if actualSignature != expectedSignature {
		t.Errorf("Expected signature %s, got %s", expectedSignature, actualSignature)
	}
}

func TestResponseMethods(t *testing.T) {
	// Test successful response
	successResponse := awash.DebitResponse{
		ReturnCode:    0,
		ReturnMessage: "Success",
		Amount:        100.00,
	}

	if !successResponse.IsSuccess() {
		t.Error("Response with return code 0 should be successful")
	}

	if successResponse.GetErrorMessage() != "" {
		t.Error("Successful response should not have error message")
	}

	// Test failed response
	failedResponse := awash.DebitResponse{
		ReturnCode:    1,
		ReturnMessage: "Failed",
		Amount:        0,
	}

	if failedResponse.IsSuccess() {
		t.Error("Response with non-zero return code should not be successful")
	}

	if failedResponse.GetErrorMessage() != "Failed" {
		t.Errorf("Expected error message 'Failed', got '%s'", failedResponse.GetErrorMessage())
	}
}

func TestStatusResponseMethods(t *testing.T) {
	// Test approved status
	approvedResponse := awash.DebitStatusResponse{
		ReturnCode: 0,
		Status:     "APPROVED",
	}

	if !approvedResponse.IsApproved() {
		t.Error("Status 'APPROVED' should be considered approved")
	}

	// Test non-approved status
	nonApprovedResponse := awash.DebitStatusResponse{
		ReturnCode: 0,
		Status:     "PENDING",
	}

	if nonApprovedResponse.IsApproved() {
		t.Error("Status 'PENDING' should not be considered approved")
	}
}

func TestJSONConversion(t *testing.T) {
	request := awash.DebitRequest{
		Authorization: awash.Authorization{
			MerchantCode:       "123456",
			MerchantTillNumber: "12345678",
			RequestID:          "TEST001",
			RequestSignature:   "signature123",
		},
		PaymentRequest: awash.PaymentRequest{
			PayerPhone:        "+251966453047",
			Reason:            "test transfer",
			Amount:            "100.00",
			ExternalReference: "test123",
			CallbackURL:       "http://test.com/callback",
		},
	}

	jsonStr, err := request.ToJSON()
	if err != nil {
		t.Errorf("Failed to convert request to JSON: %v", err)
	}

	if jsonStr == "" {
		t.Error("JSON string should not be empty")
	}

	// Verify JSON contains expected fields
	if !contains(jsonStr, "123456") {
		t.Error("JSON should contain merchant code")
	}
	if !contains(jsonStr, "TEST001") {
		t.Error("JSON should contain request ID")
	}
	if !contains(jsonStr, "100.00") {
		t.Error("JSON should contain amount")
	}
}

func TestCallbackPayloadValidation(t *testing.T) {
	// Test valid callback
	validCallback := awash.CallbackPayload{
		TransactionID:     "123456",
		ExternalReference: "ref123",
		Status:            "APPROVED",
		PayerPhone:        "+251966453047",
		Amount:            100.00,
	}

	if err := ValidateCallbackPayload(validCallback); err != nil {
		t.Errorf("Valid callback should not have validation errors: %v", err)
	}

	// Test invalid callback
	invalidCallback := awash.CallbackPayload{
		TransactionID:     "",
		ExternalReference: "",
		Status:            "",
		PayerPhone:        "",
		Amount:            0,
	}

	if err := ValidateCallbackPayload(invalidCallback); err == nil {
		t.Error("Invalid callback should have validation errors")
	}
}

func TestUtilityFunctions(t *testing.T) {
	// Test amount formatting
	amount := 123.456
	formatted := FormatAmount(amount)
	if formatted != "123.46" {
		t.Errorf("Expected formatted amount '123.46', got '%s'", formatted)
	}

	// Test amount parsing
	parsed, err := ParseAmount("123.45")
	if err != nil {
		t.Errorf("Failed to parse amount: %v", err)
	}
	if parsed != 123.45 {
		t.Errorf("Expected parsed amount 123.45, got %f", parsed)
	}

	// Test phone number validation
	if !IsValidPhoneNumber("251966453047") {
		t.Error("Valid phone number should pass validation")
	}
	if IsValidPhoneNumber("invalid") {
		t.Error("Invalid phone number should fail validation")
	}
	if IsValidPhoneNumber("+251966453047") {
		t.Error("Phone number with + should fail validation")
	}

	// Test request ID generation
	requestID := GenerateRequestID()
	if requestID == "" {
		t.Error("Generated request ID should not be empty")
	}
	if !contains(requestID, "AWPEEU") {
		t.Error("Generated request ID should contain AWPEEU prefix")
	}
}

// Helper function to check if a string contains a substring
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || 
		(len(s) > len(substr) && 
			(s[:len(substr)] == substr || 
			 s[len(s)-len(substr):] == substr || 
			 contains(s[1:], substr))))
}
