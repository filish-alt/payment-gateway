package dto

import (
	"time"

	"github.com/google/uuid"
)

// CreateActivityLog represents the payload required to create a new activity log.
//
// swagger:model CreateActivityLog
type CreateActivityLog struct {
	// ID is the unique identifier for the activity log.
	// example: 550e8400-e29b-41d4-a716-446655440000
	ID uuid.UUID `json:"id"`

	// MerchantID is the unique identifier for the merchant responsible for this activity log.
	// This field is optional. For direct API calls using secret credentials or system admin calls,
	// this may be omitted.
	// example: 550e8400-e29b-41d4-a716-446655440000
	MerchantID uuid.UUID `json:"merchant_id,omitempty"`

	// Domain indicates the source of the activity log.
	// Valid values might include "merchant", "system", "checkout", etc.
	// example: merchant
	Domain string `json:"domain" example:"merchant"`

	// UserID is the unique identifier for the user responsible for this activity log.
	// This field is optional and may be null when not applicable (for example, in direct API calls).
	// example: 550e8400-e29b-41d4-a716-446655440000
	UserID uuid.UUID `json:"user_id,omitempty"`

	// Action is the HTTP method used in the request.
	// example: POST
	Action string `json:"action" example:"POST" description:"HTTP method used for the request"`

	// RequestObject contains the JSON payload of the request.
	// example: {"order_id": "12345", "amount": 100.0}
	RequestObject map[string]any `json:"request_object,omitempty" description:"JSON payload of the request"`

	// ResponseObject contains the JSON payload of the response.
	// example: {"status": "success", "order_id": "12345"}
	ResponseObject map[string]any `json:"response_object,omitempty" description:"JSON payload of the response"`

	// URL is the endpoint URL that was accessed.
	// example: https://api.example.com/v1/payment
	URL string `json:"url" example:"https://api.example.com/v1/payment" description:"URL of the request"`

	// IPAddress is the IP address of the client that initiated the request.
	// example: 192.168.1.1
	IPAddress string `json:"ip_address" example:"192.168.1.1" description:"IP address of the client"`

	// DeviceInfo contains additional information about the client device, such as the user agent,
	// browser, OS, and any extra custom headers provided.
	DeviceInfo DeviceInfo `json:"device_info,omitempty" description:"Device information captured from the request"`
}

// ActivityLog represents the activity log record stored in the system.
//
// swagger:model ActivityLog
type ActivityLog struct {
	// ID is the unique identifier for the activity log.
	// example: 550e8400-e29b-41d4-a716-446655440000
	ID uuid.UUID `json:"id"`

	// MerchantID is the unique identifier for the merchant responsible for this activity log.
	// This field is optional.
	// example: 550e8400-e29b-41d4-a716-446655440000
	MerchantID uuid.UUID `json:"merchant_id,omitempty"`

	// Domain indicates the source of the activity log.
	// example: merchant
	Domain string `json:"domain" example:"merchant" description:"Domain of the activity log"`

	// UserID is the unique identifier for the user responsible for this activity log.
	// This field is optional.
	// example: 550e8400-e29b-41d4-a716-446655440000
	UserID uuid.UUID `json:"user_id,omitempty"`

	// Action is the HTTP method used in the request.
	// example: POST
	Action string `json:"action" example:"POST" description:"HTTP method used for the request"`

	// RequestObject contains the JSON payload of the request.
	// example: {"order_id": "12345", "amount": 100.0}
	RequestObject map[string]any `json:"request_object,omitempty" description:"JSON payload of the request"`

	// ResponseObject contains the JSON payload of the response.
	// example: {"status": "success", "order_id": "12345"}
	ResponseObject map[string]any `json:"response_object,omitempty" description:"JSON payload of the response"`

	// URL is the endpoint URL that was accessed.
	// example: https://api.example.com/v1/payment
	URL string `json:"url" example:"https://api.example.com/v1/payment" description:"URL of the request"`

	// IPAddress is the IP address of the client that initiated the request.
	// example: 192.168.1.1
	IPAddress string `json:"ip_address" example:"192.168.1.1" description:"IP address of the client"`

	// DeviceInfo contains additional information about the client device.
	DeviceInfo DeviceInfo `json:"device_info,omitempty" description:"Device information captured from the request"`

	// CreatedAt is the timestamp when the activity log was created.
	// example: 2025-03-30T15:04:05Z07:00
	CreatedAt time.Time `json:"created_at" example:"2025-03-30T15:04:05Z07:00" `

	// UpdatedAt is the timestamp when the activity log was last updated.
	// example: 2025-03-30T15:04:05Z07:00
	UpdatedAt time.Time `json:"updated_at" example:"2025-03-30T15:04:05Z07:00"`

	// DeletedAt is the timestamp when the activity log was deleted, if applicable.
	// example: 2025-03-30T15:04:05Z07:00
	DeletedAt time.Time `json:"deleted_at,omitempty" example:"2025-03-30T15:04:05Z07:00"`
}

// UpdateActivityLog represents the payload used to update an existing activity log.
//
// swagger:model UpdateActivityLog
type UpdateActivityLog struct {
	// ID is the unique identifier for the activity log.
	// example: 550e8400-e29b-41d4-a716-446655440000
	ID uuid.UUID `json:"id"`

	// MerchantID is the unique identifier for the merchant responsible for this activity log.
	// This field is optional.
	// example: 550e8400-e29b-41d4-a716-446655440000
	MerchantID uuid.UUID `json:"merchant_id,omitempty"`

	// Domain indicates the source of the activity log.
	// example: merchant
	Domain string `json:"domain" example:"merchant" description:"Domain of the activity log"`

	// UserID is the unique identifier for the user responsible for this activity log.
	// This field is optional.
	// example: 550e8400-e29b-41d4-a716-446655440000
	UserID uuid.UUID `json:"user_id,omitempty"`

	// Action is the HTTP method used in the request.
	// example: POST
	Action string `json:"action" example:"POST" description:"HTTP method used for the request"`

	// RequestObject contains the JSON payload of the request.
	// example: {"order_id": "12345", "amount": 100.0}
	RequestObject map[string]any `json:"request_object,omitempty" description:"JSON payload of the request"`

	// ResponseObject contains the JSON payload of the response.
	// example: {"status": "success", "order_id": "12345"}
	ResponseObject map[string]any `json:"response_object,omitempty" description:"JSON payload of the response"`

	// URL is the endpoint URL that was accessed.
	// example: https://api.example.com/v1/payment
	URL string `json:"url" example:"https://api.example.com/v1/payment" description:"URL of the request"`

	// IPAddress is the IP address of the client that initiated the request.
	// example: 192.168.1.1
	IPAddress string `json:"ip_address" example:"192.168.1.1" description:"IP address of the client"`

	// DeviceInfo contains additional information about the client device.
	DeviceInfo DeviceInfo `json:"device_info,omitempty" description:"Device information captured from the request"`
}

// DeviceInfo holds information about the client device.
//
// swagger:model DeviceInfo
type DeviceInfo struct {
	// UserAgent is the raw User-Agent string from the request.
	// example: Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML,
	// like Gecko) Chrome/90.0.4430.212 Safari/537.36
	UserAgent string `json:"user_agent" example:"Mozilla/5.0"`

	// Browser is the parsed browser name.
	// example: Chrome
	Browser string `json:"browser,omitempty" example:"Chrome" description:"Name of the browser parsed from the User-Agent"`

	// OS is the parsed operating system.
	// example: Windows
	OS string `json:"os,omitempty" example:"Windows" description:"Operating system parsed from the User-Agent"`

	// DeviceType is the type of device (e.g. Desktop, Mobile).
	// example: Desktop
	DeviceType string `json:"device_type,omitempty" example:"Desktop"`

	// DeviceModel is the device model provided by the client.
	// example: Dell XPS 15
	DeviceModel string `json:"device_model,omitempty" example:"Dell XPS 15"`

	// AppVersion is the version of the client application.
	// example: 1.0.0
	AppVersion string `json:"app_version,omitempty" example:"1.0.0" description:"Version of the application if applicable"`

	// OSVersion is the full operating system version.
	// example: Windows 10 Pro 21H2
	OSVersion string `json:"os_version,omitempty" example:"Windows 10 Pro 21H2"`
}
