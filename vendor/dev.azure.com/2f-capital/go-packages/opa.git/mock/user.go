package mock

import (
	"context"
	"fmt"
	"time"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"github.com/google/uuid"
)

func (o *opaclient) AssignRole(ctx context.Context, authParam opa.Request, role opa.AssignRole) error {
	return o.SystemAssignRole(
		ctx,
		opa.TenantUsersRole{
			RoleTenant: opa.RoleTenant{
				TenantName: authParam.Tenant,
				RoleID:     role.RoleID,
			},
			UserID: role.UserID,
		},
	)
}

func (o *opaclient) UpdateUserRoleStatus(
	ctx context.Context,
	authParam opa.Request,
	param opa.UpdateUserRoleStatus,
) error {
	tenant, ok := o.Service.Tenants[authParam.Tenant]
	if !ok {
		return fmt.Errorf("tenant not found")
	}

	user, ok := tenant.Users[param.UserID]
	if !ok {
		return fmt.Errorf("user not found")
	}

	for _, role := range user.Role {
		if role.ID == param.RoleID {
			role.UserRoleStatus = param.Status
			return nil
		}
	}

	return fmt.Errorf("unable to update the user's role")
}

func (o *opaclient) RevokeRole(ctx context.Context, authParam opa.Request, role opa.RevokeUserRole) error {

	tenant, ok := o.Service.Tenants[authParam.Tenant]
	if !ok {
		return fmt.Errorf("tenant not found")
	}

	user, ok := tenant.Users[role.UserID]
	if !ok {
		return fmt.Errorf("user not found")
	}

	for _, r := range user.Role {
		if r.ID == role.RevokeRole.RoleID {
			r.DeletedAt = time.Now()
			return nil
		}
	}

	return fmt.Errorf("unable to revoke the user's role")
}

func (o *opaclient) GetUserPermissionWithInTheDomain(ctx context.Context,
	subject,
	domain string,
) ([]opa.DomainPermissions, error) {
	var domainPermissions []opa.DomainPermissions

	for _, tenant := range o.Service.Tenants {
		var permissions []opa.Permission
		if user, ok := tenant.Users[subject]; ok && tenant.DomainID == domain {

			for _, r := range user.Role {
				if !r.DeletedAt.IsZero() {
					continue
				}
				role, err := o.GetRole(context.Background(), opa.Request{Tenant: tenant.TenantName}, r.ID)
				if err != nil {
					return nil, err
				}

				permissions = o.eligiblePermssions(role, tenant.TenantName, nil)
			}
		}
		domainPermissions = append(domainPermissions, opa.DomainPermissions{
			Tenant:      tenant.TenantName,
			Permissions: permissions,
		})
	}

	return domainPermissions, nil
}

func (o *opaclient) GetUserPermissionsWithinTenant(ctx context.Context, role opa.UserTenant) ([]opa.Permission, error) {
	permissions := []opa.Permission{}

	if tenant, ok := o.Service.Tenants[role.TenantID]; ok {
		if user, ok := tenant.Users[role.UserID]; ok {

			for _, r := range user.Role {
				if !r.DeletedAt.IsZero() {
					continue
				}
				role, err := o.GetRole(context.Background(), opa.Request{Tenant: role.TenantID}, r.ID)
				if err != nil {
					return nil, err
				}

				permissions = o.eligiblePermssions(role, tenant.TenantName, nil)
			}
		}

	}

	return permissions, nil
}

func (o *opaclient) SystemAssignRole(ctx context.Context, tur opa.TenantUsersRole) error {

	tenant, ok := o.Service.Tenants[tur.TenantName]
	if !ok {
		return fmt.Errorf("tenant not found")
	}

	role, ok := tenant.Roles[tur.RoleID]
	if !ok {
		return fmt.Errorf("role not found")
	}

	newRole := &Role{
		ID:             role.ID,
		UserRoleStatus: "ACTIVE",
	}

	user, ok := tenant.Users[tur.UserID]
	if !ok {
		tenant.Users[tur.UserID] = &User{
			Status: "ACTIVE",
			Role:   append([]*Role{}, newRole),
			ID:     tur.UserID,
		}
		return nil
	}

	for _, r := range user.Role {
		if r.ID == tur.RoleID && r.DeletedAt.IsZero() {
			return fmt.Errorf("user already has this role")
		}
	}

	user.Role = append(user.Role, newRole)

	return nil
}

func (o *opaclient) GetUsersRolesWithinTenant(
	ctx context.Context,
	authParam opa.Request,
	filter string,
) (*opa.TenantUsersRoles, error) {
	usersRoles := []opa.UsersWithRole{}

	tenant, ok := o.Service.Tenants[authParam.Tenant]
	if !ok {
		return nil, fmt.Errorf("tenant not found")
	}

	for _, users := range tenant.Users {
		roles := []opa.UserTenantRole{}
		for _, role := range users.Role {
			if role.DeletedAt.IsZero() {
				r, err := o.GetRole(ctx, authParam, role.ID)
				if err != nil {
					return nil, err
				}

				roles = append(roles, opa.UserTenantRole{
					RoleName: r.Name,
					Status:   r.Status,
					ID:       uuid.MustParse(role.ID),
				})
			}
		}

		usersRoles = append(usersRoles, opa.UsersWithRole{
			UserID: uuid.MustParse(users.ID),
			Roles:  roles,
		})
	}

	return &opa.TenantUsersRoles{Data: usersRoles, MetaData: opa.MetaData{
		Total: int64(len(usersRoles)),
	}}, nil
}

func (o *opaclient) UpdateTenantAdminRoleStatus(ctx context.Context, authParam opa.Request, corporateID string,
	param opa.UpdateUserRoleStatus) error {

	tenant, ok := o.Service.Tenants[corporateID]
	if !ok {
		return fmt.Errorf("tenant not found")
	}
	for _, user := range tenant.Users {
		for i, role := range user.Role {
			if !role.DeletedAt.IsZero() && role.ID == param.RoleID && param.UserID == user.ID {
				user.Role[i].UserRoleStatus = "INACTIVE"
				return nil
			} else if !role.DeletedAt.IsZero() && param.UserID == user.ID {
				user.Role[i].UserRoleStatus = "ACTIVE"
				return nil
			}
		}
	}

	return fmt.Errorf("unable to update the user's role")
}
