package accounting_client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/avast/retry-go"
)

func (c *AccountClient) TrialBalanceReport(ctx context.Context) (interface{}, error) {
	var reportResponse interface{}
	errorResponse := ErrorResponse{}

	// Define the HTTP client and request
	client := http.DefaultClient
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, fmt.Sprintf("%s/%s", c.URL, "v1/reports/trialbalance"), nil)
	if err != nil {
		return nil, err
	}
	// set basic auth with the product id and key
	request.SetBasicAuth(c.ProductID, c.Secret)
	request = request.WithContext(ctx)

	// Add the necessary headers and request body
	request.Header.Set("Content-Type", "application/json")

	// Call the HTTP endpoint with retry functionality
	err = retry.Do(func() error {
		response, err := client.Do(request)
		if err != nil {
			return err
		}
		defer response.Body.Close()
		if response.StatusCode >= 400 {
			if err := json.NewDecoder(response.Body).Decode(&errorResponse); err != nil {
				return err
			}
		}
		if err := json.NewDecoder(response.Body).Decode(&reportResponse); err != nil {
			return err
		}
		return nil
	}, c.RetryOptions...)

	if err != nil {
		if errorResponse.Error.ErrorMessage != "" {
			return nil, fmt.Errorf(errorResponse.Error.ErrorMessage)
		}
		return nil, err
	}

	return reportResponse, nil
}

func (c *AccountClient) IncomeStatementReport(ctx context.Context) (*IncomeStatement, error) {
	var reportResponse IncomeStatement
	errorResponse := ErrorResponse{}

	// Define the HTTP client and request
	client := http.DefaultClient
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, fmt.Sprintf("%s/%s", c.URL, "v1/reports/income"), nil)
	if err != nil {
		return nil, err
	}
	// set basic auth with the product id and key
	request.SetBasicAuth(c.ProductID, c.Secret)
	request = request.WithContext(ctx)

	// Add the necessary headers and request body
	request.Header.Set("Content-Type", "application/json")

	// Call the HTTP endpoint with retry functionality
	err = retry.Do(func() error {
		response, err := client.Do(request)
		if err != nil {
			return err
		}
		defer response.Body.Close()
		if response.StatusCode >= 400 {
			if err := json.NewDecoder(response.Body).Decode(&errorResponse); err != nil {
				return err
			}
		}
		if err := json.NewDecoder(response.Body).Decode(&reportResponse); err != nil {
			return err
		}
		return nil
	}, c.RetryOptions...)

	if err != nil {
		if errorResponse.Error.ErrorMessage != "" {
			return nil, fmt.Errorf(errorResponse.Error.ErrorMessage)
		}
		return nil, err
	}

	return &reportResponse, nil
}

func (c *AccountClient) BalanceSheetReport(ctx context.Context) (*BalanceSheet, error) {
	var reportResponse BalanceSheet
	errorResponse := ErrorResponse{}

	// Define the HTTP client and request
	client := http.DefaultClient
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, fmt.Sprintf("%s/%s", c.URL, "v1/reports/balancesheet"), nil)
	if err != nil {
		return nil, err
	}
	// set basic auth with the product id and key
	request.SetBasicAuth(c.ProductID, c.Secret)
	request = request.WithContext(ctx)

	// Add the necessary headers and request body
	request.Header.Set("Content-Type", "application/json")

	// Call the HTTP endpoint with retry functionality
	err = retry.Do(func() error {
		response, err := client.Do(request)
		if err != nil {
			return err
		}
		defer response.Body.Close()
		if response.StatusCode >= 400 {
			if err := json.NewDecoder(response.Body).Decode(&errorResponse); err != nil {
				return err
			}
		}
		if err := json.NewDecoder(response.Body).Decode(&reportResponse); err != nil {
			return err
		}
		return nil
	}, c.RetryOptions...)

	if err != nil {
		if errorResponse.Error.ErrorMessage != "" {
			return nil, fmt.Errorf(errorResponse.Error.ErrorMessage)
		}
		return nil, err
	}

	return &reportResponse, nil
}

func (c *AccountClient) InvoiceReport(ctx context.Context, param InvoiceRequest) (*InvoiceResponse, error) {
	var reportResponse InvoiceResponse
	errorResponse := ErrorResponse{}

	// Define the HTTP client and request
	client := http.DefaultClient
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, fmt.Sprintf("%s/%s", c.URL, "v1/reports/invoice"), nil)
	if err != nil {
		return nil, err
	}
	// set basic auth with the product id and key
	request.SetBasicAuth(c.ProductID, c.Secret)
	request = request.WithContext(ctx)

	// Add the necessary headers and request body
	request.Header.Set("Content-Type", "application/json")

	requestBody, err := json.Marshal(param)
	request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, err
	}

	// Call the HTTP endpoint with retry functionality
	err = retry.Do(func() error {
		if requestBody != nil {
			request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		}

		response, err := client.Do(request)
		if err != nil {
			return err
		}
		defer response.Body.Close()
		if response.StatusCode >= 400 {
			if err := json.NewDecoder(response.Body).Decode(&errorResponse); err != nil {
				return err
			}
		}
		if err := json.NewDecoder(response.Body).Decode(&reportResponse); err != nil {
			return err
		}
		return nil
	}, c.RetryOptions...)

	if err != nil {
		if errorResponse.Error.ErrorMessage != "" {
			return nil, fmt.Errorf(errorResponse.Error.ErrorMessage)
		}
		return nil, err
	}

	return &reportResponse, nil
}

func (c *AccountClient) InvoiceReportOnDemand(ctx context.Context, param OnDemandInvoiceRequest) (*OnDemandInvoiceResponse, error) {
	var reportResponse OnDemandInvoiceResponse
	errorResponse := ErrorResponse{}

	// Define the HTTP client and request
	client := http.DefaultClient
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, fmt.Sprintf("%s/%s", c.URL, "v1/reports/invoice/"+param.CompanyID), nil)
	if err != nil {
		return nil, err
	}
	// set basic auth with the product id and key
	request.SetBasicAuth(c.ProductID, c.Secret)

	// Add the necessary headers and request body
	request.Header.Set("Content-Type", "application/json")
	request = request.WithContext(ctx)

	requestBody, err := json.Marshal(InvoiceRequest{From: param.From, To: param.To})
	request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
	if err != nil {
		return nil, err
	}

	// Call the HTTP endpoint with retry functionality
	err = retry.Do(func() error {
		if requestBody != nil {
			request.Body = io.NopCloser(bytes.NewBuffer(requestBody))
		}

		response, err := client.Do(request)
		if err != nil {
			return err
		}
		defer response.Body.Close()
		if response.StatusCode >= 400 {
			if err := json.NewDecoder(response.Body).Decode(&errorResponse); err != nil {
				return err
			}
		}
		if err := json.NewDecoder(response.Body).Decode(&reportResponse); err != nil {
			return err
		}
		return nil
	}, c.RetryOptions...)

	if err != nil {
		if errorResponse.Error.ErrorMessage != "" {
			return nil, fmt.Errorf(errorResponse.Error.ErrorMessage)
		}
		return nil, err
	}

	return &reportResponse, nil
}
