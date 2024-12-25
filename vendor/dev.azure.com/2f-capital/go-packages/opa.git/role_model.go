package opa

import (
	"fmt"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/google/uuid"
)

type CreateRole struct {
	// Name is the name of the role.
	Name string `json:"name"`
	// PermissionID is the list of permissions id's.
	PermissionsID []string `json:"permissions_id"`
}

func (r CreateRole) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.Name, validation.Required.Error("role name is required")),
		validation.Field(&r.PermissionsID,
			validation.Required.Error("at least one permission is required"),
			validation.By(validatePermissions),
		),
	)
}
func validatePermissions(id interface{}) error {
	pID, ok := id.([]string)
	if !ok {
		return fmt.Errorf("invalid permission id")
	}

	for _, id := range pID {
		if _, err := uuid.Parse(id); err != nil {
			return fmt.Errorf("invalid permission id")
		}
	}

	return nil
}

type RoleList struct {
	Data     []Role   `json:"data"`
	MetaData MetaData `json:"meta_data,omitempty"`
}
type Role struct {
	// ID is the unique identifier for the service.
	// It is automatically generated when the role is created.
	ID string `json:"id,omitempty"`
	// Name is the name of the role.
	Name string `json:"name,omitempty"`
	// Permissions are the list of permissions names this role contains
	Permissions []string `json:"permissions,omitempty"`
	// Status is the status of the role.
	Status string `json:"status,omitempty"`
	// DeletedAt is the time this service was created.
	DeletedAt time.Time `json:"-"`
	// CreatedAt is the time this service was created.
	CreatedAt time.Time `json:"created_at,omitempty"`
	// UpdatedAt is the time this service was last updated.
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}

type UpdateRole struct {
	// RoleID is the name of the role.
	RoleID string `json:"role_id"`
	// PermissionID is the list of permissions id's.
	Permissions UpdateRoleBody
}
type UpdateRoleBody struct {
	// PermissionID is the list of permissions id's.
	PermissionsID []string `json:"permissions_id"`
}

func (r UpdateRole) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.RoleID, validation.Required.Error("role id is required"), is.UUID.Error("invalid role id")),
		validation.Field(&r.Permissions),
	)
}
func (r UpdateRoleBody) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.PermissionsID,
			validation.Required.Error("at least one permission is required"),
			validation.By(validatePermissions),
		),
	)
}

type UpdateRoleStatus struct {
	RoleID string `json:"role_id"`
	UpdateStatusBody
}
type UpdateStatusBody struct {
	Status string `json:"status"`
}

func (r UpdateRoleStatus) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.RoleID, validation.Required.Error("role id is required"), is.UUID.Error("invalid role id")),
		validation.Field(&r.Status,
			validation.Required.Error("status is required"),
			validation.In(Active, Inactive).Error("invalid status"),
		),
	)
}
