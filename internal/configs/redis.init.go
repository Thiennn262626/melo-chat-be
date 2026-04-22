package configs

import (
	"context"
	"log"
	"os"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	client              *redis.Client
	once                sync.Once
	connectionTimeout   = 50 * time.Second
	ctx                 = context.Background()
	connectErrorMessage = "Kết nối với redis thất bại"
)

type RedisStatus string

const (
	CONNECT      RedisStatus = "connect"
	END          RedisStatus = "end"
	RECONNECTING RedisStatus = "reconnecting"
	ERROR        RedisStatus = "error"
)

// Cấu hình lấy từ biến môi trường hoặc file riêng
func getRedisOptions() *redis.Options {
	return &redis.Options{
		Addr:     os.Getenv("REDIS_HOST"), // ví dụ: "localhost:6379"
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       0, // DB 0 mặc định
	}
}

// Hàm khởi tạo Redis với timeout
func InitRedis() {
	once.Do(func() {
		client = redis.NewClient(getRedisOptions())

		done := make(chan error, 1)

		// Ping để test kết nối trong 50s
		go func() {
			_, err := client.Ping(ctx).Result()
			done <- err
		}()

		select {
		case err := <-done:
			if err != nil {
				log.Fatalf("connection redis - connectionStatus: %s | Lỗi: %v", ERROR, err)
			} else {
				log.Printf("connection redis - connectionStatus: %s", CONNECT)
			}
		case <-time.After(connectionTimeout):
			log.Fatalf("connection redis - connectionStatus: %s | Lỗi: %s", ERROR, connectErrorMessage)
		}
	})
}

// Trả về redis client
func GetRedis() *redis.Client {
	return client
}

// Đóng kết nối
func CloseRedis() {
	if client != nil {
		err := client.Close()
		if err != nil {
			log.Printf("connection redis - connectionStatus: %s | Đóng thất bại: %v", END, err)
		} else {
			log.Printf("connection redis - connectionStatus: %s", END)
		}
	}
}
