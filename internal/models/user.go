package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/wishwaprabodha/AuthenticationService/internal/constants"
)

// User represents the user model
type User struct {
	ID                  string     `json:"id" bson:"_id"`
	Email               string     `json:"email" bson:"email"`
	Password            string     `json:"-" bson:"password"` // Password is not included in JSON responses
	FirstName           string     `json:"first_name" bson:"first_name"`
	LastName            string     `json:"last_name" bson:"last_name"`
	RoleName            string     `json:"role_name" bson:"role_name"` // Role name for easy access
	Status              string     `json:"status" bson:"status"`
	Token               string     `json:"token" bson:"token"`
	FailedLoginAttempts int        `json:"-" bson:"failed_login_attempts"`
	LockedUntil         *time.Time `json:"-" bson:"locked_until,omitempty"`
	LastLoginAt         *time.Time `json:"last_login_at,omitempty" bson:"last_login_at,omitempty"`
	CreatedAt           time.Time  `json:"created_at" bson:"created_at"`
	UpdatedAt           time.Time  `json:"updated_at" bson:"updated_at"`
}

// NewUser creates a new user
func NewUser(email, password, firstName, lastName, roleName string) *User {
	now := time.Now()
	return &User{
		ID:        uuid.New().String(),
		Email:     email,
		Password:  password, // Note: This should be hashed before storage
		FirstName: firstName,
		LastName:  lastName,
		RoleName:  roleName,
		Status:    constants.ACCOUNT_PENDING, // Default status
		CreatedAt: now,
		UpdatedAt: now,
	}
}

// GetFullName returns the full name of the user
func (u *User) GetFullName() string {
	return u.FirstName + " " + u.LastName
}

// SanitizedUser returns a sanitized user that can be safely returned in responses
func (u *User) SanitizedUser() map[string]interface{} {
	return map[string]interface{}{
		"id":         u.ID,
		"email":      u.Email,
		"first_name": u.FirstName,
		"last_name":  u.LastName,
		"role_name":  u.RoleName,
		"created_at": u.CreatedAt,
		"updated_at": u.UpdatedAt,
	}
}
