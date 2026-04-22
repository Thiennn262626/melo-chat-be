package utils

import (
	"context"
	"encoding/json"
	"log"
	"melo-chat-be/internal/configs"
	"time"

	"github.com/redis/go-redis/v9"
)

type R struct{}

var (
	RedisService = &R{}
)

// Trả về Redis client từ config
func GetRedis() *redis.Client {
	return configs.GetRedis()
}

func (r *R) SetJSON(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	bytes, err := json.Marshal(value)
	if err != nil {
		return err
	}
	return GetRedis().Set(ctx, key, bytes, ttl).Err()
}

func (r *R) GetJSON(ctx context.Context, key string, dest interface{}) error {
	val, err := GetRedis().Get(ctx, key).Result()
	if err != nil {
		return err
	}
	return json.Unmarshal([]byte(val), dest)
}

// Set key với TTL (thời gian sống)
func (r *R) Set(ctx context.Context, key string, value interface{}, ttl time.Duration) error {
	err := GetRedis().Set(ctx, key, value, ttl).Err()
	if err != nil {
		log.Printf("[Redis] SET error: %v", err)
	}
	return err
}

// Get key (trả về string)
func (r *R) Get(ctx context.Context, key string) (string, error) {
	val, err := GetRedis().Get(ctx, key).Result()
	if err != nil && err != redis.Nil {
		log.Printf("[Redis] GET error: %v", err)
	}
	return val, err
}

// Delete key
func (r *R) Del(ctx context.Context, key string) error {
	_, err := GetRedis().Del(ctx, key).Result()
	if err != nil {
		log.Printf("[Redis] DEL error: %v", err)
	}
	return err
}

// Check key tồn tại
func (r *R) Exists(ctx context.Context, key string) (bool, error) {
	count, err := GetRedis().Exists(ctx, key).Result()
	if err != nil {
		log.Printf("[Redis] EXISTS error: %v", err)
		return false, err
	}
	return count == 1, nil
}

// Keys trả về danh sách key khớp với pattern
func (r *R) Keys(ctx context.Context, pattern string) ([]string, error) {
	keys, err := GetRedis().Keys(ctx, pattern).Result()
	if err != nil {
		log.Printf("[Redis] Lỗi khi lấy keys với pattern %s: %v", pattern, err)
		return nil, err
	}
	return keys, nil
}
