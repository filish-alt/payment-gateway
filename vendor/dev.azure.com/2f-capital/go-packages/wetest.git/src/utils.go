package src

import (
	"strings"
)

// GetRedirectURLQueryParams returns the query params of the redirectURL
// It might panic if the response contains invalid query param formatting
func (a *ApiTest) GetRedirectURLQueryParams() map[string]string {
	_, queryParams, found := strings.Cut(a.Response.Header().Get("Location"), "?")
	if !found || queryParams == "" {
		return map[string]string{}
	}
	queryParamsSlice := strings.Split(queryParams, "&")
	queryParamsMap := map[string]string{}
	for _, queryParam := range queryParamsSlice {
		keyValue := strings.Split(queryParam, "=")
		queryParamsMap[keyValue[0]] = keyValue[1]
	}
	return queryParamsMap
}

// GetTrimmedRedirectURL returns the redirect URL of the response without the query parameters
func (a *ApiTest) GetTrimmedRedirectURL() string {
	url, _, _ := strings.Cut(a.Response.Header().Get("Location"), "?")
	return url
}
