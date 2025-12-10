package repository

import (
	"context"

	"github.com/wishwaprabodha/AuthenticationService/internal/logger"
	"github.com/wishwaprabodha/AuthenticationService/internal/models"
	"github.com/wishwaprabodha/AuthenticationService/internal/repository/db"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type PermissionRepository struct {
	mongoDB db.IMongoDBConnection
	logger  logger.ILogger
}

type IPermissionRepository interface {
	Create(permission *models.Permission) error
	FindByID(id string) (models.Permission, error)
	FindByName(name string) (models.Permission, error)
	FindAll() ([]models.Permission, error)
	FindByIDs(ids []string) ([]models.Permission, error)
	Update(id string, updateParams map[string]interface{}) (models.Permission, error)
	Delete(id string) error
}

func NewPermissionRepository(mongoDB db.IMongoDBConnection, logger logger.ILogger) IPermissionRepository {
	return &PermissionRepository{
		mongoDB: mongoDB,
		logger:  logger,
	}
}

func (pr *PermissionRepository) GetMongoClient() *mongo.Client {
	return pr.mongoDB.GetClient()
}

func (pr *PermissionRepository) Create(permission *models.Permission) error {
	ctx := context.Background()
	_, err := pr.GetMongoClient().Database("auth_local_db").Collection("permissions").InsertOne(ctx, permission)
	if err != nil {
		pr.logger.Error("Failed to insert permission into MongoDB", err)
		return err
	}
	pr.logger.Info("Permission inserted into MongoDB", map[string]interface{}{"permission_id": permission.ID})
	return nil
}

func (pr *PermissionRepository) FindByID(id string) (models.Permission, error) {
	var permission models.Permission
	ctx := context.Background()
	err := pr.GetMongoClient().Database("auth_local_db").Collection("permissions").FindOne(ctx, bson.M{"_id": id}).Decode(&permission)
	if err != nil {
		return models.Permission{}, err
	}
	return permission, nil
}

func (pr *PermissionRepository) FindByName(name string) (models.Permission, error) {
	var permission models.Permission
	ctx := context.Background()
	err := pr.GetMongoClient().Database("auth_local_db").Collection("permissions").FindOne(ctx, bson.M{"name": name}).Decode(&permission)
	if err != nil {
		return models.Permission{}, err
	}
	return permission, nil
}

func (pr *PermissionRepository) FindAll() ([]models.Permission, error) {
	var permissions []models.Permission
	ctx := context.Background()
	cursor, err := pr.GetMongoClient().Database("auth_local_db").Collection("permissions").Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &permissions); err != nil {
		return nil, err
	}
	return permissions, nil
}

func (pr *PermissionRepository) FindByIDs(ids []string) ([]models.Permission, error) {
	var permissions []models.Permission
	ctx := context.Background()
	cursor, err := pr.GetMongoClient().Database("auth_local_db").Collection("permissions").Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &permissions); err != nil {
		return nil, err
	}
	return permissions, nil
}

func (pr *PermissionRepository) Update(id string, updateParams map[string]interface{}) (models.Permission, error) {
	var updatedPermission models.Permission
	ctx := context.Background()
	updateModel := bson.M{}

	for key, value := range updateParams {
		updateModel[key] = value
	}

	updateQuery := bson.M{"$set": updateModel}
	err := pr.GetMongoClient().Database("auth_local_db").Collection("permissions").FindOneAndUpdate(
		ctx,
		bson.M{"_id": id},
		updateQuery,
	).Decode(&updatedPermission)
	if err != nil {
		return updatedPermission, err
	}
	return updatedPermission, nil
}

func (pr *PermissionRepository) Delete(id string) error {
	ctx := context.Background()
	_, err := pr.GetMongoClient().Database("auth_local_db").Collection("permissions").DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	return nil
}
