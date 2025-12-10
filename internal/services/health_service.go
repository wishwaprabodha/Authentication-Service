package services

import (
	"time"

	"github.com/wishwaprabodha/AuthenticationService/internal/logger"
	"github.com/wishwaprabodha/AuthenticationService/internal/queue"
	"github.com/wishwaprabodha/AuthenticationService/internal/repository/db"
)

type HealthService struct {
	redisConnection db.IRedisConnection
	mongoConnection db.IMongoDBConnection
	queueConnection queue.IQueueConnection
	appLogger       logger.ILogger
}

func (h HealthService) PingMongoDB() error {
	mongoErr := h.mongoConnection.PingMongo(10 * time.Second)
	if mongoErr != nil {
		h.appLogger.Error("MongoDB connection error", mongoErr)
		return mongoErr
	}
	h.appLogger.Info("PingMongoDB Success")
	return nil
}

func (h HealthService) PingRedis() error {
	redisErr := h.redisConnection.Ping()
	if redisErr != nil {
		h.appLogger.Error("Redis connection error", redisErr)
		return redisErr
	}
	h.appLogger.Info("PingRedis Success")
	return nil
}

func (h HealthService) PingQueue() error {
	queueErr := h.queueConnection.Ping()
	if queueErr != nil {
		h.appLogger.Error("Queue connection error", queueErr)
		return queueErr
	}
	h.appLogger.Info("PingQueue")
	return nil
}

type IHealthService interface {
	PingMongoDB() error
	PingRedis() error
	PingQueue() error
}

func NewHealthService(redisConnection db.IRedisConnection, mongoConnection db.IMongoDBConnection, queueConnection queue.IQueueConnection, logger logger.ILogger) IHealthService {
	return HealthService{
		redisConnection: redisConnection,
		mongoConnection: mongoConnection,
		queueConnection: queueConnection,
		appLogger:       logger}
}
