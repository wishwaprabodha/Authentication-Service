package http

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/go-playground/validator/v10"
)

var validate = validator.New()

// GetJSONRequestBody decodes a JSON request body into the provided interface
func GetJSONRequestBody(r *http.Request, dst interface{}) error {
	// Check content type
	contentType := r.Header.Get("Content-Type")
	if !strings.Contains(contentType, "application/json") {
		return errors.New("Content-Type must be application/json")
	}

	// Read request body
	body, err := io.ReadAll(r.Body)
	if err != nil {
		return err
	}
	defer r.Body.Close()

	// Decode JSON
	err = json.Unmarshal(body, dst)
	if err != nil {
		return err
	}

	return nil
}

// ValidateRequestBody validates a request body against the validation tags
func ValidateRequestBody(data interface{}) error {
	if err := validate.Struct(data); err != nil {
		return err
	}
	return nil
}

// ExtractValidationErrors extracts validation errors into a map
func ExtractValidationErrors(err error) map[string]string {
	if err == nil {
		return nil
	}

	validationErrors := make(map[string]string)
	for _, err := range err.(validator.ValidationErrors) {
		field := strings.ToLower(err.Field())
		validationErrors[field] = getValidationErrorMessage(err)
	}

	return validationErrors
}

// getValidationErrorMessage returns a human-readable validation error message
func getValidationErrorMessage(err validator.FieldError) string {
	switch err.Tag() {
	case "required":
		return "This field is required"
	case "email":
		return "Must be a valid email address"
	case "min":
		return "Must be at least " + err.Param() + " characters long"
	case "max":
		return "Must not exceed " + err.Param() + " characters"
	default:
		return "Invalid value"
	}
}

// GetClientIP extracts the client IP address from the request
func GetClientIP(r *http.Request) string {
	// Check X-Forwarded-For header (used by proxies/load balancers)
	forwardedFor := r.Header.Get("X-Forwarded-For")
	if forwardedFor != "" {
		// X-Forwarded-For can contain multiple IPs, get the first one
		ips := strings.Split(forwardedFor, ",")
		return strings.TrimSpace(ips[0])
	}

	// Check X-Real-IP header (alternative to X-Forwarded-For)
	realIP := r.Header.Get("X-Real-IP")
	if realIP != "" {
		return realIP
	}

	// Fall back to RemoteAddr
	// This may include the port, so we need to extract just the IP
	ip := r.RemoteAddr
	if idx := strings.LastIndex(ip, ":"); idx != -1 {
		ip = ip[:idx]
	}
	return ip
}
