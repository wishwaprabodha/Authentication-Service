package models

import (
	"time"

	"github.com/google/uuid"
)

// Permission represents a permission in the system
type Permission struct {
	ID          string    `json:"id" bson:"_id"`
	Name        string    `json:"name" bson:"name"`
	Resource    string    `json:"resource" bson:"resource"`
	Action      string    `json:"action" bson:"action"`
	Description string    `json:"description" bson:"description"`
	CreatedAt   time.Time `json:"created_at" bson:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" bson:"updated_at"`
}

// NewPermission creates a new permission
func NewPermission(name, resource, action, description string) *Permission {
	now := time.Now()
	return &Permission{
		ID:          uuid.New().String(),
		Name:        name,
		Resource:    resource,
		Action:      action,
		Description: description,
		CreatedAt:   now,
		UpdatedAt:   now,
	}
}
