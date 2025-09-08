package auth

import (
	"encoding/json"
	"net/http"
	"paymentgateway/internal/constant/errors"

	"github.com/go-webauthn/webauthn/protocol"
)

// parseCredentialCreationResponse converts request body to ParsedCredentialCreationData
func parseCredentialCreationResponse(r *http.Request) (*protocol.ParsedCredentialCreationData, error) {
	response, err := protocol.ParseCredentialCreationResponseBody(r.Body)
	if err != nil {
		return nil, errors.ErrInvalidUserInput.Wrap(err, "failed to parse credential creation response")
	}
	return response, nil
}

// parseCredentialAssertionResponse converts request body to ParsedCredentialAssertionData  
func parseCredentialAssertionResponse(r *http.Request) (*protocol.ParsedCredentialAssertionData, error) {
	response, err := protocol.ParseCredentialRequestResponseBody(r.Body)
	if err != nil {
		return nil, errors.ErrInvalidUserInput.Wrap(err, "failed to parse credential assertion response")
	}
	return response, nil
}

// convertToCredentialCreationResponse converts interface{} back to the proper type
func convertToCredentialCreationResponse(data interface{}) (*protocol.ParsedCredentialCreationData, error) {
	switch v := data.(type) {
	case *protocol.ParsedCredentialCreationData:
		return v, nil
	case protocol.ParsedCredentialCreationData:
		return &v, nil
	case map[string]interface{}:
		// If it's a map, try to marshal/unmarshal back to the proper type
		jsonData, err := json.Marshal(v)
		if err != nil {
			return nil, errors.ErrInvalidUserInput.Wrap(err, "failed to marshal credential creation data")
		}
		var response protocol.ParsedCredentialCreationData
		if err := json.Unmarshal(jsonData, &response); err != nil {
			return nil, errors.ErrInvalidUserInput.Wrap(err, "failed to unmarshal credential creation data")
		}
		return &response, nil
	default:
		return nil, errors.ErrInvalidUserInput.New("invalid credential creation response type")
	}
}

// convertToCredentialAssertionResponse converts interface{} back to the proper type
func convertToCredentialAssertionResponse(data interface{}) (*protocol.ParsedCredentialAssertionData, error) {
	switch v := data.(type) {
	case *protocol.ParsedCredentialAssertionData:
		return v, nil
	case protocol.ParsedCredentialAssertionData:
		return &v, nil
	case map[string]interface{}:
		// If it's a map, try to marshal/unmarshal back to the proper type
		jsonData, err := json.Marshal(v)
		if err != nil {
			return nil, errors.ErrInvalidUserInput.Wrap(err, "failed to marshal credential assertion data")
		}
		var response protocol.ParsedCredentialAssertionData
		if err := json.Unmarshal(jsonData, &response); err != nil {
			return nil, errors.ErrInvalidUserInput.Wrap(err, "failed to unmarshal credential assertion data")
		}
		return &response, nil
	default:
		return nil, errors.ErrInvalidUserInput.New("invalid credential assertion response type")
	}
}
