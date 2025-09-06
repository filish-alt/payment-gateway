package awash

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

// Authorization represents the authorization details for Awash API requests
type Authorization struct {
	MerchantCode       string `json:"merchantCode"`       //nolint:tagliatelle // providers json tag
	MerchantTillNumber string `json:"merchantTillNumber"` //nolint:tagliatelle // providers json tag
	RequestID          string `json:"requestId"`          //nolint:tagliatelle // providers json tag
	RequestSignature   string `json:"requestSignature"`   //nolint:tagliatelle // providers json tag
}

// PaymentRequest represents the payment request details for debit operations
type PaymentRequest struct {
	PayerPhone        string `json:"payerPhone"` //nolint:tagliatelle // providers json tag
	Reason            string `json:"reason"`     //nolint:tagliatelle // providers json tag
	Amount            string `json:"amount"`
	ExternalReference string `json:"externalReference"` //nolint:tagliatelle // providers json tag
	CallbackURL       string `json:"callbackUrl"`       //nolint:tagliatelle // providers json tag
}

// DebitRequest represents the complete debit request to Awash
type DebitRequest struct {
	Authorization  Authorization  `json:"authorization"`
	PaymentRequest PaymentRequest `json:"paymentRequest"` //nolint:tagliatelle // providers json tag
}

// DebitResponse represents the response from Awash debit request
type DebitResponse struct {
	Amount        float64 `json:"amount"`
	Expires       string  `json:"expires"`
	Instructions  string  `json:"instructions"`
	RequestID     string  `json:"requestId"`     //nolint:tagliatelle // providers json tag
	ReturnCode    int     `json:"returnCode"`    //nolint:tagliatelle // providers json tag
	ReturnMessage string  `json:"returnMessage"` //nolint:tagliatelle // providers json tag
}

// DebitStatusRequest represents the request to check debit status
type DebitStatusRequest struct {
	Authorization  Authorization  `json:"authorization"`
	PaymentRequest PaymentRequest `json:"paymentRequest"` //nolint:tagliatelle // providers json tag
}

// DebitStatusResponse represents the response from debit status check
type DebitStatusResponse struct {
	Amount            float64 `json:"amount"`
	DateApproved      string  `json:"dateApproved"`      //nolint:tagliatelle // providers json tag
	DateRequested     string  `json:"dateRequested"`     //nolint:tagliatelle // providers json tag
	ExternalReference string  `json:"externalReference"` //nolint:tagliatelle // providers json tag
	PayerPhone        string  `json:"payerPhone"`        //nolint:tagliatelle // providers json tag
	ReturnCode        int     `json:"returnCode"`        //nolint:tagliatelle // providers json tag
	ReturnMessage     string  `json:"returnMessage"`     //nolint:tagliatelle // providers json tag
	Status            string  `json:"status"`            //nolint:tagliatelle // providers json tag
	TransactionID     string  `json:"transactionId"`     //nolint:tagliatelle // providers json tag
}

// CallbackPayload represents the callback data sent by Jupiter after transaction approval
type CallbackPayload struct {
	Amount            float64 `json:"amount"`
	DateApproved      string  `json:"dateApproved"`      //nolint:tagliatelle // providers json tag
	DateRequested     string  `json:"dateRequested"`     //nolint:tagliatelle // providers json tag
	ExternalReference string  `json:"externalReference"` //nolint:tagliatelle // providers json tag
	PayerPhone        string  `json:"payerPhone"`        //nolint:tagliatelle // providers json tag
	ReturnCode        int     `json:"returnCode"`        //nolint:tagliatelle // providers json tag
	ReturnMessage     string  `json:"returnMessage"`     //nolint:tagliatelle // providers json tag
	Status            string  `json:"status"`            //nolint:tagliatelle // providers json tag
	TransactionID     string  `json:"transactionId"`     //nolint:tagliatelle // providers json tag
}

// Validate validates the DebitRequest
func (d *DebitRequest) Validate() error {
	return validation.ValidateStruct(d,
		validation.Field(&d.Authorization, validation.Required.Error("authorization is required")),
		validation.Field(&d.PaymentRequest, validation.Required.Error("payment request is required")),
		validation.Field(&d.Authorization, validation.By(func(value interface{}) error {
			if auth, ok := value.(Authorization); ok {
				return auth.Validate()
			}

			return nil
		})),
		validation.Field(&d.PaymentRequest, validation.By(func(value interface{}) error {
			if payment, ok := value.(PaymentRequest); ok {
				return payment.Validate()
			}

			return nil
		})),
	)
}

// Validate validates the Authorization
func (a *Authorization) Validate() error {
	return validation.ValidateStruct(a,
		validation.Field(&a.MerchantCode, validation.Required.Error("merchant code is required")),
		validation.Field(&a.MerchantTillNumber, validation.Required.Error("merchant till number is required")),
		validation.Field(&a.RequestID, validation.Required.Error("request ID is required")),
		validation.Field(&a.RequestSignature, validation.Required.Error("request signature is required")),
	)
}

// Validate validates the PaymentRequest
func (p *PaymentRequest) Validate() error {
	return validation.ValidateStruct(p,
		validation.Field(&p.PayerPhone, validation.Required.Error("payer phone is required")),
		validation.Field(&p.Reason, validation.Required.Error("reason is required")),
		validation.Field(&p.Amount, validation.Required.Error("amount is required")),
		validation.Field(&p.ExternalReference, validation.Required.Error("external reference is required")),
		validation.Field(&p.CallbackURL, validation.Required.Error("callback URL is required"),
			is.URL.Error("callback URL must be a valid URL")),
	)
}

// Validate validates the DebitStatusRequest
func (d *DebitStatusRequest) Validate() error {
	return validation.ValidateStruct(d,
		validation.Field(&d.Authorization, validation.Required.Error("authorization is required")),
		validation.Field(&d.PaymentRequest, validation.Required.Error("payment request is required")),
		validation.Field(&d.Authorization, validation.By(func(value interface{}) error {
			if auth, ok := value.(Authorization); ok {
				return auth.Validate()
			}

			return nil
		})),
		validation.Field(&d.PaymentRequest, validation.By(func(value interface{}) error {
			if payment, ok := value.(PaymentRequest); ok {
				return payment.ValidateForStatus()
			}

			return nil
		})),
	)
}

// Validate validates the PaymentRequest for status check (only external reference is required)
func (p *PaymentRequest) ValidateForStatus() error {
	return validation.ValidateStruct(p,
		validation.Field(&p.ExternalReference, validation.Required.Error("external reference is required")),
	)
}

// GenerateSignature generates the SHA-256 signature for the request
func GenerateSignature(password, requestID string) string {
	input := password + requestID
	hash := sha256.Sum256([]byte(input))

	return hex.EncodeToString(hash[:])
}

// ToJSON converts the request to JSON string
func (d *DebitRequest) ToJSON() (string, error) {
	jsonBytes, err := json.Marshal(d)
	if err != nil {
		return "", fmt.Errorf("failed to marshal debit request to JSON: %w", err)
	}

	return string(jsonBytes), nil
}

// ToJSON converts the status request to JSON string
func (d *DebitStatusRequest) ToJSON() (string, error) {
	jsonBytes, err := json.Marshal(d)
	if err != nil {
		return "", fmt.Errorf("failed to marshal debit status request to JSON: %w", err)
	}

	return string(jsonBytes), nil
}

// IsSuccess checks if the response indicates success
func (d *DebitResponse) IsSuccess() bool {
	return d.ReturnCode == 0
}

// IsSuccess checks if the status response indicates success
func (d *DebitStatusResponse) IsSuccess() bool {
	return d.ReturnCode == 0
}

// IsApproved checks if the transaction status is approved
func (d *DebitStatusResponse) IsApproved() bool {
	return strings.ToUpper(d.Status) == "APPROVED"
}

// IsSuccess checks if the callback indicates success
func (c *CallbackPayload) IsSuccess() bool {
	return c.ReturnCode == 0
}

// IsApproved checks if the callback transaction status is approved
func (c *CallbackPayload) IsApproved() bool {
	return strings.ToUpper(c.Status) == "APPROVED"
}

// GetErrorMessage returns the error message if the request failed
func (d *DebitResponse) GetErrorMessage() string {
	if d.IsSuccess() {
		return ""
	}

	return d.ReturnMessage
}

// GetErrorMessage returns the error message if the status check failed
func (d *DebitStatusResponse) GetErrorMessage() string {
	if d.IsSuccess() {
		return ""
	}

	return d.ReturnMessage
}
