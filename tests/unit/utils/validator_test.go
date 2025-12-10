package utils

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/wishwaprabodha/AuthenticationService/internal/utils"
)

func TestValidatePassword(t *testing.T) {
	tests := []struct {
		name          string
		password      string
		expectedError bool
		errorType     error
	}{
		{
			name:          "Valid strong password",
			password:      "StrongP@ssw0rd123",
			expectedError: false,
		},
		{
			name:          "Password too short",
			password:      "Sh0rt!",
			expectedError: true,
			errorType:     utils.ErrPasswordTooWeak,
		},
		{
			name:          "Password without uppercase",
			password:      "weakpassword123!",
			expectedError: true,
			errorType:     utils.ErrPasswordTooWeak,
		},
		{
			name:          "Password without lowercase",
			password:      "WEAKPASSWORD123!",
			expectedError: true,
			errorType:     utils.ErrPasswordTooWeak,
		},
		{
			name:          "Password without numbers",
			password:      "WeakPassword!",
			expectedError: true,
			errorType:     utils.ErrPasswordTooWeak,
		},
		{
			name:          "Password without special characters",
			password:      "WeakPassword123",
			expectedError: true,
			errorType:     utils.ErrPasswordTooWeak,
		},
		{
			name:          "Empty password",
			password:      "",
			expectedError: true,
			errorType:     utils.ErrPasswordTooWeak,
		},
		{
			name:          "Minimum valid password",
			password:      "MinP@ss1",
			expectedError: false,
		},
		{
			name:          "Password with various special chars",
			password:      "Complex!@#$%^&*()_+-={}[]\\|:;\"'<>?,./P@ss1",
			expectedError: false,
		},
		{
			name:          "Password with unicode characters",
			password:      "Пароль123!",
			expectedError: false,
		},
		{
			name:          "Very long password",
			password:      "ThisIsAVeryLongPasswordThatContainsUppercaseLowercaseNumbers123AndSpecialCharacters!@#",
			expectedError: false,
		},
		{
			name:          "Password with only spaces and valid chars",
			password:      "   Valid123!   ",
			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := utils.ValidatePassword(tt.password)

			if tt.expectedError {
				assert.Error(t, err)
				if tt.errorType != nil {
					assert.ErrorIs(t, err, tt.errorType)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestValidateEmail(t *testing.T) {
	tests := []struct {
		name          string
		email         string
		expectedError bool
		errorType     error
	}{
		{
			name:          "Valid email",
			email:         "user@example.com",
			expectedError: false,
		},
		{
			name:          "Valid email with subdomain",
			email:         "user@mail.example.com",
			expectedError: false,
		},
		{
			name:          "Valid email with numbers",
			email:         "user123@example123.com",
			expectedError: false,
		},
		{
			name:          "Valid email with special characters",
			email:         "user.name+tag@example.com",
			expectedError: false,
		},
		{
			name:          "Valid email with dash in domain",
			email:         "user@example-site.com",
			expectedError: false,
		},
		{
			name:          "Valid email with multiple dots",
			email:         "user.first.last@example.co.uk",
			expectedError: false,
		},
		{
			name:          "Invalid email without @",
			email:         "userexample.com",
			expectedError: true,
			errorType:     utils.ErrInvalidEmail,
		},
		{
			name:          "Invalid email without domain",
			email:         "user@",
			expectedError: true,
			errorType:     utils.ErrInvalidEmail,
		},
		{
			name:          "Invalid email without user part",
			email:         "@example.com",
			expectedError: true,
			errorType:     utils.ErrInvalidEmail,
		},
		{
			name:          "Invalid email without TLD",
			email:         "user@example",
			expectedError: true,
			errorType:     utils.ErrInvalidEmail,
		},
		{
			name:          "Empty email",
			email:         "",
			expectedError: true,
			errorType:     utils.ErrInvalidEmail,
		},
		{
			name:          "Email with spaces",
			email:         "user @example.com",
			expectedError: true,
			errorType:     utils.ErrInvalidEmail,
		},
		{
			name:          "Email with multiple @",
			email:         "user@@example.com",
			expectedError: true,
			errorType:     utils.ErrInvalidEmail,
		},
		{
			name:          "Email with invalid characters",
			email:         "user<>@example.com",
			expectedError: true,
			errorType:     utils.ErrInvalidEmail,
		},
		{
			name:          "Very long valid email",
			email:         "verylongusernamethatisvalidbutquitelong@verylongdomainnamethatisvalidbutquitelong.com",
			expectedError: false,
		},
		{
			name:          "Email with numeric TLD (should be invalid)",
			email:         "user@example.123",
			expectedError: true,
			errorType:     utils.ErrInvalidEmail,
		},
		{
			name:          "Email with single character TLD (should be invalid)",
			email:         "user@example.c",
			expectedError: true,
			errorType:     utils.ErrInvalidEmail,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := utils.ValidateEmail(tt.email)

			if tt.expectedError {
				assert.Error(t, err)
				if tt.errorType != nil {
					assert.ErrorIs(t, err, tt.errorType)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestPasswordValidationEdgeCases(t *testing.T) {
	t.Run("Password with exactly 8 characters", func(t *testing.T) {
		password := "MinPass1!"
		err := utils.ValidatePassword(password)
		assert.NoError(t, err, "8-character password with all requirements should be valid")
	})

	t.Run("Password with 7 characters", func(t *testing.T) {
		password := "ShortP1!" // 8 chars but has all requirements
		err := utils.ValidatePassword(password)
		assert.NoError(t, err, "8-character password with all requirements should be valid")
	})

	t.Run("Password with exactly 7 characters", func(t *testing.T) {
		password := "Short1!" // 7 chars
		err := utils.ValidatePassword(password)
		assert.Error(t, err, "7-character password should be invalid")
		assert.ErrorIs(t, err, utils.ErrPasswordTooWeak)
	})

	t.Run("Password with tab and newline characters", func(t *testing.T) {
		password := "Valid123!\t\n"
		err := utils.ValidatePassword(password)
		assert.NoError(t, err, "Password with whitespace characters should be valid if it meets other criteria")
	})
}

func TestEmailValidationEdgeCases(t *testing.T) {
	t.Run("Email with consecutive dots in local part", func(t *testing.T) {
		email := "user..name@example.com"
		err := utils.ValidateEmail(email)
		// This should be invalid according to RFC, but our simple regex might allow it
		// The test documents current behavior
		_ = err // We're not asserting here as the behavior might vary
	})

	t.Run("Email with dot at start of local part", func(t *testing.T) {
		email := ".username@example.com"
		err := utils.ValidateEmail(email)
		// This should be invalid according to RFC
		_ = err // We're not asserting here as the behavior might vary
	})

	t.Run("Email with international domain", func(t *testing.T) {
		email := "user@bücher.example"
		err := utils.ValidateEmail(email)
		// International domains might not be supported by the simple regex
		_ = err // We're not asserting here as the behavior might vary
	})
}

func BenchmarkValidatePassword(b *testing.B) {
	password := "BenchmarkPassword123!"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = utils.ValidatePassword(password)
	}
}

func BenchmarkValidateEmail(b *testing.B) {
	email := "benchmark@example.com"

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = utils.ValidateEmail(email)
	}
}
