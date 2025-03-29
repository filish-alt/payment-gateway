package dto

import (
	"database/sql"
	"time"

	"github.com/google/uuid"
)

type CreateActivityLog struct {
	ID uuid.UUID `json:"id"`
	// MerchantID of the merchant responsible for this activity log.
	MerchantID uuid.NullUUID `json:"merchant_id"`
	// Domain of the merchant responsible for this activity log.
	Domain sql.NullString `json:"domain"`
	// UserID of the user responsible for this activity log.
	UserID uuid.NullUUID `json:"user_id"`
	// Action is the request method used.
	Action string `json:"action"`
	// RequestObject is the request body of the request.
	RequestObject map[string]any `json:"request_object"`
	// ResponseObject is the response body of the request.
	ResponseObject map[string]any `json:"response_object"`
	// URL of the request
	URL string `json:"url"`
	// IPAddress of the entity that initiated the request.
	IPAddress string `json:"ip_address"`
}
type ActivityLog struct {
	ID uuid.UUID `json:"id"`
	// UserID of the user responsible for this activity log.
	UserID uuid.UUID `json:"user_id"`
	// Action is the request method used.
	Action string `json:"action"`
	// RequestObject is the request body of the request.
	RequestObject map[string]any `json:"request_object"`
	// ResponseObject is the response body of the request.
	ResponseObject map[string]any `json:"response_object"`
	// URL of the request
	URL string `json:"url"`
	// IPAddress of the entity that initiated the request.
	IPAddress string `json:"ip_address"`
	// CreatedAt is the time this activity log was registered at.
	CreatedAt time.Time `json:"created_at"`
	// UpdatedAt is the time this activity log was last updated at.
	UpdatedAt time.Time `json:"updated_at"`
	// DeletedAt is the time this activity log was deleted at, if applicable.
	DeletedAt *time.Time `json:"deleted_at,omitempty"`
}
type UpdateActivityLogParams struct {
	ID uuid.UUID `json:"id"`
	// MerchantID of the merchant responsible for this activity log.
	MerchantID uuid.NullUUID `json:"merchant_id"`
	// Domain of the merchant responsible for this activity log.
	Domain sql.NullString `json:"domain"`
	// UserID of the user responsible for this activity log.
	UserID uuid.NullUUID `json:"user_id"`
	// Action is the request method used.
	Action string `json:"action"`
	// RequestObject is the request body of the request.
	RequestObject map[string]any `json:"request_object"`
	// ResponseObject is the response body of the request.
	ResponseObject map[string]any `json:"response_object"`
	// URL of the request
	URL string `json:"url"`
	// IPAddress of the entity that initiated the request.
	IPAddress string `json:"ip_address"`
}
