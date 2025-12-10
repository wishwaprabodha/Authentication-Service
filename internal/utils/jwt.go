package utils

import (
	"errors"
	"fmt"
	"time"

	jwt "github.com/golang-jwt/jwt/v5"
	"github.com/wishwaprabodha/AuthenticationService/internal/constants"
)

// GenerateToken generates a new JWT token
func GenerateToken(email string, secret string, role string, permissions []string, expiryMinutes int, action string) (string, error) {
	token := jwt.New(jwt.SigningMethodHS256)

	// Set claims
	claims := token.Claims.(jwt.MapClaims)
	// Fix Password Reset to use email
	claims["user_email"] = email
	claims["exp"] = time.Now().Add(time.Minute * time.Duration(expiryMinutes)).Unix()
	claims["iat"] = time.Now().Unix()
	claims["action"] = action
	claims["role"] = role
	claims["permissions"] = permissions

	// Generate encoded token
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

// ValidateToken validates a JWT token
func ValidateToken(tokenString string, secret string, validationAction string) (string, error) {
	// Parse the token
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		// Validate the signing method
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
		}
		return []byte(secret), nil
	})

	// Handle parsing errors
	if err != nil {
		return "", err
	}

	// Validate the token
	if claims, ok := token.Claims.(jwt.MapClaims); ok && token.Valid {
		// Check if the token has expired
		expClaim, ok := claims["exp"].(float64)
		if !ok {
			return "", errors.New("invalid token claims")
		}

		expTime := time.Unix(int64(expClaim), 0)
		if time.Now().After(expTime) {
			return "", errors.New("token expired")
		}

		// Get the action from the token
		action, ok := claims["action"].(string)
		if !ok {
			return "", errors.New("invalid action in token")
		}

		if validationAction != action {
			return "", fmt.Errorf("token action mismatch: expected %s, got %s", validationAction, action)
		}

		if validationAction == constants.EVENT_USER_ACTIVATION || validationAction == constants.EVENT_EMAIL_CHANGE || validationAction == constants.EVENT_USER_LOGIN || validationAction == constants.EVENT_PASSWORD_RESET {
			// Get the user email or data from the token
			userEmail, ok := claims["user_email"].(string)
			if !ok {
				return "", errors.New("invalid user_email claim")
			}
			return userEmail, nil
		} else {
			return "", errors.New("unsupported action in token")
		}

	}
	return "", errors.New("invalid token")
}
