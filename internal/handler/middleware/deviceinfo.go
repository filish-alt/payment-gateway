package middleware

import (
	"paymentgateway/internal/constant/model/dto"
	"strings"

	"github.com/gin-gonic/gin"
)

func GetDeviceInfo(ctx *gin.Context) dto.DeviceInfo {
	deviceInfo := dto.DeviceInfo{
		UserAgent: ctx.Request.UserAgent(),
	}

	customHeaders := extractCustomHeaders(ctx)
	uaLower := strings.ToLower(deviceInfo.UserAgent)

	if hasSufficientCustomInfo(customHeaders) {
		return mergeCustomInfoWithUA(deviceInfo, customHeaders, uaLower)
	}

	return extractFromUserAgent(deviceInfo, uaLower)
}

// extractCustomHeaders retrieves all relevant custom device headers
func extractCustomHeaders(ctx *gin.Context) map[string]string {
	return map[string]string{
		"model":      ctx.GetHeader("X-Device-Model"),
		"appVersion": ctx.GetHeader("X-App-Version"),
		"osVersion":  ctx.GetHeader("X-OS-Version"),
		"deviceType": ctx.GetHeader("X-Device-Type"),
		"osName":     ctx.GetHeader("X-OS-Name"),
	}
}

// hasSufficientCustomInfo checks if we have enough custom headers to rely on them
func hasSufficientCustomInfo(headers map[string]string) bool {
	return headers["model"] != "" || headers["appVersion"] != "" || headers["osVersion"] != ""
}

// mergeCustomInfoWithUA combines custom headers with User-Agent derived info
func mergeCustomInfoWithUA(deviceInfo dto.DeviceInfo, headers map[string]string, uaLower string) dto.DeviceInfo {
	deviceInfo.DeviceModel = headers["model"]
	deviceInfo.AppVersion = headers["appVersion"]
	deviceInfo.OSVersion = headers["osVersion"]

	// Use custom headers where available, fall back to UA detection
	deviceInfo.DeviceType = firstNonEmpty(
		headers["deviceType"],
		detectDeviceType(uaLower),
	)

	deviceInfo.OS = firstNonEmpty(
		headers["osName"],
		detectOS(uaLower),
	)

	deviceInfo.Browser = detectBrowser(uaLower)

	return deviceInfo
}

// extractFromUserAgent extracts all device info from User-Agent string
func extractFromUserAgent(deviceInfo dto.DeviceInfo, uaLower string) dto.DeviceInfo {
	deviceInfo.Browser = detectBrowser(uaLower)
	deviceInfo.DeviceType = detectDeviceType(uaLower)
	deviceInfo.OS = detectOS(uaLower)
	deviceInfo.DeviceModel = determineDeviceModel(deviceInfo.OS)

	return deviceInfo
}

// determineDeviceModel infers device model based on OS
func determineDeviceModel(os string) string {
	switch os {
	case "iOS":
		return "iPhone"
	case "Android":
		return "Android Device"
	case "Windows":
		return "Windows PC"
	case "macOS":
		return "Mac"
	default:
		return "Unknown"
	}
}

// firstNonEmpty returns the first non-empty string from the provided values
func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}

	return ""
}

// detectBrowser identifies the browser from User-Agent string
func detectBrowser(uaLower string) string {
	switch {
	case strings.Contains(uaLower, "edg/"):
		return "Edge (Chromium)"
	case strings.Contains(uaLower, "opera") || strings.Contains(uaLower, "opr/"):
		return "Opera"
	case strings.Contains(uaLower, "chrome") && !strings.Contains(uaLower, "edge"):
		return "Chrome"
	case strings.Contains(uaLower, "firefox"):
		return "Firefox"
	case strings.Contains(uaLower, "safari") && !strings.Contains(uaLower, "chrome"):
		return "Safari"
	default:
		return "Unknown"
	}
}

// detectDeviceType identifies the device type from User-Agent string
func detectDeviceType(uaLower string) string {
	switch {
	case strings.Contains(uaLower, "mobile") ||
		strings.Contains(uaLower, "iphone") ||
		strings.Contains(uaLower, "android"):
		return "Mobile"
	case strings.Contains(uaLower, "tablet"):
		return "Tablet"
	case strings.Contains(uaLower, "tv"):
		return "TV"
	case strings.Contains(uaLower, "bot"):
		return "Bot"
	case strings.Contains(uaLower, "windows") || strings.Contains(uaLower, "macintosh"):
		return "Desktop"
	default:
		return "Unknown"
	}
}

// detectOS identifies the operating system from User-Agent string
func detectOS(uaLower string) string {
	switch {
	case strings.Contains(uaLower, "iphone") || strings.Contains(uaLower, "ipad"):
		return "iOS"
	case strings.Contains(uaLower, "android"):
		return "Android"
	case strings.Contains(uaLower, "windows"):
		return "Windows"
	case strings.Contains(uaLower, "macintosh"):
		return "macOS"
	case strings.Contains(uaLower, "linux"):
		return "Linux"
	default:
		return "Unknown"
	}
}
