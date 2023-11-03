package doc

import (
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"time"

	"github.com/gofrs/uuid"
)

type UserWithRole struct {
	ID    uuid.UUID `json:"id"`
	SsoID string    `json:"sso_id"`
	dto.UserInfo
	Status    constant.Status `json:"status,omitempty"`
	CreatedAt time.Time       `json:"created_at,omitempty"`
	Roles     []struct {
		RoleName string    `json:"role_name"`
		ID       uuid.UUID `json:"id"`
		Status   string    `json:"status"`
	}
	UpdatedAt time.Time `json:"updated_at,omitempty"`
}
