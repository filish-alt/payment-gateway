package dto

import (
	"github.com/gin-gonic/gin"
)

func GetClientInfo(c *gin.Context) ClientInfo {
	return ClientInfo{
		DeviceFingerprint: c.GetHeader("X-Device-Fingerprint"),
	}
}
