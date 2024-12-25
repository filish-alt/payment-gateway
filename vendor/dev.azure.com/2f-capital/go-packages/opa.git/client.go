package opa

import (
	"context"
	"net/http"
	"strings"
)

const (
	Allow    = "allow"
	Deny     = "deny"
	Active   = "ACTIVE"
	Inactive = "INACTIVE"
)

type Client interface {
	Authorize(ctx context.Context, request Request) (bool, error)
	CreateTenant(ctx context.Context, param CreateTenant) error
	CreateTenantPermission(ctx context.Context, authParam Request, param RegisterTenantPermission) (*Permission, error)
	RegisterPermission(ctx context.Context, param RegisterPermission) error
	BulkCreatePermission(ctx context.Context, param []RegisterPermission) error
	GetPermissions(ctx context.Context, authParam Request) ([]Permission, error)
	CreateRole(ctx context.Context, authParam Request, role CreateRole) (*Role, error)
	AssignRole(ctx context.Context, authParam Request, role AssignRole) error
	SystemAssignRole(ctx context.Context, role TenantUsersRole) error
	GetRoles(ctx context.Context, authParam Request, filter string) (*RoleList, error)
	UpdateRole(ctx context.Context, authParam Request, param UpdateRole) error
	UpdateUserRoleStatus(ctx context.Context, authParam Request, param UpdateUserRoleStatus) error
	UpdateTenantStatus(ctx context.Context, param UpdateTenantStatus) error
	RevokeRole(ctx context.Context, authParam Request, param RevokeUserRole) error
	GetUserPermissionWithInTheDomain(ctx context.Context, subject, domain string) ([]DomainPermissions, error)
	UpdateRoleStatus(ctx context.Context, authParam Request, param UpdateRoleStatus) error
	GetUserPermissionsWithinTenant(ctx context.Context, userTenant UserTenant) ([]Permission, error)
	GetRole(ctx context.Context, authParam Request, roleID string) (*Role, error)
	UpdatePermissionStatus(ctx context.Context, authParam Request, update UpdatePermissionStatus) error
	GetPermission(ctx context.Context, authParam Request, permissionID string) (*Permission, error)
	DeleteRole(ctx context.Context, authParam Request, roleID string) error
	DeletePermission(ctx context.Context, authParam Request, permissionID string) error
	GetUsersRolesWithinTenant(ctx context.Context, authParam Request, filter string) (*TenantUsersRoles, error)
	UpdateTenantAdminRoleStatus(ctx context.Context, authParam Request, tenant string,
		param UpdateUserRoleStatus) error
}

type opaclient struct {
	serviceID string
	password  string
	url       string
}

func Init(serviceID, password, url string) Client {
	return &opaclient{
		serviceID: serviceID,
		password:  password,
		url:       url,
	}
}

func (o *opaclient) GetAuthParameters(r *http.Request, authParam Request) {
	r.Header.Add("x-subject", authParam.Subject)
	r.Header.Add("x-action", authParam.Action)
	r.Header.Add("x-tenant", authParam.Tenant)
	r.Header.Add("x-resource", authParam.Resource)
	r.Header.Add("x-fields", strings.Join(authParam.Fields, ","))
}
