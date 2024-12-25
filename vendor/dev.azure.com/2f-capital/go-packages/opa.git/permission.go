package opa

import (
	"context"
	"net/http"
	"strings"
)

func (o *opaclient) CreateTenantPermission(
	ctx context.Context,
	authParam Request,
	body RegisterTenantPermission,
) (*Permission, error) {
	errorResponse := &ErrorResponse{}

	var successResponse struct {
		OK   bool        `json:"ok"`
		Data *Permission `json:"data,omitempty"`
	}

	if err := DoRequest(
		ctx,
		http.MethodPost,
		o.url+"/v1/tenants/permissions",
		func(r *http.Request) {
			o.GetAuthParameters(r, authParam)
			r.SetBasicAuth(o.serviceID, o.password)
		},
		nil,
		&successResponse,
		errorResponse,
	); err != nil {
		if strings.Contains(err.Error(), "request failed") {
			return nil, errorResponse
		}

		return nil, err
	}
	return successResponse.Data, nil
}

func (o *opaclient) RegisterPermission(ctx context.Context, param RegisterPermission) error {
	errorResponse := &ErrorResponse{}

	if err := DoRequest(
		ctx,
		http.MethodPost,
		o.url+"/v1/permissions",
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

func (o *opaclient) BulkCreatePermission(ctx context.Context, param []RegisterPermission) error {
	errorResponse := &ErrorResponse{}

	if err := DoRequest(
		ctx,
		http.MethodPost,
		o.url+"/v1/permissions/bulk",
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

func (o *opaclient) GetPermissions(ctx context.Context, authParam Request) ([]Permission, error) {
	errorResponse := &ErrorResponse{}

	var successResponse struct {
		OK   bool         `json:"ok"`
		Data []Permission `json:"data,omitempty"`
	}

	if err := DoRequest(
		ctx,
		http.MethodGet,
		o.url+"/v1/permissions",
		func(r *http.Request) {
			o.GetAuthParameters(r, authParam)
			r.SetBasicAuth(o.serviceID, o.password)
		},
		nil,
		&successResponse,
		errorResponse,
	); err != nil {
		if strings.Contains(err.Error(), "request failed") {
			return nil, errorResponse
		}

		return nil, err
	}

	return successResponse.Data, nil
}

func (o *opaclient) UpdatePermissionStatus(
	ctx context.Context,
	authParam Request,
	update UpdatePermissionStatus,
) error {
	errorResponse := &ErrorResponse{}

	if err := DoRequest(
		ctx,
		http.MethodPatch,
		o.url+"/v1/permissions/"+update.PermissionID+"/status",
		func(r *http.Request) {
			o.GetAuthParameters(r, authParam)
			r.SetBasicAuth(o.serviceID, o.password)
		},
		update.UpdateStatusBody,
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

func (o *opaclient) GetPermission(ctx context.Context, authParam Request, permissionID string) (*Permission, error) {
	errorResponse := &ErrorResponse{}

	var successResponse struct {
		OK   bool        `json:"ok"`
		Data *Permission `json:"data,omitempty"`
	}

	if err := DoRequest(
		ctx,
		http.MethodGet,
		o.url+"/v1/permissions/"+permissionID,
		func(r *http.Request) {
			o.GetAuthParameters(r, authParam)
			r.SetBasicAuth(o.serviceID, o.password)
		},
		nil,
		&successResponse,
		errorResponse,
	); err != nil {
		if strings.Contains(err.Error(), "request failed") {
			return nil, errorResponse
		}

		return nil, err
	}

	return successResponse.Data, nil
}

func (o *opaclient) DeletePermission(ctx context.Context, authParam Request, permissionID string) error {
	errorResponse := &ErrorResponse{}

	if err := DoRequest(
		ctx,
		http.MethodDelete,
		o.url+"/v1/permissions/"+permissionID,
		func(r *http.Request) {
			o.GetAuthParameters(r, authParam)
			r.SetBasicAuth(o.serviceID, o.password)
		},
		nil,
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
