package opa

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type Tenant struct {
	// ID is the unique identifier for the tenant.
	// It is automatically generated when the tenant is registered.
	ID string `json:"id"`
	//TenantName is the name of the tenant
	TenantName string `json:"tenant_name"`
	// DomainID is the id of the domain the tenant is in.
	DomainID string `json:"domain_id"`
	// Status is the status of the role.
	Status string `json:"status,omitempty"`
}

type CreateTenant struct {
	//TenantName is the name of the tenant
	TenantName string `json:"tenant_name"`
	// DomainID is the id of the domain the tenant is in.
	DomainID string `json:"domain_id"`
}

func (d CreateTenant) Validate() error {
	return validation.ValidateStruct(&d,
		validation.Field(&d.TenantName, validation.Required.Error("tenant name can not be blank")),
		validation.Field(&d.DomainID, validation.Required.Error("domain id is required")),
	)
}

type UpdateTenantStatus struct {
	Tenant string `json:"tenant"`
	UpdateStatusBody
}

func (u UpdateTenantStatus) Validate() error {
	return validation.ValidateStruct(&u,
		validation.Field(&u.Tenant, validation.Required.Error("tenant is required")),
		validation.Field(&u.Status,
			validation.Required.Error("status is required"),
			validation.In(Active, Inactive).Error("invalid status"),
		),
	)
}
