package opa

import (
	"context"
	"net/http"
	"strings"
)

func (o *opaclient) CreateRole(ctx context.Context, authParam Request, role CreateRole) (*Role, error) {
	errorResponse := &ErrorResponse{}

	var successResponse struct {
		OK   bool `json:"ok"`
		Data Role `json:"data,omitempty"`
	}

	if err := DoRequest(
		ctx,
		http.MethodPost,
		o.url+"/v1/roles", func(r *http.Request) {
			o.GetAuthParameters(r, authParam)
			r.SetBasicAuth(o.serviceID, o.password)
		},
		role,
		&successResponse,
		errorResponse,
	); err != nil {
		if strings.Contains(err.Error(), "request failed") {
			return nil, errorResponse
		}

		return nil, err
	}

	return &successResponse.Data, nil
}

func (o *opaclient) GetRoles(ctx context.Context, authParam Request, filter string) (*RoleList, error) {
	errorResponse := &ErrorResponse{}

	var successResponse struct {
		OK bool `json:"ok"`
		RoleList
	}

	if err := DoRequest(
		ctx,
		http.MethodGet,
		o.url+"/v1/roles?"+filter,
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

	return &successResponse.RoleList, nil
}

func (o *opaclient) UpdateRole(ctx context.Context, authParam Request, param UpdateRole) error {
	errorResponse := &ErrorResponse{}

	if err := DoRequest(
		ctx,
		http.MethodPut,
		o.url+"/v1/roles/"+param.RoleID,
		func(r *http.Request) {
			o.GetAuthParameters(r, authParam)
			r.SetBasicAuth(o.serviceID, o.password)
		},
		param.Permissions,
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

func (o *opaclient) UpdateRoleStatus(ctx context.Context, authParam Request, param UpdateRoleStatus) error {
	errorResponse := &ErrorResponse{}

	if err := DoRequest(
		ctx,
		http.MethodPatch,
		o.url+"/v1/roles/"+param.RoleID+"/status",
		func(r *http.Request) {
			o.GetAuthParameters(r, authParam)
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

func (o *opaclient) GetRole(ctx context.Context, authParam Request, roleID string) (*Role, error) {
	errorResponse := &ErrorResponse{}

	var successResponse struct {
		OK   bool  `json:"ok"`
		Data *Role `json:"data,omitempty"`
	}

	if err := DoRequest(
		ctx,
		http.MethodGet,
		o.url+"/v1/roles/"+roleID,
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

func (o *opaclient) DeleteRole(ctx context.Context, authParam Request, roleID string) error {
	errorResponse := &ErrorResponse{}

	if err := DoRequest(ctx,
		http.MethodDelete,
		o.url+"/v1/roles/"+roleID,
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
