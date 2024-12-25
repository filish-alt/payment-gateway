package accounting_client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	db_pgnflt "dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/avast/retry-go"
	"github.com/google/uuid"
)

func (c *AccountClient) MakeTransaction(ctx context.Context, tX MakeTransactionRequest) (*MakeTransactionResponse, error) {
	var tXResponse MakeTransactionResponse
	errorResponse := ErrorResponse{}

	// Define the HTTP client and request
	client := http.DefaultClient
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, fmt.Sprintf("%s/%s", c.URL, "v1/transactions"), nil)
	if err != nil {
		return nil, err
	}
	// set basic auth with the product id and key
	request.SetBasicAuth(c.ProductID, c.Secret)
	request = request.WithContext(ctx)

	// Add the necessary headers and request body
	request.Header.Set("Content-Type", "application/json")
	requestBody, err := json.Marshal(tX)
	if err != nil {
		return nil, err
	}
	request.Body = io.NopCloser(bytes.NewBuffer(requestBody))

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
		if err := json.NewDecoder(response.Body).Decode(&tXResponse); err != nil {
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

	return &tXResponse, nil
}

func (c *AccountClient) GetTransaction(ctx context.Context, id uuid.UUID) (*MakeTransactionResponse, error) {
	var tXResponse MakeTransactionResponse
	errorResponse := ErrorResponse{}

	// Define the HTTP client and request
	client := http.DefaultClient
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, fmt.Sprintf("%s/%s", c.URL, "v1/transactions/"+id.String()), nil)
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
		if err := json.NewDecoder(response.Body).Decode(&tXResponse); err != nil {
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

	return &tXResponse, nil
}

func (c *AccountClient) GetTransactions(ctx context.Context, param db_pgnflt.PgnFltQueryParams) (*GetTransactionsResponse, error) {
	var tXResponse GetTransactionsResponse
	errorResponse := ErrorResponse{}

	// Define the HTTP client and request
	client := http.DefaultClient
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, fmt.Sprintf("%s/%s", c.URL, "v1/transactions"), nil)
	if err != nil {
		return nil, err
	}
	// set basic auth with the product id and key
	request.SetBasicAuth(c.ProductID, c.Secret)
	request = request.WithContext(ctx)
	q := request.URL.Query()
	q.Add("page", fmt.Sprint(param.Page))
	q.Add("per_page", fmt.Sprint(param.PerPage))
	q.Add("sort", fmt.Sprint(param.Sort))
	q.Add("filter", fmt.Sprint(param.Filter))
	q.Add("link_operator", fmt.Sprint(param.LinkOperator))
	q.Add("search", fmt.Sprint(param.Search))
	request.URL.RawQuery = q.Encode()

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
		if err := json.NewDecoder(response.Body).Decode(&tXResponse); err != nil {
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

	return &tXResponse, nil
}
func (c *AccountClient) Reverse(ctx context.Context, id uuid.UUID) (*MakeTransactionResponse, error) {
	var tXResponse MakeTransactionResponse
	errorResponse := ErrorResponse{}

	// Define the HTTP client and request
	client := http.DefaultClient
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, fmt.Sprintf("%s/%s", c.URL, "v1/transactions/"+id.String()+"/reverse"), nil)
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
		if err := json.NewDecoder(response.Body).Decode(&tXResponse); err != nil {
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

	return &tXResponse, nil
}

func (c *AccountClient) ReverseCustomAmountFromTransaction(ctx context.Context, param ReverseCustomAmountFromTransaction) (*MakeTransactionResponse, error) {
	var tXResponse MakeTransactionResponse
	errorResponse := ErrorResponse{}

	// Define the HTTP client and request
	client := http.DefaultClient
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, fmt.Sprintf("%s/%s", c.URL, "v1/transactions/reverse"), nil)
	if err != nil {
		return nil, err
	}
	// set basic auth with the product id and key
	request.SetBasicAuth(c.ProductID, c.Secret)
	request = request.WithContext(ctx)

	// Add the necessary headers and request body
	request.Header.Set("Content-Type", "application/json")
	requestBody, err := json.Marshal(param)
	if err != nil {
		return nil, err
	}
	request.Body = io.NopCloser(bytes.NewBuffer(requestBody))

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
		if err := json.NewDecoder(response.Body).Decode(&tXResponse); err != nil {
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

	return &tXResponse, nil
}

func (c *AccountClient) GetPlusCommissionTransactions(ctx context.Context, param db_pgnflt.PgnFltQueryParams) (*GetTransactionsResponse, error) {
	var tXResponse GetTransactionsResponse
	errorResponse := ErrorResponse{}

	// Define the HTTP client and request
	client := http.DefaultClient
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, fmt.Sprintf("%s/%s", c.URL, "v1/transactions/plus-commission"), nil)
	if err != nil {
		return nil, err
	}
	// set basic auth with the product id and key
	request.SetBasicAuth(c.ProductID, c.Secret)
	request = request.WithContext(ctx)
	q := request.URL.Query()
	q.Add("page", fmt.Sprint(param.Page))
	q.Add("per_page", fmt.Sprint(param.PerPage))
	q.Add("sort", fmt.Sprint(param.Sort))
	q.Add("filter", fmt.Sprint(param.Filter))
	q.Add("link_operator", fmt.Sprint(param.LinkOperator))
	q.Add("search", fmt.Sprint(param.Search))
	request.URL.RawQuery = q.Encode()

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
		if err := json.NewDecoder(response.Body).Decode(&tXResponse); err != nil {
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

	return &tXResponse, nil
}

func (c *AccountClient) GetRideCommissionTransactions(ctx context.Context, param db_pgnflt.PgnFltQueryParams) (*GetTransactionsResponse, error) {
	var tXResponse GetTransactionsResponse
	errorResponse := ErrorResponse{}

	// Define the HTTP client and request
	client := http.DefaultClient
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, fmt.Sprintf("%s/%s", c.URL, "v1/transactions/ride-commission"), nil)
	if err != nil {
		return nil, err
	}
	// set basic auth with the product id and key
	request.SetBasicAuth(c.ProductID, c.Secret)
	request = request.WithContext(ctx)
	q := request.URL.Query()
	q.Add("page", fmt.Sprint(param.Page))
	q.Add("per_page", fmt.Sprint(param.PerPage))
	q.Add("sort", fmt.Sprint(param.Sort))
	q.Add("filter", fmt.Sprint(param.Filter))
	q.Add("link_operator", fmt.Sprint(param.LinkOperator))
	q.Add("search", fmt.Sprint(param.Search))
	request.URL.RawQuery = q.Encode()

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
		if err := json.NewDecoder(response.Body).Decode(&tXResponse); err != nil {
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

	return &tXResponse, nil
}
