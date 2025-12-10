package utils

import (
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wishwaprabodha/AuthenticationService/internal/constants"
	"github.com/wishwaprabodha/AuthenticationService/internal/utils"
)

const testSecret = "test-secret-key-for-jwt-testing-only"

func TestGenerateToken(t *testing.T) {
	tests := []struct {
		name          string
		userReference string
		secret        string
		expiryMinutes int
		action        string
		expectedError bool
	}{
		{
			name:          "Generate login token successfully",
			userReference: "user123",
			secret:        testSecret,
			expiryMinutes: 60,
			action:        constants.EVENT_USER_LOGIN,
			expectedError: false,
		},
		{
			name:          "Generate activation token successfully",
			userReference: "test@example.com",
			secret:        testSecret,
			expiryMinutes: 60,
			action:        constants.EVENT_USER_ACTIVATION,
			expectedError: false,
		},
		{
			name:          "Generate token with empty secret should succeed",
			userReference: "user123",
			secret:        "",
			expiryMinutes: 60,
			action:        constants.EVENT_USER_LOGIN,
			expectedError: false,
		},
		{
			name:          "Generate token with zero expiry",
			userReference: "user123",
			secret:        testSecret,
			expiryMinutes: 0,
			action:        constants.EVENT_USER_LOGIN,
			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := utils.GenerateToken(tt.userReference, tt.secret, "user", []string{"profile:read"}, tt.expiryMinutes, tt.action)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Empty(t, token)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, token)

				// Verify token structure (JWT should have 3 parts separated by dots)
				parts := len(strings.Split(token, "."))
				assert.Equal(t, 3, parts, "JWT should have 3 parts")
			}
		})
	}
}

func TestValidateToken(t *testing.T) {
	// Generate a valid token for testing
	validToken, err := utils.GenerateToken("user123", testSecret, "user", []string{"profile:read"}, 60, constants.EVENT_USER_LOGIN)
	require.NoError(t, err)

	// Generate an activation token for testing
	activationToken, err := utils.GenerateToken("test@example.com", testSecret, "user", []string{"profile:read"}, 60, constants.EVENT_USER_ACTIVATION)
	require.NoError(t, err)

	// Generate an expired token (with negative expiry)
	expiredToken, err := utils.GenerateToken("user123", testSecret, "user", []string{"profile:read"}, -1, constants.EVENT_USER_LOGIN)
	require.NoError(t, err)

	tests := []struct {
		name             string
		tokenString      string
		secret           string
		validationAction string
		expectedUserRef  string
		expectedError    bool
		errorContains    string
	}{
		{
			name:             "Validate valid login token",
			tokenString:      validToken,
			secret:           testSecret,
			validationAction: constants.EVENT_USER_LOGIN,
			expectedUserRef:  "user123",
			expectedError:    false,
		},
		{
			name:             "Validate valid activation token",
			tokenString:      activationToken,
			secret:           testSecret,
			validationAction: constants.EVENT_USER_ACTIVATION,
			expectedUserRef:  "test@example.com",
			expectedError:    false,
		},
		{
			name:             "Validate token with wrong secret",
			tokenString:      validToken,
			secret:           "wrong-secret",
			validationAction: constants.EVENT_USER_LOGIN,
			expectedError:    true,
			errorContains:    "signature",
		},
		{
			name:             "Validate token with wrong action",
			tokenString:      validToken,
			secret:           testSecret,
			validationAction: constants.EVENT_USER_ACTIVATION,
			expectedError:    true,
			errorContains:    "action mismatch",
		},
		{
			name:             "Validate expired token",
			tokenString:      expiredToken,
			secret:           testSecret,
			validationAction: constants.EVENT_USER_LOGIN,
			expectedError:    true,
			errorContains:    "expired",
		},
		{
			name:             "Validate malformed token",
			tokenString:      "invalid.token",
			secret:           testSecret,
			validationAction: constants.EVENT_USER_LOGIN,
			expectedError:    true,
		},
		{
			name:             "Validate empty token",
			tokenString:      "",
			secret:           testSecret,
			validationAction: constants.EVENT_USER_LOGIN,
			expectedError:    true,
		},
		{
			name:             "Validate with empty secret",
			tokenString:      validToken,
			secret:           "",
			validationAction: constants.EVENT_USER_LOGIN,
			expectedError:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userRef, err := utils.ValidateToken(tt.tokenString, tt.secret, tt.validationAction)

			if tt.expectedError {
				assert.Error(t, err)
				if tt.errorContains != "" {
					assert.Contains(t, err.Error(), tt.errorContains)
				}
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.expectedUserRef, userRef)
			}
		})
	}
}

func TestTokenExpiry(t *testing.T) {
	// Test that a token with 1-second expiry actually expires
	shortToken, err := utils.GenerateToken("user123", testSecret, "user", []string{"profile:read"}, 0, constants.EVENT_USER_LOGIN)
	require.NoError(t, err)

	// Wait a bit more than the expiry time
	time.Sleep(2 * time.Second)

	// Token should now be expired
	_, err = utils.ValidateToken(shortToken, testSecret, constants.EVENT_USER_LOGIN)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expired")
}

func TestTokenActionValidation(t *testing.T) {
	// Test all supported actions
	actions := []string{
		constants.EVENT_USER_LOGIN,
		constants.EVENT_USER_ACTIVATION,
	}

	for _, action := range actions {
		t.Run("Action_"+action, func(t *testing.T) {
			token, err := utils.GenerateToken("test-ref", testSecret, "user", []string{"profile:read"}, 60, action)
			require.NoError(t, err)

			// Validate with correct action
			userRef, err := utils.ValidateToken(token, testSecret, action)
			assert.NoError(t, err)
			assert.NotEmpty(t, userRef)

			// Validate with wrong action (should fail)
			wrongAction := constants.EVENT_USER_LOGIN
			if action == constants.EVENT_USER_LOGIN {
				wrongAction = constants.EVENT_USER_ACTIVATION
			}
			_, err = utils.ValidateToken(token, testSecret, wrongAction)
			assert.Error(t, err)
			assert.Contains(t, err.Error(), "action mismatch")
		})
	}
}

func TestUnsupportedAction(t *testing.T) {
	// Generate token with supported action first
	token, err := utils.GenerateToken("user123", testSecret, "user", []string{"profile:read"}, 60, constants.EVENT_USER_LOGIN)
	require.NoError(t, err)

	// Try to validate with unsupported action
	_, err = utils.ValidateToken(token, testSecret, "unsupported_action")
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "action mismatch")
}
