package repository

import (
	"context"
	"time"

	"github.com/wishwaprabodha/AuthenticationService/internal/logger"
	"github.com/wishwaprabodha/AuthenticationService/internal/models"
	"github.com/wishwaprabodha/AuthenticationService/internal/repository/db"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type PasswordResetRepository struct {
	mongoDB db.IMongoDBConnection
	logger  logger.ILogger
}

type IPasswordResetRepository interface {
	Create(token *models.PasswordResetToken) error
	FindByToken(token string) (*models.PasswordResetToken, error)
	MarkAsUsed(token string) error
	DeleteExpiredTokens() error
	DeleteByUserID(userID string) error
}

func NewPasswordResetRepository(mongoDB db.IMongoDBConnection, logger logger.ILogger) IPasswordResetRepository {
	return &PasswordResetRepository{
		mongoDB: mongoDB,
		logger:  logger,
	}
}

func (r *PasswordResetRepository) GetMongoClient() *mongo.Client {
	return r.mongoDB.GetClient()
}

func (r *PasswordResetRepository) getCollection() *mongo.Collection {
	return r.GetMongoClient().Database("auth_local_db").Collection("password_reset_tokens")
}

func (r *PasswordResetRepository) Create(token *models.PasswordResetToken) error {
	ctx := context.Background()
	_, err := r.getCollection().InsertOne(ctx, token)
	if err != nil {
		r.logger.Error("Failed to insert password reset token into MongoDB", err)
		return err
	}
	r.logger.Info("Password reset token inserted into MongoDB", map[string]interface{}{"user_id": token.UserID})
	return nil
}

func (r *PasswordResetRepository) FindByToken(token string) (*models.PasswordResetToken, error) {
	var resetToken models.PasswordResetToken
	ctx := context.Background()
	err := r.getCollection().FindOne(ctx, bson.M{"token": token}).Decode(&resetToken)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &resetToken, nil
}

func (r *PasswordResetRepository) MarkAsUsed(token string) error {
	ctx := context.Background()
	_, err := r.getCollection().UpdateOne(
		ctx,
		bson.M{"token": token},
		bson.M{"$set": bson.M{"used": true}},
	)
	if err != nil {
		r.logger.Error("Failed to mark password reset token as used", err)
		return err
	}
	return nil
}

func (r *PasswordResetRepository) DeleteExpiredTokens() error {
	ctx := context.Background()
	_, err := r.getCollection().DeleteMany(
		ctx,
		bson.M{"expires_at": bson.M{"$lt": time.Now()}},
	)
	if err != nil {
		r.logger.Error("Failed to delete expired tokens", err)
		return err
	}
	return nil
}

func (r *PasswordResetRepository) DeleteByUserID(userID string) error {
	ctx := context.Background()
	_, err := r.getCollection().DeleteMany(
		ctx,
		bson.M{"user_id": userID},
	)
	if err != nil {
		r.logger.Error("Failed to delete password reset tokens by user ID", err)
		return err
	}
	return nil
}
