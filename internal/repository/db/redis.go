package db

import (
	"context"
	"fmt"
	"time"

	"github.com/wishwaprabodha/AuthenticationService/internal/config"
	"github.com/wishwaprabodha/AuthenticationService/internal/logger"

	"github.com/redis/go-redis/v9"
)

type RedisConnection struct {
	Client *redis.Client
	Logger logger.ILogger
}

var ctx context.Context
var redisConnection RedisConnection

func NewRedisConnection(config config.RedisConfig, logger logger.ILogger) (IRedisConnection, error) {

	if redisConnection.Client != nil {
		return &RedisConnection{
			Client: redisConnection.Client,
			Logger: logger,
		}, nil
	}

	redisConnection.Client = redis.NewClient(&redis.Options{
		Addr:     fmt.Sprintf("%s:%s", config.Host, config.Port),
		Password: config.Password,
		Username: config.Username,
		DB:       config.DB,
	})

	return &RedisConnection{
		Client: redisConnection.Client,
	}, nil
}

type IRedisConnection interface {
	Get(key string) (string, error)
	Set(key string, value interface{}, expiration time.Duration) error
	Delete(key string) error
	Ping() error
	Close() error
}

func (r *RedisConnection) Get(key string) (string, error) {
	ctx := context.Background()
	val, err := r.Client.Get(ctx, key).Result()
	if err != nil {
		return "", err
	}
	return val, nil
}

func (r *RedisConnection) Set(key string, value interface{}, expiration time.Duration) error {
	ctx := context.Background()
	err := r.Client.Set(ctx, key, value, expiration).Err()
	if err != nil {
		return err
	}
	return nil
}

func (r *RedisConnection) Delete(key string) error {
	ctx := context.Background()
	err := r.Client.Del(ctx, key).Err()
	if err != nil {
		return err
	}
	return nil
}

func (r *RedisConnection) Ping() error {
	ctx := context.Background()
	_, err := r.Client.Ping(ctx).Result()
	if err != nil {
		return err
	}
	return nil
}

func (r *RedisConnection) Close() error {
	err := r.Client.Close()
	if err != nil {
		return err
	}
	return nil
}
