package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/wishwaprabodha/AuthenticationService/internal/constants"
	"github.com/wishwaprabodha/AuthenticationService/internal/utils"
)

// Note: These tests focus on the business logic that can be tested
// without complex mocking. Full integration tests would require
// architectural improvements as documented in TESTING_ARCHITECTURE_IMPROVEMENTS.md

// TestPasswordHashingInAuthFlow tests that passwords are properly hashed
// This tests the integration between AuthService and password hashing utilities
func TestPasswordHashingInAuthFlow(t *testing.T) {
	originalPassword := "SecurePassword123!"

	// Hash the password using the same method the service would use
	hashedPassword, err := utils.HashPassword(originalPassword)
	assert.NoError(t, err)
	assert.NotEqual(t, originalPassword, hashedPassword)

	// Verify the hash can be validated
	isValid := utils.CheckPasswordHash(originalPassword, hashedPassword)
	assert.True(t, isValid)

	// Verify wrong password fails
	isFalse := utils.CheckPasswordHash("WrongPassword123!", hashedPassword)
	assert.False(t, isFalse)
}

// TestJWTTokenGenerationForAuthService tests JWT token generation with auth service parameters
func TestJWTTokenGenerationForAuthService(t *testing.T) {
	userID := "test-user-123"
	secret := "test-secret-key-for-auth-service"
	expiryMinutes := 60

	// Test login token generation
	loginToken, err := utils.GenerateToken(userID, secret, "user", []string{"profile:read"}, expiryMinutes, constants.EVENT_USER_LOGIN)
	assert.NoError(t, err)
	assert.NotEmpty(t, loginToken)

	// Test token validation
	validatedUserID, err := utils.ValidateToken(loginToken, secret, constants.EVENT_USER_LOGIN)
	assert.NoError(t, err)
	assert.Equal(t, userID, validatedUserID)

	// Test activation token generation
	email := "test@example.com"
	activationToken, err := utils.GenerateToken(email, secret, "user", []string{"profile:read"}, expiryMinutes, constants.EVENT_USER_ACTIVATION)
	assert.NoError(t, err)
	assert.NotEmpty(t, activationToken)

	// Test activation token validation
	validatedEmail, err := utils.ValidateToken(activationToken, secret, constants.EVENT_USER_ACTIVATION)
	assert.NoError(t, err)
	assert.Equal(t, email, validatedEmail)
}

// TestInputValidationForAuthService tests the validation used by auth service
func TestInputValidationForAuthService(t *testing.T) {
	// Test email validation (used in Register/Login)
	validEmail := "user@example.com"
	err := utils.ValidateEmail(validEmail)
	assert.NoError(t, err)

	invalidEmail := "invalid-email"
	err = utils.ValidateEmail(invalidEmail)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "invalid email format")

	// Test password validation (used in Register)
	strongPassword := "SecurePassword123!"
	err = utils.ValidatePassword(strongPassword)
	assert.NoError(t, err)

	weakPassword := "weak"
	err = utils.ValidatePassword(weakPassword)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "password too weak")
}

// TestTokenSecurityForAuthService tests token security properties used in auth service
func TestTokenSecurityForAuthService(t *testing.T) {
	userID := "user-123"
	secret := "test-secret"
	expiryMinutes := 1 // Short expiry for testing

	// Generate a token
	token, err := utils.GenerateToken(userID, secret, "user", []string{"profile:read"}, expiryMinutes, constants.EVENT_USER_LOGIN)
	assert.NoError(t, err)

	// Test token validation with correct secret
	validatedID, err := utils.ValidateToken(token, secret, constants.EVENT_USER_LOGIN)
	assert.NoError(t, err)
	assert.Equal(t, userID, validatedID)

	// Test token validation with wrong secret (should fail)
	_, err = utils.ValidateToken(token, "wrong-secret", constants.EVENT_USER_LOGIN)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "signature")

	// Test token validation with wrong action (should fail)
	_, err = utils.ValidateToken(token, secret, constants.EVENT_USER_ACTIVATION)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "action mismatch")

	// Test expired token (generate token with zero expiry)
	expiredToken, err := utils.GenerateToken(userID, secret, "user", []string{"profile:read"}, 0, constants.EVENT_USER_LOGIN)
	assert.NoError(t, err)

	// Wait a moment to ensure expiry
	time.Sleep(100 * time.Millisecond)

	_, err = utils.ValidateToken(expiredToken, secret, constants.EVENT_USER_LOGIN)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "expired")
}

// TestCompleteAuthFlow tests a complete authentication flow using the utilities
// that the AuthService depends on
func TestCompleteAuthFlow(t *testing.T) {
	// Simulate user registration validation
	email := "newuser@example.com"
	password := "SecurePassword123!"

	// 1. Validate input (as AuthService.Register would do)
	err := utils.ValidateEmail(email)
	assert.NoError(t, err)

	err = utils.ValidatePassword(password)
	assert.NoError(t, err)

	// 2. Hash password (as AuthService.Register would do)
	hashedPassword, err := utils.HashPassword(password)
	assert.NoError(t, err)
	assert.NotEqual(t, password, hashedPassword)

	// 3. Generate activation token (as AuthService.SendVerificationEmail would do)
	secret := "test-secret-key"
	activationToken, err := utils.GenerateToken(email, secret, "user", []string{"profile:read"}, 60, constants.EVENT_USER_ACTIVATION)
	assert.NoError(t, err)
	assert.NotEmpty(t, activationToken)

	// 4. Validate activation token (as AuthService.ActivateAccount would do)
	validatedEmail, err := utils.ValidateToken(activationToken, secret, constants.EVENT_USER_ACTIVATION)
	assert.NoError(t, err)
	assert.Equal(t, email, validatedEmail)

	// 5. Simulate login flow
	// Check password (as AuthService.Login would do)
	isValidPassword := utils.CheckPasswordHash(password, hashedPassword)
	assert.True(t, isValidPassword)

	// Generate login token (as AuthService.Login would do)
	userID := "user-123"
	loginToken, err := utils.GenerateToken(userID, secret, "user", []string{"profile:read"}, 60, constants.EVENT_USER_LOGIN)
	assert.NoError(t, err)
	assert.NotEmpty(t, loginToken)

	// Validate login token (as AuthService.ValidateToken would do)
	validatedUserID, err := utils.ValidateToken(loginToken, secret, constants.EVENT_USER_LOGIN)
	assert.NoError(t, err)
	assert.Equal(t, userID, validatedUserID)
}

// BenchmarkPasswordHashingForAuthService benchmarks password hashing performance
func BenchmarkPasswordHashingForAuthService(b *testing.B) {
	password := "BenchmarkPassword123!"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = utils.HashPassword(password)
	}
}

// BenchmarkJWTGenerationForAuthService benchmarks JWT token generation
func BenchmarkJWTGenerationForAuthService(b *testing.B) {
	userID := "benchmark-user"
	secret := "benchmark-secret"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = utils.GenerateToken(userID, secret, "user", []string{"profile:read"}, 60, constants.EVENT_USER_LOGIN)
	}
}
