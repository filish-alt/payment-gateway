package opa

import (
	"context"
	"net/http"
	"strings"
)

func (o *opaclient) AssignRole(ctx context.Context, authParam Request, role AssignRole) error {
	errorResponse := &ErrorResponse{}

	if err := DoRequest(
		ctx,
		http.MethodPost,
		o.url+"/v1/roles/"+role.RoleID+"/users/"+role.UserID,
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

func (o *opaclient) UpdateUserRoleStatus(ctx context.Context, authParam Request, param UpdateUserRoleStatus) error {
	errorResponse := &ErrorResponse{}

	if err := DoRequest(
		ctx,
		http.MethodPatch,
		o.url+"/v1/users/"+param.UserID+"/roles/"+param.RoleID+"/status",
		func(r *http.Request) {
			o.GetAuthParameters(r, authParam)
			r.SetBasicAuth(o.serviceID, o.password)
		},
		param.UserRoleStatus,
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

func (o *opaclient) RevokeRole(ctx context.Context, authParam Request, revokeRole RevokeUserRole) error {
	errorResponse := &ErrorResponse{}

	if err := DoRequest(
		ctx,
		http.MethodPatch,
		o.url+"/v1/roles/"+revokeRole.RoleID+"/users/"+revokeRole.UserID,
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

func (o *opaclient) GetUserPermissionWithInTheDomain(
	ctx context.Context,
	subject, domain string,
) ([]DomainPermissions, error) {
	errorResponse := &ErrorResponse{}

	var successResponse struct {
		OK   bool                `json:"ok"`
		Data []DomainPermissions `json:"data"`
	}

	if err := DoRequest(
		ctx,
		http.MethodGet,
		o.url+"/v1/users/"+subject+"/domains/"+domain+"/permissions",
		func(r *http.Request) {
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

func (o *opaclient) GetUserPermissionsWithinTenant(ctx context.Context, userTenant UserTenant) ([]Permission, error) {
	errorResponse := &ErrorResponse{}

	var successResponse struct {
		OK   bool         `json:"ok"`
		Data []Permission `json:"data"`
	}

	if err := DoRequest(
		ctx,
		http.MethodGet,
		o.url+"/v1/users/"+userTenant.UserID+"/tenants/"+userTenant.TenantID+"/permissions",
		func(r *http.Request) {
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

func (o *opaclient) SystemAssignRole(ctx context.Context, tur TenantUsersRole) error {
	errorResponse := &ErrorResponse{}

	if err := DoRequest(ctx, http.MethodPost, o.url+"/v1/system/users/"+tur.UserID+"/roles", func(r *http.Request) {
		r.SetBasicAuth(o.serviceID, o.password)
	}, tur.RoleTenant, nil, errorResponse); err != nil {
		if strings.Contains(err.Error(), "request failed") {
			return errorResponse
		}

		return err

	}

	return nil
}

func (o *opaclient) GetUsersRolesWithinTenant(
	ctx context.Context,
	authParam Request,
	filter string,
) (*TenantUsersRoles, error) {
	errorResponse := &ErrorResponse{}

	var successResponse struct {
		OK bool `json:"ok"`
		TenantUsersRoles
	}

	if err := DoRequest(ctx, http.MethodGet, o.url+"/v1/tenants/users?"+filter, func(r *http.Request) {
		o.GetAuthParameters(r, authParam)
		r.SetBasicAuth(o.serviceID, o.password)
	}, nil, &successResponse, errorResponse); err != nil {
		if strings.Contains(err.Error(), "request failed") {
			return nil, errorResponse
		}
		return nil, err
	}

	return &successResponse.TenantUsersRoles, nil
}

func (o *opaclient) UpdateTenantAdminRoleStatus(ctx context.Context, authParam Request, tenant string,
	param UpdateUserRoleStatus) error {
	errorResponse := &ErrorResponse{}
	if err := DoRequest(
		ctx,
		http.MethodPatch,
		o.url+"/v1/system/tenants/"+tenant+"/users/"+param.UserID+"/roles/"+param.RoleID+"/status",
		func(r *http.Request) {
			o.GetAuthParameters(r, authParam)
			r.SetBasicAuth(o.serviceID, o.password)
		},
		param.UserRoleStatus,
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
