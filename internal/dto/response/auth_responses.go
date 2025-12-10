package response

// AuthResponse represents the response for authentication
type AuthResponse struct {
	Token string                 `json:"token"`
	User  map[string]interface{} `json:"user"`
}

// MeResponse represents the response for the me endpoint
type MeResponse struct {
	User map[string]interface{} `json:"user"`
}

// ErrorResponse represents an error response
type ErrorResponse struct {
	Error   string      `json:"error"`
	Message string      `json:"message"`
	Details interface{} `json:"details,omitempty"`
}
