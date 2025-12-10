package mocks

import (
	"github.com/stretchr/testify/mock"
	"github.com/wishwaprabodha/AuthenticationService/internal/models"
)

// MockUserRepository is a mock implementation of IUserRepository
type MockUserRepository struct {
	mock.Mock
}

func (m *MockUserRepository) Create(user *models.User) error {
	args := m.Called(user)
	return args.Error(0)
}

func (m *MockUserRepository) FindByID(id string) (models.User, error) {
	args := m.Called(id)
	return args.Get(0).(models.User), args.Error(1)
}

func (m *MockUserRepository) FindByEmail(email string) (models.User, error) {
	args := m.Called(email)
	return args.Get(0).(models.User), args.Error(1)
}

func (m *MockUserRepository) UpdateByEmail(updateParams map[string]interface{}, email string) (models.User, error) {
	args := m.Called(updateParams, email)
	return args.Get(0).(models.User), args.Error(1)
}

func (m *MockUserRepository) DeleteByEmail(email string) error {
	args := m.Called(email)
	return args.Error(0)
}
