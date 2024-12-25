package mock

import (
	"context"
	"fmt"
	"time"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"github.com/google/uuid"
)

func (o *opaclient) CreateRole(ctx context.Context, authParam opa.Request, role opa.CreateRole) (*opa.Role, error) {

	roleData := &opa.Role{
		Name:        role.Name,
		Permissions: role.PermissionsID,
		CreatedAt:   time.Now(),
		ID:          uuid.NewString(),
		Status:      "ACTIVE",
	}

	for _, role := range o.Service.Tenants[authParam.Tenant].Roles {
		if role.Name == roleData.Name {
			return nil, fmt.Errorf("role with this name already exists")
		}
	}

	o.Service.Tenants[authParam.Tenant].Roles[roleData.ID] = roleData

	return roleData, nil
}
func (o *opaclient) GetRoles(ctx context.Context, authParam opa.Request, filter string) (*opa.RoleList, error) {

	var roles []opa.Role

	for _, role := range o.Service.Tenants[authParam.Tenant].Roles {
		roles = append(roles, *role)
	}

	return &opa.RoleList{Data: roles}, nil
}

func (o *opaclient) UpdateRole(ctx context.Context, authParam opa.Request, role opa.UpdateRole) error {

	for _, r := range o.Service.Tenants[authParam.Tenant].Roles {
		if role.RoleID == r.ID {
			r.Permissions = role.Permissions.PermissionsID
			return nil
		}
	}

	return fmt.Errorf("role not found")
}

func (o *opaclient) UpdateRoleStatus(ctx context.Context, authParam opa.Request, role opa.UpdateRoleStatus) error {

	for _, r := range o.Service.Tenants[authParam.Tenant].Roles {
		if role.RoleID == r.ID {
			r.Status = role.Status
			return nil
		}
	}

	return fmt.Errorf("role not found")
}

func (o *opaclient) GetRole(ctx context.Context, authParam opa.Request, roleID string) (*opa.Role, error) {

	for _, r := range o.Service.Tenants[authParam.Tenant].Roles {
		if r.ID == roleID {
			role := &opa.Role{
				Name:      r.Name,
				CreatedAt: r.CreatedAt,
				ID:        r.ID,
				Status:    r.Status,
				UpdatedAt: r.UpdatedAt,
				DeletedAt: r.DeletedAt,
			}

			for _, p := range r.Permissions {

				permission, err := o.GetPermission(ctx, authParam, p)
				if err != nil {
					return nil, err
				}

				role.Permissions = append(role.Permissions, permission.Name)
			}

			return role, nil
		}
	}

	return nil, fmt.Errorf("role not found")
}

func (o *opaclient) DeleteRole(ctx context.Context, authParam opa.Request, roleID string) error {
	for _, r := range o.Service.Tenants[authParam.Tenant].Roles {
		if r.ID == roleID {
			delete(o.Service.Tenants[authParam.Tenant].Roles, roleID)
			return nil
		}
	}

	return fmt.Errorf("role not found")
}

func (o *opaclient) eligiblePermssions(role *opa.Role, tenant string, filter func(permission opa.Permission) bool) []opa.Permission {
	permissions := []opa.Permission{}

	for _, p := range role.Permissions {

		for _, v := range o.Service.Tenants[tenant].Permissions {
			if v.Name == p {
				if filter == nil || filter(*v) {
					permissions = append(permissions, *v)
				}
			}
		}

		if domain, ok := o.Service.Domain[o.Service.Tenants[tenant].DomainID]; ok {
			for _, v := range domain.Permissions {
				if v.Name == p {
					if filter == nil || filter(*v) {
						permissions = append(permissions, *v)
					}
				}
			}
		}
	}

	return permissions
}
