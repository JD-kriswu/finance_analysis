package logger

import (
	"encoding/json"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// AuditAction represents types of audit actions
type AuditAction string

const (
	ActionCreate AuditAction = "CREATE"
	ActionRead   AuditAction = "READ"
	ActionUpdate AuditAction = "UPDATE"
	ActionDelete AuditAction = "DELETE"
	ActionLogin  AuditAction = "LOGIN"
	ActionLogout AuditAction = "LOGOUT"
)

// AuditEntry represents a single audit log entry
type AuditEntry struct {
	UserID       uuid.UUID
	Action       AuditAction
	ResourceType string
	ResourceID   *uuid.UUID
	IPAddress    string
	UserAgent    string
	RequestID    *uuid.UUID
	Details      map[string]interface{}
	Timestamp    time.Time
}

// LogAudit logs an audit entry with structured logging
func LogAudit(entry AuditEntry) {
	if Log == nil {
		return
	}

	fields := []zap.Field{
		zap.String("user_id", entry.UserID.String()),
		zap.String("action", string(entry.Action)),
		zap.String("resource_type", entry.ResourceType),
		zap.String("ip_address", entry.IPAddress),
		zap.Time("timestamp", entry.Timestamp),
	}

	if entry.ResourceID != nil {
		fields = append(fields, zap.String("resource_id", entry.ResourceID.String()))
	}

	if entry.RequestID != nil {
		fields = append(fields, zap.String("request_id", entry.RequestID.String()))
	}

	if len(entry.Details) > 0 {
		detailsJSON, _ := json.Marshal(entry.Details)
		fields = append(fields, zap.String("details", string(detailsJSON)))
	}

	Log.Info("audit_log", fields...)
}

// LogAuditFromContext creates an audit log entry from Gin context
func LogAuditFromContext(c *gin.Context, action AuditAction, resourceType string, resourceID *uuid.UUID, details map[string]interface{}) {
	userID, exists := c.Get("user_id")
	if !exists {
		return
	}

	uid, ok := userID.(uuid.UUID)
	if !ok {
		return
	}

	entry := AuditEntry{
		UserID:       uid,
		Action:       action,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		IPAddress:    c.ClientIP(),
		UserAgent:    c.GetHeader("User-Agent"),
		Details:      details,
		Timestamp:    time.Now(),
	}

	// Extract request ID if present
	if requestID := c.GetHeader("X-Request-ID"); requestID != "" {
		if rid, err := uuid.Parse(requestID); err == nil {
			entry.RequestID = &rid
		}
	}

	LogAudit(entry)
}

// SanitizeDetails removes sensitive information from audit details
func SanitizeDetails(details map[string]interface{}) map[string]interface{} {
	sanitized := make(map[string]interface{})
	sensitiveKeys := []string{"password", "token", "secret", "key", "authorization"}

	for k, v := range details {
		isSensitive := false
		for _, sensitive := range sensitiveKeys {
			if k == sensitive {
				isSensitive = true
				break
			}
		}

		if isSensitive {
			sanitized[k] = "[REDACTED]"
		} else {
			sanitized[k] = v
		}
	}

	return sanitized
}
