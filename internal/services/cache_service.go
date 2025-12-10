package services

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/wishwaprabodha/AuthenticationService/internal/repository/db"

	"github.com/go-redis/redis/v8"
	"github.com/rs/zerolog/log"
)

// CacheService handles Redis caching operations
type CacheService struct {
	Connection *db.RedisConnection
}

func NewCacheService(redisConnection *db.RedisConnection) (ICacheService, error) {
	return &CacheService{
		Connection: redisConnection,
	}, nil
}

type ICacheService interface {
	Close() error
	Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error
	Get(ctx context.Context, key string, dest interface{}) error
	Delete(ctx context.Context, key string) error
}

// Close closes the Redis connection
func (s *CacheService) Close() error {
	if s.Connection.Client != nil {
		return s.Connection.Close()
	}
	return nil
}

// Set stores a value in the cache with the given key and expiration
func (s *CacheService) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {

	// Marshal the value to JSON
	jsonValue, err := json.Marshal(value)
	if err != nil {
		log.Error().Err(err).Str("key", key).Msg("Failed to marshal cache value")
		return err
	}

	// Store in Redis
	err = s.Connection.Set(key, jsonValue, expiration)
	if err != nil {
		log.Error().Err(err).Str("key", key).Msg("Failed to set cache value")
		return err
	}

	return nil
}

// Get retrieves a value from the cache with the given key
func (s *CacheService) Get(ctx context.Context, key string, dest any) error {

	// Get from Redis
	jsonValue, err := s.Connection.Get(key)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			// Key does not exist
			return nil
		}
		log.Error().Err(err).Str("key", key).Msg("Failed to get cache value")
		return err
	}

	// Unmarshal the JSON value
	err = json.Unmarshal([]byte(jsonValue), dest)
	if err != nil {
		log.Error().Err(err).Str("key", key).Msg("Failed to unmarshal cache value")
		return err
	}

	return nil
}

// Delete removes a value from the cache with the given key
func (s *CacheService) Delete(ctx context.Context, key string) error {

	err := s.Connection.Delete(key)
	if err != nil {
		log.Error().Err(err).Str("key", key).Msg("Failed to delete cache value")
		return err
	}

	return nil
}
