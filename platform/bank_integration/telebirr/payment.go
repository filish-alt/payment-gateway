package telebirr

import (
	"context"
	"encoding/xml"
	"fmt"
	"net/http"
	"strings"

	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"

	"go.uber.org/zap"
)

// InitiateUSSDPush sends a USSD push payment request to customer's phone
func (t *TeleBirr) InitiateUSSDPush(
	ctx context.Context,
	req telebirr.CreateUSSDPushPaymentRequest,
	config *state.TLConfig,
) (*telebirr.USSDPushPaymentResponse, error) {
	t.log.Info(ctx, "Initiating USSD Push payment",
		zap.String("originator_conversation_id", req.OriginatorConversationID),
		zap.String("phone_number", req.CustomerPhone),
		zap.String("amount", req.Amount.String()),
	)

	if config == nil {
		config = &t.paymentConfig
	}

	// Construct the full URL
	url := strings.TrimSuffix(config.USSD.BaseURL, "/") + "/api/payment/ussd/push"

	// Build the SOAP request using the DTO's BuildUSSDPushRequest method
	soapRequest := req.BuildUSSDPushRequest(config)

	// Marshal the SOAP request to XML
	soapXML, err := xml.MarshalIndent(soapRequest, "", "  ")
	if err != nil {
		t.log.Error(ctx, "Failed to marshal USSD Push SOAP request",
			zap.Error(err),
			zap.String("originator_conversation_id", req.OriginatorConversationID),
		)

		return nil, fmt.Errorf("failed to marshal USSD Push SOAP request: %w", err)
	}

	// XML declaration
	soapXML = append([]byte(xml.Header), soapXML...)

	// Create a response object
	var response telebirr.USSDPushPaymentResponse

	// Prepare XML response
	var soapResponse telebirr.USSDPushResponse

	// Make HTTP request with SOAP XML
	httpResp, err := t.httpClient.DoRequest(
		ctx,
		http.MethodPost,
		url,
		"text/xml", // Content type for SOAP
		func(req *http.Request) {
			req.Header.Set("Content-Type", "text/xml; charset=utf-8")
			req.Header.Set("SOAPAction", "") // Some SOAP services require this header
			req.Header.Set("Accept", "text/xml")
		},
		soapXML,
		&soapResponse,
	)
	if err != nil {
		t.log.Error(ctx, "Failed to make USSD Push request",
			zap.Error(err),
			zap.String("originator_conversation_id", req.OriginatorConversationID),
			zap.String("url", url),
		)

		return nil, fmt.Errorf("failed to initiate USSD push payment: %w", err)
	}

	defer func() {
		err := httpResp.Body.Close()
		if err != nil {
			t.log.Error(ctx, "Failed to close the response body", zap.Error(err))
		}
	}()

	// Check HTTP status code
	if httpResp.StatusCode != http.StatusOK {
		t.log.Error(ctx, "USSD Push API returned error status",
			zap.Int("status_code", httpResp.StatusCode),
			zap.String("originator_conversation_id", req.OriginatorConversationID),
		)

		return nil, fmt.Errorf("USSD Push API returned status %d", httpResp.StatusCode)
	}

	// Map SOAP response to the expected response format
	response = telebirr.USSDPushPaymentResponse{
		Success:        soapResponse.Body.Response.Body.ResponseCode == "0",
		ConversationID: soapResponse.Body.Response.Header.ConversationID,
		ResponseCode:   soapResponse.Body.Response.Body.ResponseCode,
		ResponseDesc:   soapResponse.Body.Response.Body.ResponseDesc,
		ServiceStatus:  soapResponse.Body.Response.Body.ServiceStatus,
	}

	return &response, nil
}
