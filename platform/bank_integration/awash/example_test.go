package awash

import (
	"fmt"
	"log"

	"paymentgateway/internal/constant/model/dto/BankIntegration/awash"
	"paymentgateway/internal/constant/state"
)

// Example usage of the Awash package
func Example() {
	// Create a mock HTTP client (in real usage, you'd use your actual HTTP client)
	// mockHTTPClient := &MockHTTPClient{}

	// Create Awash configuration
	config := state.AwashConfig{
		BaseURL:        "http://10.10.84.136/awashpaytest/Rest/",
		MerchantCode:   "220245",
		MerchantTill:   "22024500",
		Password:       "your_secret_password",
		TimeoutSeconds: 30,
	}

	// Validate the configuration
	if err := config.Validate(); err != nil {
		log.Fatalf("Invalid configuration: %v", err)
	}

	// Initialize the Awash client
	// client := Init(mockHTTPClient, config, logger)

	// Example 1: Create and send a debit request
	exampleDebitRequest(config)

	// Example 2: Check transaction status
	exampleDebitStatus(config)

	// Example 3: Process callback
	exampleProcessCallback()
}

func exampleDebitRequest(config state.AwashConfig) {
	fmt.Println("=== Example: Debit Request ===")

	// Create a debit request
	req := awash.DebitRequest{
		Authorization: awash.Authorization{
			MerchantCode:       config.MerchantCode,
			MerchantTillNumber: config.MerchantTill,
			RequestID:          "AWPEEU2024T01",
			RequestSignature:   awash.GenerateSignature(config.Password, "AWPEEU2024T01"),
		},
		PaymentRequest: awash.PaymentRequest{
			PayerPhone:        "251966453047",
			Reason:            "transfer to wallet1",
			Amount:            "19.56",
			ExternalReference: "awashtest",
			CallbackURL:       "http://197.156.76.70:8080/paymentDataAWAS",
		},
	}

	// Validate the request
	if err := req.Validate(); err != nil {
		fmt.Printf("Validation error: %v\n", err)
		return
	}

	// Convert to JSON
	jsonStr, err := req.ToJSON()
	if err != nil {
		fmt.Printf("JSON conversion error: %v\n", err)
		return
	}

	fmt.Printf("Request JSON: %s\n", jsonStr)
	fmt.Printf("Request ID: %s\n", req.Authorization.RequestID)
	fmt.Printf("Signature: %s\n", req.Authorization.RequestSignature)
	fmt.Printf("Amount: %s\n", req.PaymentRequest.Amount)
	fmt.Printf("Payer Phone: %s\n", req.PaymentRequest.PayerPhone)
	fmt.Println()
}

func exampleDebitStatus(config state.AwashConfig) {
	fmt.Println("=== Example: Debit Status Check ===")

	// Create a status request
	req := awash.DebitStatusRequest{
		Authorization: awash.Authorization{
			MerchantCode:       config.MerchantCode,
			MerchantTillNumber: config.MerchantTill,
			RequestID:          "1",
			RequestSignature:   awash.GenerateSignature(config.Password, "1"),
		},
		PaymentRequest: awash.PaymentRequest{
			ExternalReference: "92038542",
		},
	}

	// Validate the request
	if err := req.Validate(); err != nil {
		fmt.Printf("Validation error: %v\n", err)
		return
	}

	// Convert to JSON
	jsonStr, err := req.ToJSON()
	if err != nil {
		fmt.Printf("JSON conversion error: %v\n", err)
		return
	}

	fmt.Printf("Status Request JSON: %s\n", jsonStr)
	fmt.Printf("Request ID: %s\n", req.Authorization.RequestID)
	fmt.Printf("External Reference: %s\n", req.PaymentRequest.ExternalReference)
	fmt.Println()
}

func exampleProcessCallback() {
	fmt.Println("=== Example: Process Callback ===")

	// Example callback payload from Jupiter
	callback := awash.CallbackPayload{
		Amount:            90.56,
		DateApproved:      "2024-05-25 22:04:46",
		DateRequested:     "2024-05-25 22:04:33",
		ExternalReference: "92038542",
		PayerPhone:        "251910686216",
		ReturnCode:        0,
		ReturnMessage:     "Status Retrieved",
		Status:            "APPROVED",
		TransactionID:     "240525220410760",
	}

	// Validate the callback payload
	if err := ValidateCallbackPayload(callback); err != nil {
		fmt.Printf("Callback validation error: %v\n", err)
		return
	}

	fmt.Printf("Transaction ID: %s\n", callback.TransactionID)
	fmt.Printf("Status: %s\n", callback.Status)
	fmt.Printf("Amount: %.2f\n", callback.Amount)
	fmt.Printf("Payer Phone: %s\n", callback.PayerPhone)
	fmt.Printf("Date Approved: %s\n", callback.DateApproved)
	fmt.Printf("Is Success: %t\n", callback.IsSuccess())
	fmt.Printf("Is Approved: %t\n", callback.IsApproved())
	fmt.Println()
}

// Example of how to use the client methods
func ExampleClientUsage() {
	fmt.Println("=== Example: Client Usage ===")

	// This would be the actual usage in your application
	// ctx := context.Background()
	
	// // Initialize client
	// client := Init(httpClient, config, logger)
	
	// // Create a debit request
	// debitReq, err := client.CreateDebitRequest(ctx, 
	//     "251966453047", 
	//     "transfer to wallet1", 
	//     "19.56", 
	//     "awashtest", 
	//     "http://callback.url/paymentDataAWAS", 
	//     nil)
	// if err != nil {
	//     log.Fatalf("Failed to create debit request: %v", err)
	// }
	
	// // Send the debit request
	// response, err := client.MerchantCustomerDebitRequest(ctx, *debitReq, nil)
	// if err != nil {
	//     log.Fatalf("Debit request failed: %v", err)
	// }
	
	// fmt.Printf("Debit request successful: %+v\n", response)
	
	// // Check status later
	// statusReq, err := client.CreateDebitStatusRequest(ctx, "awashtest", nil)
	// if err != nil {
	//     log.Fatalf("Failed to create status request: %v", err)
	// }
	
	// statusResponse, err := client.MerchantCustomerDebitStatus(ctx, *statusReq, nil)
	// if err != nil {
	//     log.Fatalf("Status check failed: %v", err)
	// }
	
	// fmt.Printf("Status check successful: %+v\n", statusResponse)
}
