package services

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/suite"

	"github.com/wishwaprabodha/AuthenticationService/internal/services"
	"github.com/wishwaprabodha/AuthenticationService/tests/mocks"
)

type HealthServiceTestSuite struct {
	suite.Suite
	healthService services.IHealthService
	mockMongoDB   *mocks.MockMongoDBConnection
	mockRedis     *mocks.MockRedisConnection
	mockQueue     *mocks.MockQueueConnection
	mockLogger    *mocks.MockLogger
}

func (suite *HealthServiceTestSuite) SetupTest() {
	suite.mockMongoDB = &mocks.MockMongoDBConnection{}
	suite.mockRedis = &mocks.MockRedisConnection{}
	suite.mockQueue = &mocks.MockQueueConnection{}
	suite.mockLogger = &mocks.MockLogger{}

	suite.healthService = services.NewHealthService(
		suite.mockRedis,
		suite.mockMongoDB,
		suite.mockQueue,
		suite.mockLogger,
	)
}

func (suite *HealthServiceTestSuite) TearDownTest() {
	suite.mockMongoDB.AssertExpectations(suite.T())
	suite.mockRedis.AssertExpectations(suite.T())
	suite.mockQueue.AssertExpectations(suite.T())
	suite.mockLogger.AssertExpectations(suite.T())
}

func TestHealthServiceTestSuite(t *testing.T) {
	suite.Run(t, new(HealthServiceTestSuite))
}

func (suite *HealthServiceTestSuite) TestPingMongoDB_Success() {
	// Arrange
	suite.mockMongoDB.On("PingMongo", mock.AnythingOfType("time.Duration")).Return(nil)
	suite.mockLogger.On("Info", "PingMongoDB Success").Return()

	// Act
	err := suite.healthService.PingMongoDB()

	// Assert
	assert.NoError(suite.T(), err)
}

func (suite *HealthServiceTestSuite) TestPingMongoDB_Failure() {
	// Arrange
	expectedError := errors.New("mongodb connection failed")
	suite.mockMongoDB.On("PingMongo", mock.AnythingOfType("time.Duration")).Return(expectedError)
	suite.mockLogger.On("Error", "MongoDB connection error", expectedError).Return()

	// Act
	err := suite.healthService.PingMongoDB()

	// Assert
	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), expectedError, err)
}

func (suite *HealthServiceTestSuite) TestPingRedis_Success() {
	// Arrange
	suite.mockRedis.On("Ping").Return(nil)
	suite.mockLogger.On("Info", "PingRedis Success").Return()

	// Act
	err := suite.healthService.PingRedis()

	// Assert
	assert.NoError(suite.T(), err)
}

func (suite *HealthServiceTestSuite) TestPingRedis_Failure() {
	// Arrange
	expectedError := errors.New("redis connection failed")
	suite.mockRedis.On("Ping").Return(expectedError)
	suite.mockLogger.On("Error", "Redis connection error", expectedError).Return()

	// Act
	err := suite.healthService.PingRedis()

	// Assert
	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), expectedError, err)
}

func (suite *HealthServiceTestSuite) TestPingQueue_Success() {
	// Arrange
	suite.mockQueue.On("Ping").Return(nil)
	suite.mockLogger.On("Info", "PingQueue").Return()

	// Act
	err := suite.healthService.PingQueue()

	// Assert
	assert.NoError(suite.T(), err)
}

func (suite *HealthServiceTestSuite) TestPingQueue_Failure() {
	// Arrange
	expectedError := errors.New("queue connection failed")
	suite.mockQueue.On("Ping").Return(expectedError)
	suite.mockLogger.On("Error", "Queue connection error", expectedError).Return()

	// Act
	err := suite.healthService.PingQueue()

	// Assert
	assert.Error(suite.T(), err)
	assert.Equal(suite.T(), expectedError, err)
}

func (suite *HealthServiceTestSuite) TestAllHealthChecks_AllSucceed() {
	// Arrange - all services healthy
	suite.mockMongoDB.On("PingMongo", mock.AnythingOfType("time.Duration")).Return(nil)
	suite.mockRedis.On("Ping").Return(nil)
	suite.mockQueue.On("Ping").Return(nil)

	// Mock all success log calls
	suite.mockLogger.On("Info", "PingMongoDB Success").Return()
	suite.mockLogger.On("Info", "PingRedis Success").Return()
	suite.mockLogger.On("Info", "PingQueue").Return()

	// Act
	mongoErr := suite.healthService.PingMongoDB()
	redisErr := suite.healthService.PingRedis()
	queueErr := suite.healthService.PingQueue()

	// Assert
	assert.NoError(suite.T(), mongoErr)
	assert.NoError(suite.T(), redisErr)
	assert.NoError(suite.T(), queueErr)
}

func (suite *HealthServiceTestSuite) TestAllHealthChecks_AllFail() {
	// Arrange - all services failing
	mongoError := errors.New("mongodb down")
	redisError := errors.New("redis down")
	queueError := errors.New("queue down")

	suite.mockMongoDB.On("PingMongo", mock.AnythingOfType("time.Duration")).Return(mongoError)
	suite.mockRedis.On("Ping").Return(redisError)
	suite.mockQueue.On("Ping").Return(queueError)

	// Mock all error log calls
	suite.mockLogger.On("Error", "MongoDB connection error", mongoError).Return()
	suite.mockLogger.On("Error", "Redis connection error", redisError).Return()
	suite.mockLogger.On("Error", "Queue connection error", queueError).Return()

	// Act
	mongoErr := suite.healthService.PingMongoDB()
	redisErr := suite.healthService.PingRedis()
	queueErr := suite.healthService.PingQueue()

	// Assert
	assert.Error(suite.T(), mongoErr)
	assert.Error(suite.T(), redisErr)
	assert.Error(suite.T(), queueErr)
	assert.Equal(suite.T(), mongoError, mongoErr)
	assert.Equal(suite.T(), redisError, redisErr)
	assert.Equal(suite.T(), queueError, queueErr)
}

func (suite *HealthServiceTestSuite) TestMixedHealthStatus() {
	// Arrange - some services healthy, some failing
	queueError := errors.New("queue temporarily unavailable")

	suite.mockMongoDB.On("PingMongo", mock.AnythingOfType("time.Duration")).Return(nil)
	suite.mockRedis.On("Ping").Return(nil)
	suite.mockQueue.On("Ping").Return(queueError)

	// Mock log calls
	suite.mockLogger.On("Info", "PingMongoDB Success").Return()
	suite.mockLogger.On("Info", "PingRedis Success").Return()
	suite.mockLogger.On("Error", "Queue connection error", queueError).Return()

	// Act
	mongoErr := suite.healthService.PingMongoDB()
	redisErr := suite.healthService.PingRedis()
	queueErr := suite.healthService.PingQueue()

	// Assert
	assert.NoError(suite.T(), mongoErr)
	assert.NoError(suite.T(), redisErr)
	assert.Error(suite.T(), queueErr)
	assert.Equal(suite.T(), queueError, queueErr)
}

// Benchmark tests
func BenchmarkHealthService_PingMongoDB(b *testing.B) {
	mockMongoDB := &mocks.MockMongoDBConnection{}
	mockRedis := &mocks.MockRedisConnection{}
	mockQueue := &mocks.MockQueueConnection{}
	mockLogger := &mocks.MockLogger{}

	healthService := services.NewHealthService(mockRedis, mockMongoDB, mockQueue, mockLogger)

	// Setup mocks for benchmarking
	mockMongoDB.On("PingMongo", mock.AnythingOfType("time.Duration")).Return(nil)
	mockLogger.On("Info", "PingMongoDB Success").Return()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = healthService.PingMongoDB()
	}
}

func BenchmarkHealthService_PingRedis(b *testing.B) {
	mockMongoDB := &mocks.MockMongoDBConnection{}
	mockRedis := &mocks.MockRedisConnection{}
	mockQueue := &mocks.MockQueueConnection{}
	mockLogger := &mocks.MockLogger{}

	healthService := services.NewHealthService(mockRedis, mockMongoDB, mockQueue, mockLogger)

	// Setup mocks for benchmarking
	mockRedis.On("Ping").Return(nil)
	mockLogger.On("Info", "PingRedis Success").Return()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = healthService.PingRedis()
	}
}

func BenchmarkHealthService_PingQueue(b *testing.B) {
	mockMongoDB := &mocks.MockMongoDBConnection{}
	mockRedis := &mocks.MockRedisConnection{}
	mockQueue := &mocks.MockQueueConnection{}
	mockLogger := &mocks.MockLogger{}

	healthService := services.NewHealthService(mockRedis, mockMongoDB, mockQueue, mockLogger)

	// Setup mocks for benchmarking
	mockQueue.On("Ping").Return(nil)
	mockLogger.On("Info", "PingQueue").Return()

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = healthService.PingQueue()
	}
}
