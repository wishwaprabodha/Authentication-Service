package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wishwaprabodha/AuthenticationService/internal/utils"
)

func TestHashPassword(t *testing.T) {
	tests := []struct {
		name          string
		password      string
		expectedError bool
	}{
		{
			name:          "Hash valid password",
			password:      "validPassword123!",
			expectedError: false,
		},
		{
			name:          "Hash empty password",
			password:      "",
			expectedError: false, // bcrypt allows empty passwords
		},
		{
			name:          "Hash short password",
			password:      "123",
			expectedError: false,
		},
		{
			name:          "Hash long password",
			password:      "ThisIsAVeryLongPasswordThatShouldStillBeHashedCorrectlyWithoutAnyIssues123!@#",
			expectedError: true, // bcrypt has 72-byte limit
		},
		{
			name:          "Hash password with special characters",
			password:      "P@ssw0rd!#$%^&*()",
			expectedError: false,
		},
		{
			name:          "Hash password with unicode characters",
			password:      "пароль123",
			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hashedPassword, err := utils.HashPassword(tt.password)

			if tt.expectedError {
				assert.Error(t, err)
				assert.Empty(t, hashedPassword)
			} else {
				assert.NoError(t, err)
				assert.NotEmpty(t, hashedPassword)
				assert.NotEqual(t, tt.password, hashedPassword, "Hashed password should not equal original")

				// Verify the hash starts with bcrypt prefix
				assert.True(t, len(hashedPassword) >= 60, "Bcrypt hash should be at least 60 characters")
				assert.Contains(t, hashedPassword, "$2a$", "Bcrypt hash should contain version identifier")
			}
		})
	}
}

func TestCheckPasswordHash(t *testing.T) {
	// Pre-hash some passwords for testing
	validPassword := "testPassword123!"
	hashedValidPassword, err := utils.HashPassword(validPassword)
	assert.NoError(t, err)

	emptyPassword := ""
	hashedEmptyPassword, err := utils.HashPassword(emptyPassword)
	assert.NoError(t, err)

	tests := []struct {
		name          string
		password      string
		hash          string
		expectedMatch bool
	}{
		{
			name:          "Valid password matches hash",
			password:      validPassword,
			hash:          hashedValidPassword,
			expectedMatch: true,
		},
		{
			name:          "Invalid password does not match hash",
			password:      "wrongPassword",
			hash:          hashedValidPassword,
			expectedMatch: false,
		},
		{
			name:          "Empty password matches empty hash",
			password:      emptyPassword,
			hash:          hashedEmptyPassword,
			expectedMatch: true,
		},
		{
			name:          "Non-empty password does not match empty hash",
			password:      "somePassword",
			hash:          hashedEmptyPassword,
			expectedMatch: false,
		},
		{
			name:          "Password with invalid hash format",
			password:      validPassword,
			hash:          "invalidhashformat",
			expectedMatch: false,
		},
		{
			name:          "Password with empty hash",
			password:      validPassword,
			hash:          "",
			expectedMatch: false,
		},
		{
			name:          "Case sensitive password check",
			password:      "TestPassword123!",
			hash:          hashedValidPassword,
			expectedMatch: false,
		},
		{
			name:          "Password with extra spaces",
			password:      " " + validPassword + " ",
			hash:          hashedValidPassword,
			expectedMatch: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := utils.CheckPasswordHash(tt.password, tt.hash)
			assert.Equal(t, tt.expectedMatch, result)
		})
	}
}

func TestPasswordHashConsistency(t *testing.T) {
	password := "testPassword123!"

	// Hash the same password multiple times
	hash1, err1 := utils.HashPassword(password)
	hash2, err2 := utils.HashPassword(password)

	assert.NoError(t, err1)
	assert.NoError(t, err2)

	// Hashes should be different (due to salt)
	assert.NotEqual(t, hash1, hash2, "Same password should generate different hashes due to salt")

	// But both should validate correctly
	assert.True(t, utils.CheckPasswordHash(password, hash1))
	assert.True(t, utils.CheckPasswordHash(password, hash2))
}

func TestHashPasswordSecurity(t *testing.T) {
	password := "securePassword123!"
	hash, err := utils.HashPassword(password)

	assert.NoError(t, err)

	// Verify the hash doesn't contain the original password
	assert.NotContains(t, hash, password, "Hash should not contain the original password")

	// Verify minimum security properties
	assert.True(t, len(hash) >= 60, "Hash should be at least 60 characters for bcrypt")

	// Verify hash contains cost parameter (should be at least $10$ for reasonable security)
	// Note: bcrypt default cost is typically 10
	assert.Contains(t, hash, "$10$", "Hash should use reasonable cost parameter")
}

func BenchmarkHashPassword(b *testing.B) {
	password := "benchmarkPassword123!"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = utils.HashPassword(password)
	}
}

func BenchmarkCheckPasswordHash(b *testing.B) {
	password := "benchmarkPassword123!"
	hash, _ := utils.HashPassword(password)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = utils.CheckPasswordHash(password, hash)
	}
}
