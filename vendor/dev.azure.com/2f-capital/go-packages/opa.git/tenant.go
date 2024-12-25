package opa

import (
	"context"
	"net/http"
	"strings"
)

func (o *opaclient) CreateTenant(ctx context.Context, param CreateTenant) error {
	errorResponse := &ErrorResponse{}

	if err := DoRequest(
		ctx,
		http.MethodPost,
		o.url+"/v1/tenants",
		func(r *http.Request) {
			r.SetBasicAuth(o.serviceID, o.password)
		},
		param,
		nil,
		errorResponse,
	); err != nil {
		if strings.Contains(err.Error(), "request failed") {
			return errorResponse
		}

		return err
	}

	return nil
}

func (o *opaclient) UpdateTenantStatus(ctx context.Context, param UpdateTenantStatus) error {
	errorResponse := &ErrorResponse{}

	if err := DoRequest(
		ctx,
		http.MethodPatch,
		o.url+"/v1/tenants/"+param.Tenant+"/status",
		func(r *http.Request) {
			r.SetBasicAuth(o.serviceID, o.password)
		},
		param.UpdateStatusBody,
		nil,
		errorResponse,
	); err != nil {
		if strings.Contains(err.Error(), "request failed") {
			return errorResponse
		}

		return err
	}

	return nil
}
