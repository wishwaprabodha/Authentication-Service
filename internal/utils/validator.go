package utils

import (
	"errors"
	"regexp"
	"unicode"
)

var (
	ErrPasswordTooWeak = errors.New("password too weak")
	ErrInvalidEmail    = errors.New("invalid email format")
)

// ValidatePassword checks if a password meets the minimum requirements
func ValidatePassword(password string) error {
	if len(password) < 8 {
		return ErrPasswordTooWeak
	}

	var (
		hasUpper   bool
		hasLower   bool
		hasNumber  bool
		hasSpecial bool
	)

	for _, char := range password {
		switch {
		case unicode.IsUpper(char):
			hasUpper = true
		case unicode.IsLower(char):
			hasLower = true
		case unicode.IsNumber(char):
			hasNumber = true
		case unicode.IsNumber(char):
			hasSpecial = true
		case unicode.IsPunct(char) || unicode.IsSymbol(char):
			hasSpecial = true
		}
	}

	if !(hasUpper && hasLower && hasNumber && hasSpecial) {
		return ErrPasswordTooWeak
	}

	return nil
}

// ValidateEmail validates an email address
func ValidateEmail(email string) error {
	// Simple email validation pattern
	pattern := `^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`
	regex := regexp.MustCompile(pattern)

	if !regex.MatchString(email) {
		return ErrInvalidEmail
	}

	return nil
}
