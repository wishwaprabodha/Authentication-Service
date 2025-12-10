package models

import (
	"time"

	"github.com/google/uuid"
)

// UserRole represents the mapping between a user and their role
type UserRole struct {
	ID        string    `json:"id" bson:"_id"`
	UserID    string    `json:"user_id" bson:"user_id"`
	RoleID    string    `json:"role_id" bson:"role_id"`
	CreatedAt time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt time.Time `json:"updated_at" bson:"updated_at"`
}

// NewUserRole creates a new user-role mapping
func NewUserRole(userID, roleID string) *UserRole {
	now := time.Now()
	return &UserRole{
		ID:        uuid.New().String(),
		UserID:    userID,
		RoleID:    roleID,
		CreatedAt: now,
		UpdatedAt: now,
	}
}
