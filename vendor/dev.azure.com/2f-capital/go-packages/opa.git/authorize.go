package opa

import (
	"context"
	"net/http"
	"strings"
)

func (o *opaclient) Authorize(ctx context.Context, param Request) (bool, error) {
	errorResponse := &ErrorResponse{}

	var successResponse struct {
		OK   bool `json:"ok"`
		Data bool `json:"data,omitempty"`
	}

	if err := DoRequest(
		ctx,
		http.MethodPost,
		o.url+"/v1/authorize",
		func(r *http.Request) {
			r.SetBasicAuth(o.serviceID, o.password)
		},
		param,
		&successResponse,
		errorResponse,
	); err != nil {
		if strings.Contains(err.Error(), "request failed") {
			return false, errorResponse
		}

		return false, err
	}

	return successResponse.Data, nil
}
