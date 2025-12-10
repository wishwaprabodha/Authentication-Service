package db

import (
	"context"
	"time"

	"github.com/wishwaprabodha/AuthenticationService/internal/config"
	"github.com/wishwaprabodha/AuthenticationService/internal/logger"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDBConnection struct {
	MongoConfig config.MongoDBConfig
	logger      logger.ILogger
	MongoClient *mongo.Client
}

var connection *mongo.Client
var err error

func NewMongoConnection(mongoConfig config.MongoDBConfig, logger logger.ILogger) (IMongoDBConnection, error) {

	if connection != nil {
		logger.Info("returning existing mongo connection")
		return &MongoDBConnection{
			MongoClient: connection,
		}, nil
	}

	var mongoURI string
	if mongoConfig.Uri != "" {
		mongoURI = mongoConfig.Uri
		logger.Info("Connecting with Mongo Atlas")
	}
	clientOptions := options.Client().ApplyURI(mongoURI)

	connection, connErr := mongo.Connect(context.TODO(), clientOptions)
	if connErr != nil {
		logger.Error("mongo connection failed: ", connErr)
		return nil, connErr
	}

	logger.Info("New mongo connection created")
	return &MongoDBConnection{
		MongoClient: connection,
	}, nil
}

type IMongoDBConnection interface {
	GetClient() *mongo.Client
	Disconnect(ctx context.Context) error
	PingMongo(timeout time.Duration) error
}

func (m *MongoDBConnection) Disconnect(ctx context.Context) error {
	if m.MongoClient != nil {
		return m.MongoClient.Disconnect(ctx)
	}
	return nil
}

func (m *MongoDBConnection) PingMongo(timeout time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	return m.MongoClient.Ping(ctx, nil)
}

func (m *MongoDBConnection) GetClient() *mongo.Client {
	return m.MongoClient
}
