package opa

import (
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
)

type Permission struct {
	// ID is the unique identifier for the service.
	// It is automatically generated when the permission is registered.
	ID string `json:"id"`
	// Name is the name of the permission being created
	Name string `json:"name,omitempty"`
	// Description is the description of the permission being created
	Description string `json:"description,omitempty"`
	// Statement is an object that holds the action, resource and effect of the permission being created
	Statement `json:"statement,omitempty"`
	// ServiceID is the id of the service the permission belongs to
	ServiceID string `json:"service_id,omitempty"`
	// Tenant is the scope the permissions is registered in.
	// It is set to null unless it's created by a tenant
	Tenant string `json:"tenant,omitempty"`
	// Domain is an array that holds the id of the domains the permission is accessible at
	Domains []string `json:"domains,omitempty"`
	// InheritedPermissions is the list of permissions name the permission is inheriting.
	InheritedPermissions []Permission `json:"inherited_permissions,omitempty"`
	// Status is the status of the permission.
	Status string `json:"status,omitempty"`
	// DeleteOrUpdate is a flag to specify whether the permission can be deleted or updated
	DeleteOrUpdate bool `json:"delete_or_update,omitempty"`
	// DeletedAt is the time this permission was deleted.
	DeletedAt time.Time `json:"-"`
	// CreatedAt is the time this permission was created.
	CreatedAt time.Time `json:"created_at,omitempty"`
	// UpdatedAt is the time this permission was last updated.
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

type Statement struct {
	// Effect is the effect that's taken on the permission
	// It is either allow or deny
	Effect string `json:"effect"`
	// Resource is the urn for the path that is being accessed
	Resource string `json:"resource"`
	// Action is the urn for the action(method) the user is taking on the resource
	Action string `json:"action"`
	// Fields are the attributes of the resource
	Fields []string `json:"fields"`
}

func (p RegisterPermission) Validate() error {
	return validation.ValidateStruct(&p,
		validation.Field(&p.Name, validation.Required.Error("name of the permission is required.")),
		validation.Field(&p.Description, validation.Required.Error("description of the permission is required.")),
		validation.Field(&p.Domains, validation.Required.Error("domain is required.")),
		validation.Field(&p.Statement),
	)
}

func (s Statement) Validate() error {
	return validation.ValidateStruct(&s,
		validation.Field(&s.Resource, validation.Required.Error("statement resource is required")),
		validation.Field(&s.Effect, validation.Required.Error("statement effect is required")),
		validation.Field(&s.Action, validation.Required.Error("statement action is required")),
	)
}

type RegisterPermission struct {
	// Name is the name of the permission being created
	Name string `json:"name"`
	// Description is the description of the permission being created
	Description string `json:"description"`
	// Statement is an object that holds the action, resource and effect of the permission being created
	Statement Statement `json:"statement"`
	// Domain is an array that holds the id of the domains the permission is accessible at
	Domains []string `json:"domains"`
}

type RegisterTenantPermission struct {
	// Name is the name of the permission being created
	Name string `json:"name"`
	// Description is the description of the permission being created
	Description string `json:"description"`
	// Statement is an object that holds the action, resource and effect of the permission being created
	Statement Statement `json:"statement"`
	// InheritedPermissions is the list of permissions name the permission is inheriting.
	InheritedPermissions []string `json:"inherited_permissions"`
}

func (c RegisterTenantPermission) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Name, validation.Required.Error("permission name is required")),
		validation.Field(&c.Description, validation.Required.Error("permission description is required")),
		validation.Field(&c.Statement),
	)
}

type UpdatePermissionStatus struct {
	PermissionID string `json:"permission_id"`
	UpdateStatusBody
}

func (u UpdatePermissionStatus) Validate() error {
	return validation.ValidateStruct(&u,
		validation.Field(&u.PermissionID,
			validation.Required.Error("permission id is required"),
			is.UUID.Error("invalid permission id"),
		),
		validation.Field(&u.Status,
			validation.Required.Error("status is required"),
			validation.In(Active, Inactive).Error("invalid status"),
		),
	)
}
