package controllers

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/wishwaprabodha/AuthenticationService/internal/api/controllers"
	"github.com/wishwaprabodha/AuthenticationService/internal/api/middleware"
	"github.com/wishwaprabodha/AuthenticationService/internal/config"
	"github.com/wishwaprabodha/AuthenticationService/internal/dto/request"
	customErrors "github.com/wishwaprabodha/AuthenticationService/internal/errors"
	"github.com/wishwaprabodha/AuthenticationService/tests/mocks"
	testutils "github.com/wishwaprabodha/AuthenticationService/tests/utils"
)

type AuthControllerTestSuite struct {
	suite.Suite
	controller      *controllers.AuthController
	mockAuthService *mocks.MockAuthService
	mockSSOService  *mocks.MockSSOService
}

func (suite *AuthControllerTestSuite) SetupTest() {
	gin.SetMode(gin.TestMode)
	suite.mockAuthService = &mocks.MockAuthService{}
	suite.mockSSOService = &mocks.MockSSOService{}
	cfg := &config.AppConfig{
		FrontendHost: "http://localhost:3000",
	}
	suite.controller = controllers.NewAuthController(suite.mockAuthService, suite.mockSSOService, cfg)
}

func (suite *AuthControllerTestSuite) TearDownTest() {
	suite.mockAuthService.AssertExpectations(suite.T())
	suite.mockSSOService.AssertExpectations(suite.T())
}

func TestAuthControllerTestSuite(t *testing.T) {
	suite.Run(t, new(AuthControllerTestSuite))
}

func (suite *AuthControllerTestSuite) TestRegister_Success() {
	// Arrange
	user := testutils.CreateTestUser()
	registerReq := request.RegisterRequest{
		Email:     "test@example.com",
		Password:  "SecurePassword123!",
		FirstName: "John",
		LastName:  "Doe",
	}

	suite.mockAuthService.On("Register",
		registerReq.Email,
		registerReq.Password,
		registerReq.FirstName,
		registerReq.LastName,
		"",
	).Return(user, nil)

	reqBody, _ := json.Marshal(registerReq)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req

	// Act
	suite.controller.Register(c)

	// Assert
	assert.Equal(suite.T(), http.StatusCreated, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	assert.True(suite.T(), response["success"].(bool))
	assert.Contains(suite.T(), response, "data")
}

func (suite *AuthControllerTestSuite) TestRegister_InvalidJSON() {
	// Arrange
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer([]byte("invalid json")))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req

	// Act
	suite.controller.Register(c)

	// Assert
	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
	testutils.AssertErrorResponse(suite.T(), w, http.StatusBadRequest, "Invalid request")
}

func (suite *AuthControllerTestSuite) TestRegister_ValidationError() {
	// Arrange
	registerReq := request.RegisterRequest{
		Email:    "invalid-email", // Invalid email
		Password: "weak",          // Weak password
		// Missing required fields
	}

	reqBody, _ := json.Marshal(registerReq)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req

	// Act
	suite.controller.Register(c)

	// Assert
	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
	testutils.AssertErrorResponse(suite.T(), w, http.StatusBadRequest, "Validation error")
}

func (suite *AuthControllerTestSuite) TestRegister_UserAlreadyExists() {
	// Arrange
	registerReq := request.RegisterRequest{
		Email:     "existing@example.com",
		Password:  "SecurePassword123!",
		FirstName: "John",
		LastName:  "Doe",
	}

	suite.mockAuthService.On("Register",
		registerReq.Email,
		registerReq.Password,
		registerReq.FirstName,
		registerReq.LastName,
		"",
	).Return(nil, customErrors.ErrUserAlreadyExists)

	reqBody, _ := json.Marshal(registerReq)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req

	// Act
	suite.controller.Register(c)

	// Assert
	assert.Equal(suite.T(), http.StatusConflict, w.Code)
	testutils.AssertErrorResponse(suite.T(), w, http.StatusConflict, "User already exists")
}

func (suite *AuthControllerTestSuite) TestRegister_ServiceError() {
	// Arrange
	registerReq := request.RegisterRequest{
		Email:     "test@example.com",
		Password:  "SecurePassword123!",
		FirstName: "John",
		LastName:  "Doe",
	}

	suite.mockAuthService.On("Register",
		registerReq.Email,
		registerReq.Password,
		registerReq.FirstName,
		registerReq.LastName,
		"",
	).Return(nil, errors.New("service error"))

	reqBody, _ := json.Marshal(registerReq)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req

	// Act
	suite.controller.Register(c)

	// Assert
	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
	testutils.AssertErrorResponse(suite.T(), w, http.StatusBadRequest, "Failed to Register User")
}

func (suite *AuthControllerTestSuite) TestLogin_Success() {
	// Arrange
	user := testutils.CreateActiveTestUser()
	token := "jwt.token.here"
	loginReq := request.LoginRequest{
		Email:    "test@example.com",
		Password: "SecurePassword123!",
	}

	suite.mockAuthService.On("Login", loginReq.Email, loginReq.Password, mock.Anything, mock.Anything, mock.Anything).Return(token, user, nil)

	reqBody, _ := json.Marshal(loginReq)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req

	// Act
	suite.controller.Login(c)

	// Assert
	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	assert.True(suite.T(), response["success"].(bool))
	assert.Contains(suite.T(), response, "data")

	data := response["data"].(map[string]interface{})
	assert.Equal(suite.T(), token, data["token"])
	assert.Contains(suite.T(), data, "user")
}

func (suite *AuthControllerTestSuite) TestLogin_InvalidCredentials() {
	// Arrange
	loginReq := request.LoginRequest{
		Email:    "test@example.com",
		Password: "WrongPassword",
	}

	suite.mockAuthService.On("Login", loginReq.Email, loginReq.Password, mock.Anything, mock.Anything, mock.Anything).Return("", nil, customErrors.ErrInvalidCredentials)

	reqBody, _ := json.Marshal(loginReq)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req

	// Act
	suite.controller.Login(c)

	// Assert
	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)
	testutils.AssertErrorResponse(suite.T(), w, http.StatusUnauthorized, "Invalid credentials")
}

func (suite *AuthControllerTestSuite) TestLogin_ValidationError() {
	// Arrange
	loginReq := request.LoginRequest{
		Email: "invalid-email", // Invalid email format
		// Missing password
	}

	reqBody, _ := json.Marshal(loginReq)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBuffer(reqBody))
	req.Header.Set("Content-Type", "application/json")
	c.Request = req

	// Act
	suite.controller.Login(c)

	// Assert
	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
	testutils.AssertErrorResponse(suite.T(), w, http.StatusBadRequest, "Validation error")
}

func (suite *AuthControllerTestSuite) TestGetProfile_Success() {
	// Arrange
	userID := "test-user-id"
	user := testutils.CreateActiveTestUser()
	user.ID = userID

	suite.mockAuthService.On("GetUserByEmail", userID).Return(user, nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/profile", nil)
	c.Request = req

	// Add user ID to context (simulating middleware)
	c.Set(middleware.UserIDKey, userID)

	// Act
	suite.controller.GetProfile(c)

	// Assert
	assert.Equal(suite.T(), http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	assert.NoError(suite.T(), err)

	assert.True(suite.T(), response["success"].(bool))
	assert.Contains(suite.T(), response, "data")
}

func (suite *AuthControllerTestSuite) TestGetProfile_NoUserIDInContext() {
	// Arrange
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/profile", nil)
	c.Request = req

	// Act
	suite.controller.GetProfile(c)

	// Assert
	assert.Equal(suite.T(), http.StatusUnauthorized, w.Code)
	testutils.AssertErrorResponse(suite.T(), w, http.StatusUnauthorized, "Unauthorized")
}

func (suite *AuthControllerTestSuite) TestGetProfile_UserNotFound() {
	// Arrange
	userID := "nonexistent-user-id"

	suite.mockAuthService.On("GetUserByEmail", userID).Return(nil, customErrors.ErrUserNotFound)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/profile", nil)
	c.Request = req

	// Add user ID to context
	c.Set(middleware.UserIDKey, userID)

	// Act
	suite.controller.GetProfile(c)

	// Assert
	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
	testutils.AssertErrorResponse(suite.T(), w, http.StatusBadRequest, "Failed to Get User")
}

func (suite *AuthControllerTestSuite) TestActivateAccount_Success() {
	// Arrange
	email := "test@example.com"
	token := "activation.token.here"

	suite.mockAuthService.On("ActivateAccount", email, token).Return(nil)

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/verify?email="+email+"&token="+token, nil)
	c.Request = req

	// Act
	suite.controller.ActivateAccount(c)

	// Assert
	assert.Equal(suite.T(), http.StatusSeeOther, w.Code)
	assert.Equal(suite.T(), "http://localhost:3000/login", w.Header().Get("Location"))
}

func (suite *AuthControllerTestSuite) TestActivateAccount_MissingToken() {
	// Arrange
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/verify?email=test@example.com", nil)
	c.Request = req

	// Act
	suite.controller.ActivateAccount(c)

	// Assert
	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
	testutils.AssertErrorResponse(suite.T(), w, http.StatusBadRequest, "Activation token is required")
}

func (suite *AuthControllerTestSuite) TestActivateAccount_MissingEmail() {
	// Arrange
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/verify?token=some.token", nil)
	c.Request = req

	// Act
	suite.controller.ActivateAccount(c)

	// Assert
	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
	testutils.AssertErrorResponse(suite.T(), w, http.StatusBadRequest, "Email is required for account activation")
}

func (suite *AuthControllerTestSuite) TestActivateAccount_InvalidToken() {
	// Arrange
	email := "test@example.com"
	token := "invalid.token"

	suite.mockAuthService.On("ActivateAccount", email, token).Return(errors.New("invalid token"))

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/verify?email="+email+"&token="+token, nil)
	c.Request = req

	// Act
	suite.controller.ActivateAccount(c)

	// Assert
	assert.Equal(suite.T(), http.StatusBadRequest, w.Code)
	testutils.AssertErrorResponse(suite.T(), w, http.StatusBadRequest, "Failed to Activate Account")
}

// Benchmark tests
func BenchmarkAuthController_Register(b *testing.B) {
	gin.SetMode(gin.TestMode)
	mockAuthService := &mocks.MockAuthService{}
	mockSSOService := &mocks.MockSSOService{}
	cfg := &config.AppConfig{
		FrontendHost: "http://localhost:3000",
	}
	controller := controllers.NewAuthController(mockAuthService, mockSSOService, cfg)

	user := testutils.CreateTestUser()
	mockAuthService.On("Register", mock.AnythingOfType("string"), mock.AnythingOfType("string"), mock.AnythingOfType("string"), mock.AnythingOfType("string"), mock.AnythingOfType("string")).Return(user, nil)

	registerReq := request.RegisterRequest{
		Email:     "test@example.com",
		Password:  "SecurePassword123!",
		FirstName: "John",
		LastName:  "Doe",
	}
	reqBody, _ := json.Marshal(registerReq)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", bytes.NewBuffer(reqBody))
		req.Header.Set("Content-Type", "application/json")
		c.Request = req

		controller.Register(c)
	}
}

func BenchmarkAuthController_Login(b *testing.B) {
	gin.SetMode(gin.TestMode)
	mockAuthService := &mocks.MockAuthService{}
	mockSSOService := &mocks.MockSSOService{}
	cfg := &config.AppConfig{
		FrontendHost: "http://localhost:3000",
	}
	controller := controllers.NewAuthController(mockAuthService, mockSSOService, cfg)

	user := testutils.CreateActiveTestUser()
	mockAuthService.On("Login", mock.AnythingOfType("string"), mock.AnythingOfType("string"), mock.AnythingOfType("string"), mock.AnythingOfType("string"), mock.AnythingOfType("string")).Return("jwt.token", user, nil)

	loginReq := request.LoginRequest{
		Email:    "test@example.com",
		Password: "SecurePassword123!",
	}
	reqBody, _ := json.Marshal(loginReq)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		w := httptest.NewRecorder()
		c, _ := gin.CreateTestContext(w)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewBuffer(reqBody))
		req.Header.Set("Content-Type", "application/json")
		c.Request = req

		controller.Login(c)
	}
}
