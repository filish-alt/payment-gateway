package httpclient

import (
	"bytes"
	"context"
	"crypto/tls"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net/http"

	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"

	"go.uber.org/zap"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type client struct {
	client *http.Client
	log    logit.Logger
}

func Init(clientconfig dto.HTTPTransport, log logit.Logger) platform.HTTPClient {
	t := http.DefaultTransport.(*http.Transport).Clone()
	t.MaxIdleConns = clientconfig.MaxIdleConns
	t.MaxConnsPerHost = clientconfig.MaxIdleConns
	t.MaxIdleConnsPerHost = clientconfig.MaxIdleConnsPerHost
	t.TLSClientConfig = &tls.Config{InsecureSkipVerify: true} //nolint:all
	return &client{
		client: &http.Client{
			Transport: t,
			// Timeout specifies a time limit for requests made by this Client.
			Timeout: clientconfig.TimeOut,
		},
		log: log,
	}
}
func (c *client) DoRequest(
	ctx context.Context,
	method,
	url string,
	contentTypeAccept string,
	modifyRequest func(*http.Request),
	body interface{},
	response interface{},
	errorResponse interface{},
) error {
	// Convert body to []byte
	var reqBody []byte
	if body != nil {
		var ok bool
		reqBody, ok = body.([]byte)
		if !ok {
			// Convert body to JSON
			jsonBody, err := json.Marshal(body)
			if err != nil {
				return err
			}
			reqBody = jsonBody
		}
	}
	// Create a new request object
	req, err := http.NewRequestWithContext(ctx, method, url, bytes.NewReader(reqBody))
	if err != nil {
		return err
	}
	// Set headers
	if modifyRequest != nil {
		modifyRequest(req)
	}
	if len(req.Header["Content-Type"]) < 1 {
		req.Header.Set("Content-Type", "application/json")
	}
	// Send the request and get the response
	resp, err := c.client.Do(req)
	if err != nil {
		return err
	}
	defer func() {
		err := resp.Body.Close()
		if err != nil {
			log.Printf("Failed to close the response body. Error Details: %s", err.Error())
		}
	}()
	// Read the response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	if (resp.StatusCode < 200 || resp.StatusCode >= 300) && (contentTypeAccept == "text/xml") {
		err = xml.Unmarshal(respBody, &errorResponse)
		if err != nil {
			c.log.Error(ctx, "Failed to unmarshal ErrorResponse", zap.Error(err))
			return err
		}
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, errorResponse)
	} else if (resp.StatusCode < 200 || resp.StatusCode >= 300) && (contentTypeAccept != "text/xml") {
		err = json.Unmarshal(respBody, &errorResponse)
		if err != nil {
			c.log.Error(ctx, "Failed to unmarshal ErrorResponse", zap.Error(err))
			return err
		}
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, errorResponse)
	}
	// If the response status code is not in the 200-299 range, unmarshal the error onto the provided struct
	// if resp.StatusCode < 200 || resp.StatusCode >= 300 {
	// 	if contentTypeAccept == "text/xml" {
	// 		err = xml.Unmarshal(respBody, &errorResponse)
	// 		if err != nil {
	// 			return err
	// 		}
	// 	} else {
	// 		err = json.Unmarshal(respBody, &errorResponse)
	// 		if err != nil {
	// 			return err
	// 		}
	// 	}
	// 	return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, errorResponse)
	// }
	// Unmarshal the response onto the provided struct
	if response != nil && contentTypeAccept == "text/xml" {
		err = xml.Unmarshal(respBody, &response)
		if err != nil {
			c.log.Error(ctx, "Failed to unmarshal response", zap.Error(err))
			return err
		}
	} else if response != nil && contentTypeAccept != "text/xml" {
		err = json.Unmarshal(respBody, &response)
		if err != nil {
			c.log.Error(ctx, "Failed to unmarshal response", zap.Error(err))
			return err
		}
	}
	return nil
}
