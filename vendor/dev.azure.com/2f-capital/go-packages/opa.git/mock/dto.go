package mock

import (
	"time"

	"dev.azure.com/2f-capital/go-packages/opa.git"
)

type opaclient struct {
	Service Service
}

type Service struct {
	// ID is the unique identifier for the service.
	// It is automatically generated when the service is created.
	ID string `json:"id,omitempty"`
	// Status is the current status of the service.
	// It is set to false by default.
	Status string `json:"status,omitempty"`
	// Password is the secret the service uses to authenticate itself.
	// It is automatically generated when the service is created.
	Password string `json:"password,omitempty"`
	// Admin is the user with all the permissions.
	Admin   string `json:"admin,omitempty"`
	Tenants map[string]*Tenant
	Domain  map[string]*Domain `json:"domain,omitempty"`
}

type Domain struct {
	// ID is the unique identifier for the domain.
	// It is automatically generated when the domain is created.
	ID string `json:"id,omitempty"`
	// // Permissions is the list of permissions the domain has.
	Permissions map[string]*opa.Permission `json:"permissions,omitempty"`
}

type Tenant struct {
	//TenantName is the name of the tenant
	TenantName string `json:"tenant_name"`
	// DomainID is the id of the domain the tenant is in.
	DomainID string `json:"domain_id"`
	// Status is the status of the role.
	Status      string                     `json:"status,omitempty"`
	Permissions map[string]*opa.Permission `json:"permissions,omitempty"`
	Roles       map[string]*opa.Role       `json:"roles,omitempty"`
	Users       map[string]*User
}

type User struct {
	Status string
	Role   []*Role
	ID     string `json:"id"`
}

type Role struct {
	UserRoleStatus string
	DeletedAt      time.Time
	ID             string `json:"id"`
}
