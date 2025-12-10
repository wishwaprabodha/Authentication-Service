package mocks

import (
	"context"
	"time"

	"github.com/stretchr/testify/mock"
	"go.mongodb.org/mongo-driver/mongo"
)

// MockMongoDBConnection is a mock implementation of IMongoDBConnection
type MockMongoDBConnection struct {
	mock.Mock
}

func (m *MockMongoDBConnection) GetClient() *mongo.Client {
	args := m.Called()
	if args.Get(0) == nil {
		return nil
	}
	return args.Get(0).(*mongo.Client)
}

func (m *MockMongoDBConnection) PingMongo(timeout time.Duration) error {
	args := m.Called(timeout)
	return args.Error(0)
}

func (m *MockMongoDBConnection) Close() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockMongoDBConnection) Disconnect(ctx context.Context) error {
	args := m.Called(ctx)
	return args.Error(0)
}

// MockMySQLConnection is a mock implementation of IMysqlConnection
type MockMySQLConnection struct {
	mock.Mock
}

func (m *MockMySQLConnection) GetDB() interface{} {
	args := m.Called()
	return args.Get(0)
}

func (m *MockMySQLConnection) Close() error {
	args := m.Called()
	return args.Error(0)
}

// MockRedisConnection is a mock implementation of IRedisConnection
type MockRedisConnection struct {
	mock.Mock
}

func (m *MockRedisConnection) Set(key string, value interface{}, expiration time.Duration) error {
	args := m.Called(key, value, expiration)
	return args.Error(0)
}

func (m *MockRedisConnection) Get(key string) (string, error) {
	args := m.Called(key)
	return args.String(0), args.Error(1)
}

func (m *MockRedisConnection) Delete(key string) error {
	args := m.Called(key)
	return args.Error(0)
}

func (m *MockRedisConnection) Exists(key string) (bool, error) {
	args := m.Called(key)
	return args.Bool(0), args.Error(1)
}

func (m *MockRedisConnection) Ping() error {
	args := m.Called()
	return args.Error(0)
}

func (m *MockRedisConnection) Close() error {
	args := m.Called()
	return args.Error(0)
}
