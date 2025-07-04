package middleware

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/netip"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/module"
	"regexp"
	"strings"
	"sync"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type responseWriter struct {
	gin.ResponseWriter
	body *bytes.Buffer
}

func (w *responseWriter) Write(b []byte) (int, error) {
	w.body.Write(b)
	return w.ResponseWriter.Write(b)
}

func ActivityLogMiddleware(log logit.Logger,
	activityModule module.ActivityLog,
	config state.ActivityLogConfig) gin.HandlerFunc {
	bufferPool := sync.Pool{
		New: func() interface{} {
			return &responseWriter{
				body: bytes.NewBuffer(make([]byte, 0, config.MaxResponseBodySize)),
			}
		},
	}
	// Precompile regex patterns once
	var regexList []*regexp.Regexp

	for _, pattern := range config.SkipRegexPaths {
		if compiled, err := regexp.Compile(pattern); err == nil {
			regexList = append(regexList, compiled)
		} else {
			log.Warn(context.Background(), "invalid skip regex path", zap.String("pattern", pattern), zap.Error(err))
		}
	}

	return func(ctx *gin.Context) {
		// Skip logging if path or method is in skip lists
		if shouldSkipLogging(ctx, config, regexList) {
			ctx.Next()
			return
		}

		activity := initActivityLog(ctx)
		// Process request body if present
		if ctx.Request.Body != nil && ctx.Request.ContentLength > 0 {
			if config.MaxRequestBodySize > 0 && ctx.Request.ContentLength > config.MaxRequestBodySize {
				activity.RequestObject = map[string]interface{}{"error": "request body too large"}
			} else {
				activity.RequestObject = processRequestBody(ctx, config.ConfidentialFields)
			}
		}

		// Capture response
		writer, ok := bufferPool.Get().(*responseWriter)
		if !ok {
			ctx.Next()
			return
		}

		defer bufferPool.Put(writer)

		writer.ResponseWriter = ctx.Writer
		writer.body.Reset()
		ctx.Writer = writer

		// Process request
		ctx.Next()

		// Finalize activity data
		activity = finalizeActivityLog(ctx, activity, writer, config)

		// Save log (sync or async based on config)
		if config.AsyncSave {
			go saveActivityLog(ctx, activity, activityModule, log)
		} else {
			saveActivityLog(ctx, activity, activityModule, log)
		}
	}
}

func shouldSkipLogging(ctx *gin.Context, config state.ActivityLogConfig, regexList []*regexp.Regexp) bool {
	// Skip preflight requests
	if ctx.Request.Method == "OPTIONS" {
		return true
	}

	path := ctx.Request.URL.Path

	// Check skip paths
	for _, prefix := range config.SkipPaths {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}

	// Check skip methods
	for _, method := range config.SkipMethods {
		if ctx.Request.Method == method {
			return true
		}
	}

	// Check skip regex paths
	for _, re := range regexList {
		if re.MatchString(path) {
			return true
		}
	}

	return false
}

func getClientIPWithDefault(ctx *gin.Context) string {
	ipStr := strings.TrimSpace(ctx.ClientIP())
	if ip, err := netip.ParseAddr(ipStr); err == nil {
		return ip.String()
	}

	return "127.0.0.1" // Default fallback IP
}

func initActivityLog(ctx *gin.Context) dto.ActivityLog {
	return dto.ActivityLog{
		ID:        uuid.New(),
		Action:    ctx.Request.Method,
		URL:       ctx.Request.URL.String(),
		IPAddress: getClientIPWithDefault(ctx),
		DeviceInfo: dto.DeviceInfo{
			UserAgent: ctx.Request.UserAgent(),
		},
	}
}
func processRequestBody(ctx *gin.Context, confidentialFields []string) map[string]interface{} {
	if ctx.GetHeader("Content-Type") != "application/json" {
		return nil
	}

	bodyBytes, err := io.ReadAll(ctx.Request.Body)
	if err != nil {
		return nil
	}

	// Restore the body for subsequent handlers
	ctx.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))

	var body map[string]interface{}
	if err := json.Unmarshal(bodyBytes, &body); err != nil {
		return nil
	}

	return redactConfidentialFields(body, confidentialFields)
}

func redactConfidentialFields(data map[string]interface{}, fields []string) map[string]interface{} {
	if len(fields) == 0 || data == nil {
		return data
	}

	result := make(map[string]interface{})
	for k, v := range data {
		result[k] = v
	}

	for _, field := range fields {
		if _, exists := result[field]; exists {
			result[field] = "[REDACTED]"
		}
	}

	return result
}

func finalizeActivityLog(ctx *gin.Context,
	activity dto.ActivityLog,
	writer *responseWriter,
	config state.ActivityLogConfig) dto.ActivityLog {
	activity.Status = "success"

	if ctx.Writer.Status() >= 400 {
		activity.Status = "failed"
	}

	activity.ResponseObject = redactConfidentialFields(parseResponse(writer), config.ConfidentialFields)

	if ok, exists := activity.ResponseObject["ok"].(bool); exists && !ok {
		activity.Status = "failed"
	}

	if data, exists := activity.ResponseObject["data"].(map[string]interface{}); exists {
		activity.ResponseObject = redactConfidentialFields(data, config.ConfidentialFields)
	} else if data, exists := activity.ResponseObject["error"].(map[string]interface{}); exists {
		activity.ResponseObject = redactConfidentialFields(data, config.ConfidentialFields)
	}

	// Add error message if any
	if len(ctx.Errors) > 0 {
		activity.Error = ctx.Errors.String()
	}

	c := ctx.Request.Context()
	// Add user info if available
	if userID, ok := c.Value("x-user-id").(string); ok {
		activity.UserID = userID
	}

	// Add merchant info if available
	if merchantID, ok := c.Value("x-tenant").(string); ok {
		if uuid, err := uuid.Parse(merchantID); err == nil {
			activity.MerchantID = uuid
		}
	}

	// Add domain info if available
	if domain, ok := c.Value("x-domain").(string); ok {
		activity.Domain = domain
	}

	// Enhance device info
	activity.DeviceInfo = GetDeviceInfo(ctx)

	return activity
}

func parseResponse(writer *responseWriter) map[string]interface{} {
	if writer.body.Len() == 0 {
		return nil
	}

	bodyBytes := writer.body.Bytes()

	var response interface{}

	if err := json.Unmarshal(bodyBytes, &response); err != nil {
		return map[string]interface{}{"_raw": writer.body.String()}
	}

	// Handle different response structures
	switch v := response.(type) {
	case map[string]interface{}:
		return v
	case []interface{}:
		return map[string]interface{}{"items": v}
	default:
		return map[string]interface{}{"value": v}
	}
}

func saveActivityLog(originalGinCtx *gin.Context,
	activity dto.ActivityLog,
	activityModule module.ActivityLog, log logit.Logger) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(originalGinCtx), 5*time.Second)
	defer cancel()

	if originalCtx := originalGinCtx.Request.Context(); originalCtx != nil {
		for _, key := range []string{"x-user-id", "x-tenant", "x-domain", "x-request-id", "request-start-time"} {
			if val, ok := originalCtx.Value(key).(string); ok {
				ctx = context.WithValue(ctx, constant.ContextKey(key), val)
			}
		}
	}

	if _, err := activityModule.CreateActivityLog(ctx, activity); err != nil {
		log.Error(ctx, "failed to save activity log", zap.Error(err))
	}
}
