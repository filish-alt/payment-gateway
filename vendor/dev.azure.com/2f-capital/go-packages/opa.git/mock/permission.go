package mock

import (
	"context"
	"fmt"
	"time"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"github.com/google/uuid"
)

func (o *opaclient) CreateTenantPermission(
	ctx context.Context,
	authParam opa.Request,
	body opa.RegisterTenantPermission,
) (*opa.Permission, error) {

	if tenant, ok := o.Service.Tenants[authParam.Tenant]; ok {
		for _, p := range tenant.Permissions {
			if p.Name == body.Name {
				return nil, fmt.Errorf("permission name already exists")
			}
		}

		permissionData := opa.Permission{
			Name:           body.Name,
			Description:    body.Description,
			Tenant:         authParam.Tenant,
			CreatedAt:      time.Now(),
			ServiceID:      o.Service.ID,
			Status:         "ACTIVE",
			ID:             uuid.NewString(),
			Statement:      body.Statement,
			DeleteOrUpdate: true,
		}

		tenant.Permissions[permissionData.ID] = &permissionData
		return &permissionData, nil
	}

	return nil, fmt.Errorf("unable to register permission")
}

func (o *opaclient) RegisterPermission(ctx context.Context, param opa.RegisterPermission) error {

	pID := uuid.NewString()
	for _, v := range param.Domains {
		if domain, ok := o.Service.Domain[v]; ok {

			domain.Permissions[pID] = &opa.Permission{
				Name:        param.Name,
				Description: param.Description,
				Domains:     []string{domain.ID},
				CreatedAt:   time.Now(),
				ServiceID:   o.Service.ID,
				Status:      "ACTIVE",
				ID:          pID,
				Statement:   param.Statement,
			}
		}
	}

	return nil
}
func (o *opaclient) BulkCreatePermission(ctx context.Context, permissions []opa.RegisterPermission) error {
	for k := range permissions {
		pID := uuid.NewString()

		for _, v := range permissions[k].Domains {
			if domain, ok := o.Service.Domain[v]; ok {

				domain.Permissions[pID] = &opa.Permission{
					Name:        permissions[k].Name,
					Description: permissions[k].Description,
					Domains:     []string{domain.ID},
					CreatedAt:   time.Now(),
					ServiceID:   o.Service.ID,
					Status:      "ACTIVE",
					ID:          pID,
					Statement:   permissions[k].Statement,
				}
			}
		}

	}

	return nil
}

func (o *opaclient) GetPermissions(ctx context.Context, authParam opa.Request) ([]opa.Permission, error) {

	if tenant, ok := o.Service.Tenants[authParam.Tenant]; ok {
		var permission []opa.Permission

		for _, v := range tenant.Permissions {
			permission = append(permission, *v)
		}

		if domain, ok := o.Service.Domain[tenant.DomainID]; ok {
			for _, v := range domain.Permissions {
				permission = append(permission, *v)
			}
		}

		return permission, nil
	}

	return nil, fmt.Errorf("tenant not found")
}

func (o *opaclient) UpdatePermissionStatus(
	ctx context.Context,
	authParam opa.Request,
	update opa.UpdatePermissionStatus,
) error {
	

	if tenant, ok := o.Service.Tenants[authParam.Tenant]; ok {
		for _, v := range tenant.Permissions {
			if v.ID == update.PermissionID {
				v.Status = update.Status
				return nil
			}
		}
	}

	return fmt.Errorf("permission not found")
}

func (o *opaclient) GetPermission(
	ctx context.Context,
	authParam opa.Request,
	permissionID string) (*opa.Permission, error) {

	if tenant, ok := o.Service.Tenants[authParam.Tenant]; ok {
		for _, v := range tenant.Permissions {
			if v.ID == permissionID {
				return v, nil
			}
		}
		if domain, ok := o.Service.Domain[tenant.DomainID]; ok {
			for _, v := range domain.Permissions {
				if v.ID == permissionID {
					return v, nil
				}
			}
		}
	}

	return nil, fmt.Errorf("permission does not exist")
}

func (o *opaclient) DeletePermission(
	ctx context.Context,
	authParam opa.Request,
	permissionID string) error {
	if tenant, ok := o.Service.Tenants[authParam.Tenant]; ok {
		for _, v := range tenant.Permissions {
			if v.ID == permissionID {
				delete(tenant.Permissions, permissionID)
				return nil
			}
		}
	}

	return fmt.Errorf("permission not found")
}
