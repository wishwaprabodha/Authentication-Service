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

type UserRepository struct {
	mongoDB db.IMongoDBConnection
	mySQLDB db.IMysqlConnection
	logger  logger.ILogger
}

type IUserRepository interface {
	Create(user *models.User) error
	FindByID(id string) (models.User, error)
	FindByEmail(email string) (models.User, error)
	UpdateByEmail(updateParams map[string]interface{}, email string) (models.User, error)
	DeleteByEmail(email string) error
}

func NewUserRepository(mongoDB db.IMongoDBConnection, mySQLDB db.IMysqlConnection, logger logger.ILogger) IUserRepository {
	return &UserRepository{
		mongoDB: mongoDB,
		mySQLDB: mySQLDB,
		logger:  logger,
	}
}

func (ur *UserRepository) GetMongoClient() *mongo.Client {
	return ur.mongoDB.GetClient()
}

func (ur *UserRepository) Create(user *models.User) error {
	ctx := context.Background()
	result, err := ur.GetMongoClient().Database("auth_local_db").Collection("users").InsertOne(ctx,
		user)
	if err != nil {
		ur.logger.Error("Failed to insert user into MongoDB", err)
		return err
	}
	user.ID = result.InsertedID.(string)
	ur.logger.Info("User inserted into MongoDB", map[string]interface{}{"user_id": user.ID})
	return nil
}

func (ur *UserRepository) FindByID(id string) (models.User, error) {
	var user models.User
	ctx := context.Background()
	// Use string ID directly since we store UUIDs as strings, not ObjectIDs
	err := ur.GetMongoClient().Database("auth_local_db").Collection("users").FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}

func (ur *UserRepository) FindByEmail(email string) (models.User, error) {
	var user models.User
	ctx := context.Background()
	err := ur.GetMongoClient().Database("auth_local_db").Collection("users").FindOne(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}

func (ur *UserRepository) UpdateByEmail(updateParams map[string]interface{}, email string) (models.User, error) {
	var updatedUser models.User
	ctx := context.Background()
	updateModel := bson.M{}

	for key, value := range updateParams {
		if updateModel[key] != "email" {
			updateModel[key] = value
		}
	}

	updateQuery := bson.M{"$set": updateModel}
	opts := options.FindOneAndUpdate().SetReturnDocument(options.After)

	err := ur.GetMongoClient().Database("auth_local_db").Collection("users").FindOneAndUpdate(ctx,
		bson.M{"email": email},
		updateQuery,
		opts).Decode(&updatedUser)
	if err != nil {
		return updatedUser, err
	}
	return updatedUser, nil
}

func (ur *UserRepository) DeleteByEmail(email string) error {
	var user models.User
	ctx := context.Background()
	err := ur.GetMongoClient().Database("auth_local_db").Collection("users").FindOneAndDelete(ctx, bson.M{"email": email}).Decode(&user)
	if err != nil {
		return err
	}
	return nil
}
