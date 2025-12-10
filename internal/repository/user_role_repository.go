package repository

import (
	"context"

	"github.com/wishwaprabodha/AuthenticationService/internal/logger"
	"github.com/wishwaprabodha/AuthenticationService/internal/models"
	"github.com/wishwaprabodha/AuthenticationService/internal/repository/db"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type UserRoleRepository struct {
	mongoDB db.IMongoDBConnection
	logger  logger.ILogger
}

type IUserRoleRepository interface {
	Create(userRole *models.UserRole) error
	FindByUserID(userID string) ([]models.UserRole, error)
	FindByRoleID(roleID string) ([]models.UserRole, error)
	DeleteByUserID(userID string) error
	DeleteByUserIDAndRoleID(userID, roleID string) error
}

func NewUserRoleRepository(mongoDB db.IMongoDBConnection, logger logger.ILogger) IUserRoleRepository {
	return &UserRoleRepository{
		mongoDB: mongoDB,
		logger:  logger,
	}
}

func (urr *UserRoleRepository) GetMongoClient() *mongo.Client {
	return urr.mongoDB.GetClient()
}

func (urr *UserRoleRepository) Create(userRole *models.UserRole) error {
	ctx := context.Background()
	_, err := urr.GetMongoClient().Database("auth_local_db").Collection("user_roles").InsertOne(ctx, userRole)
	if err != nil {
		urr.logger.Error("Failed to insert user role into MongoDB", err)
		return err
	}
	urr.logger.Info("User role inserted into MongoDB", map[string]interface{}{"user_id": userRole.UserID, "role_id": userRole.RoleID})
	return nil
}

func (urr *UserRoleRepository) FindByUserID(userID string) ([]models.UserRole, error) {
	var userRoles []models.UserRole
	ctx := context.Background()
	cursor, err := urr.GetMongoClient().Database("auth_local_db").Collection("user_roles").Find(ctx, bson.M{"user_id": userID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &userRoles); err != nil {
		return nil, err
	}
	return userRoles, nil
}

func (urr *UserRoleRepository) FindByRoleID(roleID string) ([]models.UserRole, error) {
	var userRoles []models.UserRole
	ctx := context.Background()
	cursor, err := urr.GetMongoClient().Database("auth_local_db").Collection("user_roles").Find(ctx, bson.M{"role_id": roleID})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &userRoles); err != nil {
		return nil, err
	}
	return userRoles, nil
}

func (urr *UserRoleRepository) DeleteByUserID(userID string) error {
	ctx := context.Background()
	_, err := urr.GetMongoClient().Database("auth_local_db").Collection("user_roles").DeleteMany(ctx, bson.M{"user_id": userID})
	if err != nil {
		return err
	}
	return nil
}

func (urr *UserRoleRepository) DeleteByUserIDAndRoleID(userID, roleID string) error {
	ctx := context.Background()
	_, err := urr.GetMongoClient().Database("auth_local_db").Collection("user_roles").DeleteOne(ctx, bson.M{"user_id": userID, "role_id": roleID})
	if err != nil {
		return err
	}
	return nil
}
