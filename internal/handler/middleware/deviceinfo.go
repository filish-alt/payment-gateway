package middleware

import (
	"paymentgateway/internal/constant/model/dto"
	"strings"

	"github.com/gin-gonic/gin"
)

// GetDeviceInfo extracts device information from the Gin context.
// It first checks for custom headers (e.g., X-Device-Model, X-App-Version, X-OS-Version).
// If these are absent, it falls back to parsing the User-Agent header for basic device info.
func GetDeviceInfo(ctx *gin.Context) dto.DeviceInfo {
	deviceInfo := dto.DeviceInfo{}
	// Always capture the raw User-Agent.
	userAgent := ctx.Request.UserAgent()
	deviceInfo.UserAgent = userAgent

	// --- Browser Parsing from User-Agent ---
	uaLower := strings.ToLower(userAgent)
	switch {
	case strings.Contains(uaLower, "chrome") && !strings.Contains(uaLower, "edge"):
		deviceInfo.Browser = "Chrome"
	case strings.Contains(uaLower, "firefox"):
		deviceInfo.Browser = "Firefox"
	case strings.Contains(uaLower, "safari") && !strings.Contains(uaLower, "chrome"):
		deviceInfo.Browser = "Safari"
	case strings.Contains(uaLower, "edge"):
		deviceInfo.Browser = "Edge"
	case strings.Contains(uaLower, "opera"):
		deviceInfo.Browser = "Opera"
	default:
		deviceInfo.Browser = "Unknown"
	}

	// --- Extract Custom Headers ---
	// These headers are assumed to be sent from the client if available.
	customDeviceModel := ctx.GetHeader("X-Device-Model")
	customAppVersion := ctx.GetHeader("X-App-Version")
	customOSVersion := ctx.GetHeader("X-OS-Version")

	// --- If custom headers are provided, prioritize them ---
	if customDeviceModel != "" || customAppVersion != "" || customOSVersion != "" {
		deviceInfo.DeviceModel = customDeviceModel
		deviceInfo.AppVersion = customAppVersion
		deviceInfo.OSVersion = customOSVersion

		// Optionally, still derive device type and OS from the User-Agent as a fallback.
		switch {
		case strings.Contains(uaLower, "iphone"):
			deviceInfo.DeviceType = "Mobile"
			if deviceInfo.OSVersion == "" {
				deviceInfo.OS = "iOS"
			}
		case strings.Contains(uaLower, "android"):
			deviceInfo.DeviceType = "Mobile"
			if deviceInfo.OSVersion == "" {
				deviceInfo.OS = "Android"
			}
		case strings.Contains(uaLower, "windows"):
			deviceInfo.DeviceType = "Desktop"
			if deviceInfo.OSVersion == "" {
				deviceInfo.OS = "Windows"
			}
		case strings.Contains(uaLower, "macintosh"):
			deviceInfo.DeviceType = "Desktop"
			if deviceInfo.OSVersion == "" {
				deviceInfo.OS = "macOS"
			}
		default:
			deviceInfo.DeviceType = "Unknown"
		}
		return deviceInfo
	}

	// --- Fallback to Parsing from User-Agent ---
	switch {
	case strings.Contains(uaLower, "iphone"):
		deviceInfo.DeviceType = "Mobile"
		deviceInfo.DeviceModel = "iPhone"
		deviceInfo.OS = "iOS"
	case strings.Contains(uaLower, "android"):
		deviceInfo.DeviceType = "Mobile"
		deviceInfo.DeviceModel = "Android"
		deviceInfo.OS = "Android"
	case strings.Contains(uaLower, "windows"):
		deviceInfo.DeviceType = "Desktop"
		deviceInfo.DeviceModel = "Windows PC"
		deviceInfo.OS = "Windows"
	case strings.Contains(uaLower, "macintosh"):
		deviceInfo.DeviceType = "Desktop"
		deviceInfo.DeviceModel = "Mac"
		deviceInfo.OS = "macOS"
	default:
		deviceInfo.DeviceType = "Unknown"
	}

	return deviceInfo
}
