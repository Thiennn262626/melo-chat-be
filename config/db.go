package config

import (
	"context"
	"log"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var MongoClient *mongo.Client
var MongoDatabase *mongo.Database

func ConnectDB() {
	uri := os.Getenv("MONGODB_URI")
	dbName := os.Getenv("MONGODB_DATABASE")

	clientOpts := options.Client().ApplyURI(uri)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, clientOpts)
	if err != nil {
		log.Fatal("❌ Kết nối Mongo thất bại:", err)
	}

	// Ping để kiểm tra thực sự kết nối thành công
	err = client.Ping(ctx, nil)
	if err != nil {
		log.Fatal("❌ Ping Mongo thất bại:", err)
	}

	MongoClient = client
	MongoDatabase = client.Database(dbName)

	log.Println("✅ Đã kết nối thành công MongoDB")
}

// Hàm tiện lấy collection
func GetCollection(collection string) *mongo.Collection {
	return MongoDatabase.Collection(collection)
}
