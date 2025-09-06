# Awash Bank Integration Package

This package provides integration with the Awash Bank API for merchant customer debit operations. It follows the same architectural pattern as other bank integration packages in the system.

## Overview

The Awash package implements the Jupiter payment system integration, allowing merchants to:
- Initiate debit requests from bank accounts to wallets
- Check transaction status
- Process callbacks from the payment system

## Features

- **Merchant Customer Debit Request**: Transfer funds from bank to wallet
- **Transaction Status Check**: Query the status of debit transactions
- **Callback Processing**: Handle payment confirmations from Jupiter
- **Request Validation**: Comprehensive validation of all request parameters
- **Signature Generation**: Automatic SHA-256 signature generation for security
- **Error Handling**: Detailed error messages and logging
- **Configuration Management**: Flexible configuration with validation

## API Endpoints

### 1. Debit Request
- **Endpoint**: `POST /MerchantRS/DebitRequest`
- **Purpose**: Initiate a debit request from bank to wallet
- **Function**: `MerchantCustomerDebitRequest()`

### 2. Debit Status
- **Endpoint**: `POST /MerchantRS/DebitStatus`
- **Purpose**: Check the status of a debit transaction
- **Function**: `MerchantCustomerDebitStatus()`

## Configuration

```go
config := state.AwashConfig{
    BaseURL:        "http://10.10.84.136/awashpaytest/Rest/",
    MerchantCode:   "220245",
    MerchantTill:   "22024500",
    Password:       "your_secret_password",
    TimeoutSeconds: 30,
}
```

### Configuration Fields

- `BaseURL`: The base URL for the Awash API
- `MerchantCode`: Your assigned merchant code
- `MerchantTill`: Your assigned merchant till number
- `Password`: Your assigned password for signature generation
- `TimeoutSeconds`: HTTP request timeout in seconds

## Usage Examples

### Basic Initialization

```go
import (
    "paymentgateway/platform/bank_integration/awash"
    "paymentgateway/internal/constant/state"
)

// Create configuration
config := state.AwashConfig{
    BaseURL:        "http://api.awash.com/",
    MerchantCode:   "your_merchant_code",
    MerchantTill:   "your_merchant_till",
    Password:       "your_password",
    TimeoutSeconds: 30,
}

// Initialize client
client := awash.Init(httpClient, config, logger)
```

### Making a Debit Request

```go
// Create debit request
debitReq, err := client.CreateDebitRequest(ctx, 
    "251966453047",           // payer phone
    "transfer to wallet1",    // reason
    "19.56",                  // amount
    "awashtest",              // external reference
    "http://callback.url",    // callback URL
    nil)                      // config (uses default if nil)
if err != nil {
    log.Fatalf("Failed to create debit request: %v", err)
}

// Send the request
response, err := client.MerchantCustomerDebitRequest(ctx, *debitReq, nil)
if err != nil {
    log.Fatalf("Debit request failed: %v", err)
}

fmt.Printf("Request successful: %+v\n", response)
```

### Checking Transaction Status

```go
// Create status request
statusReq, err := client.CreateDebitStatusRequest(ctx, "awashtest", nil)
if err != nil {
    log.Fatalf("Failed to create status request: %v", err)
}

// Check status
statusResponse, err := client.MerchantCustomerDebitStatus(ctx, *statusReq, nil)
if err != nil {
    log.Fatalf("Status check failed: %v", err)
}

fmt.Printf("Status: %s\n", statusResponse.Status)
fmt.Printf("Transaction ID: %s\n", statusResponse.TransactionID)
```

### Processing Callbacks

```go
// Process callback from Jupiter
callback := awash.CallbackPayload{
    Amount:            90.56,
    DateApproved:      "2024-05-25 22:04:46",
    ExternalReference: "92038542",
    PayerPhone:        "251910686216",
    ReturnCode:        0,
    Status:            "APPROVED",
    TransactionID:     "240525220410760",
}

err := client.ProcessCallback(ctx, callback)
if err != nil {
    log.Printf("Callback processing failed: %v", err)
}
```

## Request Structure

### Debit Request

```json
{
    "authorization": {
        "merchantCode": "220245",
        "merchantTillNumber": "22024500",
        "requestId": "AWPEEU2024T01",
        "requestSignature": "b27e013fe0802d46afabf4d3364070cb52e3474818bd7974cf757a56d672960d"
    },
    "paymentRequest": {
        "payerPhone": "251966453047",
        "reason": "transfer to wallet1",
        "amount": "19.56",
        "externalReference": "awashtest",
        "callbackUrl": "http://callback.url"
    }
}
```

### Debit Status Request

```json
{
    "authorization": {
        "merchantCode": "220245",
        "merchantTillNumber": "22024500",
        "requestId": "1",
        "requestSignature": "525ed655ce81e0cd1f2900f149808130d8a19ba403c44bd5122e6f3d13b217b8"
    },
    "paymentRequest": {
        "externalReference": "92038542"
    }
}
```

## Response Structure

### Debit Response

```json
{
    "amount": 19.56,
    "expires": "2024-05-26 22:04:33",
    "instructions": "Please approve the transaction",
    "requestId": "AWPEEU2024T01",
    "returnCode": 0,
    "returnMessage": "Success"
}
```

### Debit Status Response

```json
{
    "amount": 90.56,
    "dateApproved": "2024-05-25 22:04:46",
    "dateRequested": "2024-05-25 22:04:33",
    "externalReference": "92038542",
    "payerPhone": "251910686216",
    "returnCode": 0,
    "returnMessage": "Status Retrieved",
    "status": "APPROVED",
    "transactionId": "240525220410760"
}
```

## Security

### Signature Generation

The package automatically generates SHA-256 signatures for all requests:

```go
signature := awash.GenerateSignature(password, requestID)
```

The signature is computed as: `sha256hex(password + requestID)`

### Validation

All requests and responses are validated for:
- Required fields
- Data format (phone numbers, URLs, etc.)
- Configuration parameters
- Response status codes

## Error Handling

The package provides comprehensive error handling:

- **Validation Errors**: Detailed validation error messages
- **HTTP Errors**: Status code and response body errors
- **Business Logic Errors**: Return code and message from API responses
- **Logging**: Structured logging with context and error details

## Testing

Run the example tests to see the package in action:

```bash
go test -v ./platform/bank_integration/awash/
```

## Dependencies

- `github.com/go-ozzo/ozzo-validation/v4` - Validation
- `go.uber.org/zap` - Logging
- `dev.azure.com/2f-capital/go-packages/logit.git` - Logger interface

## Notes

- All amounts are handled as strings to preserve precision
- Phone numbers should be in numeric format without + prefix (e.g., 251966453047)
- Request IDs are automatically generated with "AWPEEU" prefix
- The package handles both success and failure scenarios gracefully
- Callbacks are processed asynchronously and should be handled by your application logic
