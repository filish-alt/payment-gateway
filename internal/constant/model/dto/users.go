package dto

import (
	"paymentgateway/internal/constant"
	"time"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"github.com/google/uuid"
)

type Users struct {
	ID    uuid.UUID `json:"id"`
	SsoID string    `json:"sso_id"`
	UserInfo
	Status    constant.Status      `json:"status,omitempty"`
	CreatedAt time.Time            `json:"created_at,omitempty"`
	Roles     []opa.UserTenantRole `json:"roles,omitempty"`
	UpdatedAt time.Time            `json:"updated_at,omitempty"`
}
type UserPermissions struct {
	Merchant    Merchant         `json:"merchant"`
	Permissions []opa.Permission `json:"permissions"`
}
type InvitationType string

const (
	InvitationTypeUser     InvitationType = "InviteUser"
	InvitationTypeMerchant InvitationType = "InviteMerchant"
)

type UserInvitation struct {
	PhoneNumber    string         `json:"phone_number"`
	InvitationType InvitationType `json:"invitation_type"`
}
