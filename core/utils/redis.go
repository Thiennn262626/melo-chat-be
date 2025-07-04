package utils

import (
	"context"
	"log"
	"melo-chat-be/config"
	"time"

	"github.com/redis/go-redis/v9"
)

type R struct{}

var (
	RedisService = &R{}
	ctx          = context.Background()
)

// Trả về Redis client từ config
func GetRedis() *redis.Client {
	return config.GetRedis()
}

// Set key với TTL (thời gian sống)
func (r *R) Set(key string, value interface{}, ttl time.Duration) error {
	err := GetRedis().Set(ctx, key, value, ttl).Err()
	if err != nil {
		log.Printf("[Redis] SET error: %v", err)
	}
	return err
}

// Get key (trả về string)
func (r *R) Get(key string) (string, error) {
	val, err := GetRedis().Get(ctx, key).Result()
	if err != nil && err != redis.Nil {
		log.Printf("[Redis] GET error: %v", err)
	}
	return val, err
}

// Delete key
func (r *R) Del(key string) error {
	_, err := GetRedis().Del(ctx, key).Result()
	if err != nil {
		log.Printf("[Redis] DEL error: %v", err)
	}
	return err
}

// Check key tồn tại
func (r *R) Exists(key string) (bool, error) {
	count, err := GetRedis().Exists(ctx, key).Result()
	if err != nil {
		log.Printf("[Redis] EXISTS error: %v", err)
		return false, err
	}
	return count == 1, nil
}
