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
	"github.com/tcnksm/go-httpstat"
)

func (c *AccountClient) CreateAccount(ctx context.Context, accParam CreateAccountRequest) (*AccountResponse, error) {
	var accountResponse AccountResponse
	errorResponse := ErrorResponse{}

	// Define the HTTP client and request
	client := http.DefaultClient
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPost, fmt.Sprintf("%s/%s", c.URL, "v1/accounts"), nil)
	if err != nil {
		return nil, err
	}
	// set basic auth with the product id and key
	request.SetBasicAuth(c.ProductID, c.Secret)
	request = request.WithContext(ctx)

	// Add the necessary headers and request body
	request.Header.Set("Content-Type", "application/json")
	requestBody, err := json.Marshal(accParam)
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
		if err := json.NewDecoder(response.Body).Decode(&accountResponse); err != nil {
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

	return &accountResponse, nil
}
func (c *AccountClient) GetAccounts(ctx context.Context, param db_pgnflt.PgnFltQueryParams) (*GetAccounts, error) {

	errorResponse := ErrorResponse{}
	accResult := &GetAccounts{}

	// Define the HTTP client and request
	client := http.Client{}
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, fmt.Sprintf("%s/%s", c.URL, "v1/accounts"), nil)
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

	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode >= 400 {
		if err := json.NewDecoder(response.Body).Decode(&errorResponse); err != nil {
			return nil, err
		}
	}

	if err := json.NewDecoder(response.Body).Decode(accResult); err != nil {
		return nil, err
	}
	if err != nil {
		errResp := ErrorResponse{}
		if errorResponse != errResp {
			return nil, fmt.Errorf(errorResponse.Error.ErrorMessage)
		}
		return nil, err
	}

	return accResult, nil
}

func (c *AccountClient) GetAccount(ctX context.Context, id string) (*AccountResponse, error) {
	errorResponse := ErrorResponse{}
	accResult := AccountResponse{}

	// Define the HTTP client and request
	request, err := http.NewRequest(http.MethodGet, fmt.Sprintf("%s/%s/%s", c.URL, "v1/accounts", id), nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("Content-Type", "application/json")

	// Create a httpstat powered context
	var result httpstat.Result
	ctx := httpstat.WithHTTPStat(ctX, &result)
	request = request.WithContext(ctx)

	// set basic auth with the product id and key
	request.SetBasicAuth(c.ProductID, c.Secret)

	// Call the HTTP endpoint with retry functionality
	err = retry.Do(func() error {
		client := http.Client{}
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
		if err := json.NewDecoder(response.Body).Decode(&accResult); err != nil {
			return err
		}

		return nil
	}, c.RetryOptions...)

	if err != nil {
		errResp := ErrorResponse{}
		if errorResponse != errResp {
			return nil, fmt.Errorf(errorResponse.Error.ErrorMessage)
		}
		return nil, err
	}

	return &accResult, nil
}

func (c *AccountClient) GetAccountByHolder(ctx context.Context, accountHolder string) (*GetAccountsResponse, error) {

	errorResponse := ErrorResponse{}
	accResult := &GetAccountsResponse{}

	// Define the HTTP client and request
	client := http.DefaultClient
	request, err := http.NewRequestWithContext(context.Background(), http.MethodGet, fmt.Sprintf("%s/%s/%s", c.URL, "v1/accounts/account_holder", accountHolder), nil)
	if err != nil {
		return nil, err
	}
	// set basic auth with the product id and key
	request.SetBasicAuth(c.ProductID, c.Secret)
	request = request.WithContext(ctx)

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

		if err := json.NewDecoder(response.Body).Decode(accResult); err != nil {
			return err
		}

		return nil
	}, c.RetryOptions...)

	if err != nil {
		return nil, err
	}
	errResp := ErrorResponse{}
	if errorResponse != errResp {
		return nil, fmt.Errorf(errorResponse.Error.ErrorMessage)
	}
	return accResult, nil
}

func (c *AccountClient) ChangeStatus(ctx context.Context, id string, status AccountStatus) (*AccountResponse, error) {

	errorResponse := ErrorResponse{}
	accResult := &AccountResponse{}

	// Define the HTTP client and request
	client := http.DefaultClient
	request, err := http.NewRequestWithContext(context.Background(), http.MethodPut, fmt.Sprintf("%s/%s", c.URL, "v1/accounts/"+id+"/status/"+string(status)), nil)
	if err != nil {
		return nil, err
	}
	// set basic auth with the product id and key
	request.SetBasicAuth(c.ProductID, c.Secret)
	request = request.WithContext(ctx)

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

		if err := json.NewDecoder(response.Body).Decode(accResult); err != nil {
			return err
		}

		return nil
	}, c.RetryOptions...)

	if err != nil {
		return nil, err
	}
	errResp := ErrorResponse{}
	if errorResponse != errResp {
		return nil, fmt.Errorf(errorResponse.Error.ErrorMessage)
	}
	return accResult, nil

}
