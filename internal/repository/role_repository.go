package repository

import (
	"context"

	"github.com/wishwaprabodha/AuthenticationService/internal/logger"
	"github.com/wishwaprabodha/AuthenticationService/internal/models"
	"github.com/wishwaprabodha/AuthenticationService/internal/repository/db"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

type RoleRepository struct {
	mongoDB db.IMongoDBConnection
	logger  logger.ILogger
}

type IRoleRepository interface {
	Create(role *models.Role) error
	FindByID(id string) (models.Role, error)
	FindByName(name string) (models.Role, error)
	FindAll() ([]models.Role, error)
	Update(id string, updateParams map[string]interface{}) (models.Role, error)
	Delete(id string) error
}

func NewRoleRepository(mongoDB db.IMongoDBConnection, logger logger.ILogger) IRoleRepository {
	return &RoleRepository{
		mongoDB: mongoDB,
		logger:  logger,
	}
}

func (rr *RoleRepository) GetMongoClient() *mongo.Client {
	return rr.mongoDB.GetClient()
}

func (rr *RoleRepository) Create(role *models.Role) error {
	ctx := context.Background()
	_, err := rr.GetMongoClient().Database("auth_local_db").Collection("roles").InsertOne(ctx, role)
	if err != nil {
		rr.logger.Error("Failed to insert role into MongoDB", err)
		return err
	}
	rr.logger.Info("Role inserted into MongoDB", map[string]interface{}{"role_id": role.ID})
	return nil
}

func (rr *RoleRepository) FindByID(id string) (models.Role, error) {
	var role models.Role
	ctx := context.Background()
	err := rr.GetMongoClient().Database("auth_local_db").Collection("roles").FindOne(ctx, bson.M{"_id": id}).Decode(&role)
	if err != nil {
		return models.Role{}, err
	}
	return role, nil
}

func (rr *RoleRepository) FindByName(name string) (models.Role, error) {
	var role models.Role
	ctx := context.Background()
	err := rr.GetMongoClient().Database("auth_local_db").Collection("roles").FindOne(ctx, bson.M{"name": name}).Decode(&role)
	if err != nil {
		return models.Role{}, err
	}
	return role, nil
}

func (rr *RoleRepository) FindAll() ([]models.Role, error) {
	var roles []models.Role
	ctx := context.Background()
	cursor, err := rr.GetMongoClient().Database("auth_local_db").Collection("roles").Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &roles); err != nil {
		return nil, err
	}
	return roles, nil
}

func (rr *RoleRepository) Update(id string, updateParams map[string]interface{}) (models.Role, error) {
	var updatedRole models.Role
	ctx := context.Background()
	updateModel := bson.M{}

	for key, value := range updateParams {
		updateModel[key] = value
	}

	updateQuery := bson.M{"$set": updateModel}
	err := rr.GetMongoClient().Database("auth_local_db").Collection("roles").FindOneAndUpdate(
		ctx,
		bson.M{"_id": id},
		updateQuery,
	).Decode(&updatedRole)
	if err != nil {
		return updatedRole, err
	}
	return updatedRole, nil
}

func (rr *RoleRepository) Delete(id string) error {
	ctx := context.Background()
	_, err := rr.GetMongoClient().Database("auth_local_db").Collection("roles").DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}
	return nil
}
