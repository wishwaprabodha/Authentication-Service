package mocks

import (
	"context"

	"github.com/rabbitmq/amqp091-go"
	"github.com/stretchr/testify/mock"
	"github.com/wishwaprabodha/AuthenticationService/internal/models"
	"github.com/wishwaprabodha/AuthenticationService/internal/services"
)

// MockQueueConnection is a mock implementation of IQueueConnection
type MockQueueConnection struct {
	mock.Mock
}

func (m *MockQueueConnection) Publish(exchange, routingKey string, body []byte) error {
	args := m.Called(exchange, routingKey, body)
	return args.Error(0)
}

func (m *MockQueueConnection) Consume(queueName string, handler func(context.Context, amqp091.Delivery) error) error {
	args := m.Called(queueName, handler)
	return args.Error(0)
}

func (m *MockQueueConnection) HandleReconnect() {
	m.Called()
}

func (m *MockQueueConnection) CreateExchanges() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockQueueConnection) CreateAndBindQueues() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockQueueConnection) Close() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockQueueConnection) Ping() error {
	args := m.Called()
	return args.Error(0)
}

// MockEmailService is a mock implementation of IEmailService
type MockEmailService struct {
	mock.Mock
}

func (m *MockEmailService) SendEmail(email string, notificationActivityId int, notification models.Notification) error {
	args := m.Called(email, notificationActivityId, notification)
	return args.Error(0)
}

func (m *MockEmailService) SendVerificationEmail(to, token string) error {
	args := m.Called(to, token)
	return args.Error(0)
}

func (m *MockEmailService) ProcessNotification(notification models.Notification, recipient string) error {
	args := m.Called(notification, recipient)
	return args.Error(0)
}

// MockAuthService is a mock implementation of IAuthService
type MockAuthService struct {
	mock.Mock
}

func (m *MockAuthService) Register(email, password, firstName, lastName, role string) (*models.User, error) {
	args := m.Called(email, password, firstName, lastName, role)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockAuthService) Login(email, password, ipAddress, userAgent, loginType string) (string, *models.User, error) {
	args := m.Called(email, password, ipAddress, userAgent, loginType)
	if args.Get(1) == nil {
		return args.String(0), nil, args.Error(2)
	}
	return args.String(0), args.Get(1).(*models.User), args.Error(2)
}

func (m *MockAuthService) GetUserByID(id string) (*models.User, error) {
	args := m.Called(id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockAuthService) ValidateToken(token string) (string, error) {
	args := m.Called(token)
	return args.String(0), args.Error(1)
}

func (m *MockAuthService) ActivateAccount(email, token string) error {
	args := m.Called(email, token)
	return args.Error(0)
}

func (m *MockAuthService) ForgotPassword(email, ipAddress, userAgent string) error {
	args := m.Called(email, ipAddress, userAgent)
	return args.Error(0)
}

func (m *MockAuthService) ResetPassword(token, newPassword, ipAddress, userAgent string) error {
	args := m.Called(token, newPassword, ipAddress, userAgent)
	return args.Error(0)
}

func (m *MockAuthService) ChangePassword(userID, oldPassword, newPassword, ipAddress, userAgent string) error {
	args := m.Called(userID, oldPassword, newPassword, ipAddress, userAgent)
	return args.Error(0)
}

func (m *MockAuthService) UpdateProfile(userID, firstName, lastName string) (*models.User, error) {
	args := m.Called(userID, firstName, lastName)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockAuthService) DeactivateAccount(userID, ipAddress, userAgent string) error {
	args := m.Called(userID, ipAddress, userAgent)
	return args.Error(0)
}

func (m *MockAuthService) DeleteAccount(userID, ipAddress, userAgent string) error {
	args := m.Called(userID, ipAddress, userAgent)
	return args.Error(0)
}

func (m *MockAuthService) RequestEmailChange(userID, newEmail, password string) error {
	args := m.Called(userID, newEmail, password)
	return args.Error(0)
}

func (m *MockAuthService) ConfirmEmailChange(token string) error {
	args := m.Called(token)
	return args.Error(0)
}

func (m *MockAuthService) GetAccountActivity(userID string, limit int) ([]models.AuditLog, error) {
	args := m.Called(userID, limit)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]models.AuditLog), args.Error(1)
}

func (m *MockAuthService) Logout(userID string) error {
	args := m.Called(userID)
	return args.Error(0)
}

func (m *MockAuthService) GetUserByEmail(email string) (*models.User, error) {
	args := m.Called(email)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

func (m *MockAuthService) SSOLogin(email, ipAddress, userAgent string) (*models.User, error) {
	args := m.Called(email, ipAddress, userAgent)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*models.User), args.Error(1)
}

// MockHealthService is a mock implementation of IHealthService
type MockHealthService struct {
	mock.Mock
}

func (m *MockHealthService) PingMongoDB() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockHealthService) PingRedis() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockHealthService) PingQueue() error {
	args := m.Called()
	return args.Error(0)
}

// MockLogger is a mock implementation of ILogger
type MockLogger struct {
	mock.Mock
}

func (m *MockLogger) Info(message string, fields ...map[string]interface{}) {
	args := []interface{}{message}
	if len(fields) > 0 {
		args = append(args, fields[0])
	}
	m.Called(args...)
}

func (m *MockLogger) Error(message string, err error, fields ...map[string]interface{}) {
	args := []interface{}{message, err}
	if len(fields) > 0 {
		args = append(args, fields[0])
	}
	m.Called(args...)
}

func (m *MockLogger) Debug(message string, fields ...map[string]interface{}) {
	args := []interface{}{message}
	if len(fields) > 0 {
		args = append(args, fields[0])
	}
	m.Called(args...)
}

func (m *MockLogger) Warn(message string, fields ...map[string]interface{}) {
	args := []interface{}{message}
	if len(fields) > 0 {
		args = append(args, fields[0])
	}
	m.Called(args...)
}

// MockSSOService is a mock implementation of ISSOService
type MockSSOService struct {
	mock.Mock
}

func (m *MockSSOService) GetAuthURL(provider services.SSOProvider, state string) (string, error) {
	args := m.Called(provider, state)
	return args.String(0), args.Error(1)
}

func (m *MockSSOService) ProcessSSOLogin(userInfo *services.SSOUserInfo, ipAddress, userAgent string) (string, *models.User, error) {
	args := m.Called(userInfo, ipAddress, userAgent)
	if args.Get(1) == nil {
		return args.String(0), nil, args.Error(2)
	}
	return args.String(0), args.Get(1).(*models.User), args.Error(2)
}

func (m *MockSSOService) GenerateStateToken() (string, error) {
	args := m.Called()
	return args.String(0), args.Error(1)
}

func (m *MockSSOService) ValidateStateToken(state string) error {
	args := m.Called(state)
	return args.Error(0)
}

func (m *MockSSOService) HandleCallback(ctx context.Context, provider services.SSOProvider, code string) (*services.SSOUserInfo, error) {
	args := m.Called(ctx, provider, code)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*services.SSOUserInfo), args.Error(1)
}
