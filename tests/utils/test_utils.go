package utils

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/wishwaprabodha/AuthenticationService/internal/config"
	"github.com/wishwaprabodha/AuthenticationService/internal/constants"
	"github.com/wishwaprabodha/AuthenticationService/internal/models"
)

// TestConfig returns a configuration suitable for testing
func TestConfig() config.AppConfig {
	return config.AppConfig{
		AppName: "test_auth_service",
		Version: "test",
		Port:    "8080",
		Host:    "http://localhost:8080",
		JWT: config.JWTConfig{
			Secret:     "test-secret-key-for-jwt-testing-only",
			Algorithm:  "HS256",
			Expiration: 3600,
		},
		MongoDB: config.MongoDBConfig{
			Database: "test_auth_db",
			Uri:      "mongodb://localhost:27017",
		},
		MySQL: config.MySQLConfig{
			Host:     "localhost",
			Port:     3306,
			User:     "test_user",
			Password: "test_password",
			Name:     "test_db",
		},
		Redis: config.RedisConfig{
			Host:          "localhost",
			Port:          "6379",
			Password:      "test_password",
			DB:            1, // Use different DB for testing
			SocketTimeout: 3000,
			TTL:           3600,
		},
		RabbitMQ: config.RabbitMQConfig{
			Host:     "localhost",
			Port:     5672,
			User:     "test_user",
			Password: "test_password",
			Name:     "test_service",
			VHost:    "test_vhost",
			Exchanges: []config.ExchangeConfig{
				{
					Name:       "test_auth_exchange",
					Type:       "topic",
					Durable:    true,
					AutoDelete: false,
					Internal:   false,
				},
			},
			Publishers: []config.PublisherConfig{
				{
					Tag:        constants.ACCOUNT_CREATED_PUBLISHER,
					Exchange:   "test_auth_exchange",
					Kind:       "topic",
					RoutingKey: "event_account_created",
					Durable:    true,
					Enable:     true,
				},
			},
		},
		SendgridConfig: config.SendgridConfig{
			ApiKey:      "test-sendgrid-api-key",
			SenderName:  "Test Sender",
			SenderEmail: "test@example.com",
			SenderId:    1,
		},
	}
}

// CreateTestUser creates a test user for use in tests
func CreateTestUser() *models.User {
	return &models.User{
		ID:        "test-user-id",
		Email:     "test@example.com",
		Password:  "$2a$10$test.hash.for.password",
		FirstName: "Test",
		LastName:  "User",
		Status:    constants.ACCOUNT_PENDING,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
}

// CreateActiveTestUser creates an active test user
func CreateActiveTestUser() *models.User {
	user := CreateTestUser()
	user.Status = constants.ACCOUNT_ACTIVATED
	return user
}

// CreateHTTPRequest creates an HTTP request for testing
func CreateHTTPRequest(method, url string, body interface{}) *http.Request {
	var bodyReader io.Reader
	if body != nil {
		jsonBody, _ := json.Marshal(body)
		bodyReader = strings.NewReader(string(jsonBody))
	}
	req := httptest.NewRequest(method, url, bodyReader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req
}

// CreateChiContext creates a chi router context for testing
func CreateChiContext() *chi.Context {
	return chi.NewRouteContext()
}

// AssertJSONResponse asserts the JSON response matches expected values
func AssertJSONResponse(t *testing.T, w *httptest.ResponseRecorder, expectedStatus int, expectedBody interface{}) {
	assert.Equal(t, expectedStatus, w.Code)

	if expectedBody != nil {
		var actualBody interface{}
		err := json.Unmarshal(w.Body.Bytes(), &actualBody)
		require.NoError(t, err)

		expectedJSON, err := json.Marshal(expectedBody)
		require.NoError(t, err)

		var expectedBodyParsed interface{}
		err = json.Unmarshal(expectedJSON, &expectedBodyParsed)
		require.NoError(t, err)

		assert.Equal(t, expectedBodyParsed, actualBody)
	}
}

// AssertErrorResponse checks if the response contains an error with expected message
func AssertErrorResponse(t *testing.T, w *httptest.ResponseRecorder, expectedStatus int, expectedError string) {
	assert.Equal(t, expectedStatus, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	// Check if response has success field set to false
	if success, ok := response["success"].(bool); ok {
		assert.False(t, success, "Expected success to be false for error response")
	}

	// Check for expected error message in either "error", "message", or "details" fields
	if expectedError != "" {
		found := false

		// Check in "message" field
		if msg, ok := response["message"].(string); ok && strings.Contains(msg, expectedError) {
			found = true
		}

		// Check in "error" field (could be string or object)
		if !found {
			if errField, ok := response["error"]; ok {
				if errStr, ok := errField.(string); ok && strings.Contains(errStr, expectedError) {
					found = true
				} else if errMap, ok := errField.(map[string]interface{}); ok {
					if errMsg, ok := errMap["message"].(string); ok && strings.Contains(errMsg, expectedError) {
						found = true
					}
				}
			}
		}

		assert.True(t, found, "Expected error message '%s' not found in response: %v", expectedError, response)
	}
}

// AssertSuccessResponse checks if the response is a success response
func AssertSuccessResponse(t *testing.T, w *httptest.ResponseRecorder, expectedStatus int) {
	assert.Equal(t, expectedStatus, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.Contains(t, response, "success")
	assert.True(t, response["success"].(bool))
}

// TestTimeout returns a reasonable timeout for tests
func TestTimeout() time.Duration {
	return 5 * time.Second
}

// GenerateTestJWT generates a JWT token for testing purposes
func GenerateTestJWT(userID, secret string) string {
	// This would use your JWT utility function
	// For now, returning a mock token
	return "test.jwt.token"
}
