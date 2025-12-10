package models

import (
	"time"

	"github.com/google/uuid"
)

// AuditLog represents an audit log entry for security events
type AuditLog struct {
	ID        string                 `json:"id" bson:"_id"`
	UserID    string                 `json:"user_id" bson:"user_id"`
	EventType string                 `json:"event_type" bson:"event_type"`
	EventData map[string]interface{} `json:"event_data" bson:"event_data"`
	IPAddress string                 `json:"ip_address" bson:"ip_address"`
	UserAgent string                 `json:"user_agent" bson:"user_agent"`
	Success   bool                   `json:"success" bson:"success"`
	CreatedAt time.Time              `json:"created_at" bson:"created_at"`
}

// AuditEventType constants
const (
	EventLoginAttempt         = "login_attempt"
	EventLoginSuccess         = "login_success"
	EventLoginFailed          = "login_failed"
	EventPasswordChanged      = "password_changed"
	EventPasswordResetRequest = "password_reset_request"
	EventPasswordReset        = "password_reset"
	EventEmailChanged         = "email_changed"
	EventAccountLocked        = "account_locked"
	EventAccountUnlocked      = "account_unlocked"
	EventAccountDeactivated   = "account_deactivated"
	EventAccountReactivated   = "account_reactivated"
	EventAccountDeleted       = "account_deleted"
	EventProfileUpdated       = "profile_updated"
	EventSessionCreated       = "session_created"
	EventSessionRevoked       = "session_revoked"
)

// NewAuditLog creates a new audit log entry
func NewAuditLog(userID, eventType, ipAddress, userAgent string, success bool, eventData map[string]interface{}) *AuditLog {
	return &AuditLog{
		ID:        uuid.New().String(),
		UserID:    userID,
		EventType: eventType,
		EventData: eventData,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		Success:   success,
		CreatedAt: time.Now(),
	}
}
