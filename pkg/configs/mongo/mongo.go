package mongo

import (
	"context"
	"os"
	"company-service/pkg/services/utils/logger"
	"time"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"go.uber.org/zap"
)

var client *mongo.Client

func Connect() {
	uri := os.Getenv("MONGODB_URI")
	if uri == "" {
		logger.Fatal("MONGODB_URI not set in environment")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	var err error
	client, err = mongo.Connect(ctx, options.Client().ApplyURI(uri))
	if err != nil {
		logger.Fatal("Failed to connect to MongoDB", zap.Error(err))
	}

	if err := client.Ping(ctx, nil); err != nil {
		logger.Fatal("Failed to ping MongoDB", zap.Error(err))
	}

	logger.Info("Connected to MongoDB successfully")
}

func GetCollection(collection string, database string) *mongo.Collection {
	if database == "" {
		database = os.Getenv("MONGO_DB")
	}
	return client.Database(database).Collection(collection)
}

func Disconnect() {
	if client != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := client.Disconnect(ctx); err != nil {
			logger.Error("Error disconnecting from MongoDB", zap.Error(err))
		} else {
			logger.Info("Disconnected from MongoDB")
		}
	}
}

func GetClient() *mongo.Client {
	return client
}
