package httpclient

import (
	"bytes"
	"context"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
)

type client struct {
	client *http.Client
}

func Init(clientconfig dto.HttpTransport) platform.HttpClient {
	return &client{
		client: &http.Client{
			Transport: &http.Transport{
				// Set the maximum idle connections in the pool
				MaxIdleConns: clientconfig.MaxIdleConns,
				// Set the maximum idle connections per host
				MaxIdleConnsPerHost: clientconfig.MaxIdleConnsPerHost,
				// Set the maximum time to wait for a connection to be established
				DialContext: (&net.Dialer{
					Timeout:   clientconfig.DialTimeout,
					KeepAlive: clientconfig.DialKeepAlive,
				}).DialContext,
			},
			// Timeout specifies a time limit for requests made by this Client.
			Timeout: clientconfig.TimeOut,
		},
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
	// If the response status code is not in the 200-299 range, unmarshal the error onto the provided struct
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		if contentTypeAccept == "text/xml" {
			err = xml.Unmarshal(respBody, &errorResponse)
			if err != nil {
				return err
			}
		} else {
			err = json.Unmarshal(respBody, &errorResponse)
			if err != nil {
				return err
			}
		}
		return fmt.Errorf("request failed with status %d: %s", resp.StatusCode, errorResponse)
	}
	// Unmarshal the response onto the provided struct
	if response != nil {
		if contentTypeAccept == "text/xml" {
			err = xml.Unmarshal(respBody, &response)
			if err != nil {
				return err
			}
		} else {
			err = json.Unmarshal(respBody, &response)
			if err != nil {
				return err
			}
		}
	}
	return nil
}
