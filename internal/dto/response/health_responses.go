package response

// HealthResponse represents the response for the health check endpoint
type HealthResponse struct {
	Status  string            `json:"status"`
	Version string            `json:"version"`
	Details map[string]string `json:"details,omitempty"`
}
