package opa

import (
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/google/uuid"
)

type AssignRole struct {
	//UserID is the user identifier which going to get the the role
	UserID string `json:"user_id"`
	//RoleID is id of the role which is going to be assigned to the user.
	RoleID string `json:"role_id"`
}

func (a AssignRole) Validate() error {
	return validation.ValidateStruct(
		&a,
		validation.Field(&a.UserID, validation.Required.Error("user id is required"), is.UUID.Error("invalid user id")),
		validation.Field(&a.RoleID, validation.Required.Error("role id is required"), is.UUID.Error("invalid role id")))
}

type RoleBody struct {
	Role string `json:"role"`
}

type UpdateUserRoleStatus struct {
	UserID string `json:"user_id"`
	RoleID string `json:"role_id"`
	UserRoleStatus
}
type UserRoleStatus struct {
	// Status is new status of the role that is going to replace the old one
	Status string `json:"status"`
}

func (u UpdateUserRoleStatus) Validate() error {
	return validation.ValidateStruct(&u,
		validation.Field(&u.UserID,
			validation.Required.Error("user id is required"),
			is.UUID.Error("invalid user id"),
		),
		validation.Field(&u.RoleID,
			validation.Required.Error("role id is required"),
			is.UUID.Error("invalid role id"),
		),
		validation.Field(&u.Status,
			validation.Required.Error("status is required"),
			validation.In(Active, Inactive).Error("invalid status"),
		),
	)
}

type RevokeRole struct {
	RoleID string `json:"role_id"`
}

type RevokeUserRole struct {
	UserID string `json:"user_id"`
	RevokeRole
}

func (r RevokeUserRole) Validate() error {
	return validation.ValidateStruct(&r,
		validation.Field(&r.UserID,
			validation.Required.Error("User id is required"),
			is.UUID.Error("invalid user id"),
			validation.NotIn(uuid.Nil.String()).Error("User Id is required"),
		),
		validation.Field(&r.RoleID,
			validation.Required.Error("Role id is required"),
			is.UUID.Error("invalid role id"),
			validation.NotIn(uuid.Nil.String()).Error("Role Id is required"),
		),
	)
}

type DomainPermissions struct {
	Tenant      string       `json:"tenant,omitempty"`
	Permissions []Permission `json:"permissions,omitempty"`
}

type UserTenant struct {
	UserID   string `json:"user_id"`
	TenantID string `json:"tenant_id"`
}

func (u UserTenant) Validate() error {
	return validation.ValidateStruct(&u,
		validation.Field(&u.UserID,
			validation.Required.Error("User id is required"),
			is.UUID.Error("invalid user id"),
			validation.NotIn(uuid.Nil.String()).Error("User Id is required"),
		),
		validation.Field(&u.TenantID,
			validation.Required.Error("Tenant id is required"),
		),
	)
}

type TenantUsersRole struct {
	RoleTenant
	//UserID is the user identifier which going to get the the role
	UserID string `json:"user_id"`
}

type RoleTenant struct {
	//RoleID is id of the role which is going to be assigned to the user.
	RoleID string `json:"role_id"`
	//RoleName is the name of the role which is going to be assigned to the user.
	RoleName string `json:"role_name"`
	//Tenant is the identifier of the tenant given upon creating it
	TenantName string `json:"tenant_name"`
}

func (t TenantUsersRole) Validate() error {
	return validation.ValidateStruct(
		&t,
		validation.Field(&t.TenantName, validation.Required.Error("tenant is required")),
		validation.Field(&t.UserID, is.UUID.Error("invalid user id"), validation.Required.Error("user id is required")),
		validation.Field(&t.RoleID, validation.When(t.RoleName == "" && t.RoleID == "",
			validation.Required.Error("Role id or Role name required")),
		))
}

type UserTenantRole struct {
	RoleName string    `json:"role_name"`
	ID       uuid.UUID `json:"id"`
	Status   string    `json:"status"`
}

type UsersWithRole struct {
	UserID uuid.UUID        `json:"user_id"`
	Roles  []UserTenantRole `json:"roles"`
}

type TenantUsersRoles struct {
	Data     []UsersWithRole `json:"data"`
	MetaData MetaData        `json:"meta_data,omitempty"`
}
