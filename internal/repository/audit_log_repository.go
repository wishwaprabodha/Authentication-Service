package repository

import (
	"context"

	"github.com/wishwaprabodha/AuthenticationService/internal/logger"
	"github.com/wishwaprabodha/AuthenticationService/internal/models"
	"github.com/wishwaprabodha/AuthenticationService/internal/repository/db"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type AuditLogRepository struct {
	mongoDB db.IMongoDBConnection
	logger  logger.ILogger
}

type IAuditLogRepository interface {
	Create(log *models.AuditLog) error
	FindByUserID(userID string, limit int) ([]models.AuditLog, error)
	FindByEventType(eventType string, limit int) ([]models.AuditLog, error)
}

func NewAuditLogRepository(mongoDB db.IMongoDBConnection, logger logger.ILogger) IAuditLogRepository {
	return &AuditLogRepository{
		mongoDB: mongoDB,
		logger:  logger,
	}
}

func (r *AuditLogRepository) GetMongoClient() *mongo.Client {
	return r.mongoDB.GetClient()
}

func (r *AuditLogRepository) getCollection() *mongo.Collection {
	return r.GetMongoClient().Database("auth_local_db").Collection("audit_logs")
}

func (r *AuditLogRepository) Create(log *models.AuditLog) error {
	ctx := context.Background()
	_, err := r.getCollection().InsertOne(ctx, log)
	if err != nil {
		r.logger.Error("Failed to insert audit log into MongoDB", err)
		return err
	}
	return nil
}

func (r *AuditLogRepository) FindByUserID(userID string, limit int) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	ctx := context.Background()

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	if limit > 0 {
		opts.SetLimit(int64(limit))
	}

	cursor, err := r.getCollection().Find(ctx, bson.M{"user_id": userID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &logs); err != nil {
		return nil, err
	}

	return logs, nil
}

func (r *AuditLogRepository) FindByEventType(eventType string, limit int) ([]models.AuditLog, error) {
	var logs []models.AuditLog
	ctx := context.Background()

	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})
	if limit > 0 {
		opts.SetLimit(int64(limit))
	}

	cursor, err := r.getCollection().Find(ctx, bson.M{"event_type": eventType}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &logs); err != nil {
		return nil, err
	}

	return logs, nil
}
