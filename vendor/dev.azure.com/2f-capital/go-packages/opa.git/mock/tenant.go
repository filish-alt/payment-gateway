package mock

import (
	"context"
	"fmt"

	"dev.azure.com/2f-capital/go-packages/opa.git"
)

func (o *opaclient) CreateTenant(ctx context.Context, param opa.CreateTenant) error {
	if _, ok := o.Service.Tenants[param.TenantName]; !ok {
		o.Service.Tenants[param.TenantName] = &Tenant{
			TenantName:  param.TenantName,
			DomainID:    param.DomainID,
			Status:      "ACTIVE",
			Permissions: make(map[string]*opa.Permission),
			Users:       make(map[string]*User),
			Roles:       make(map[string]*opa.Role),
		}
		return nil
	}

	return fmt.Errorf("tenant already exists")
}

func (o *opaclient) UpdateTenantStatus(ctx context.Context, param opa.UpdateTenantStatus) error {

	if tenant, ok := o.Service.Tenants[param.Tenant]; ok {
		tenant.Status = param.Status
		return nil
	}

	return fmt.Errorf("tenant not found")
}
