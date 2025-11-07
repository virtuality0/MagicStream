package database

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func DbInstance() *mongo.Client {
	err := godotenv.Load(".env")

	if err != nil {
		fmt.Println("Cannot load env file")
	}

	MongoDb := os.Getenv("DATABASE_URL")

	if MongoDb == "" {
		log.Fatal("Database url not found")
	}

	clientOptions := options.Client().ApplyURI(MongoDb)
	client, err := mongo.Connect(clientOptions)

	if err != nil {
		return nil
	}

	return client
}

var Client = DbInstance()

func OpenCollection(collectionName string) *mongo.Collection {
	err := godotenv.Load(".env")
	if err != nil {
		log.Println("Warning: unable to find .env file")
	}

	dbName := os.Getenv("DATABASE_NAME")

	collection := Client.Database(dbName).Collection(collectionName)

	if collection == nil {
		return nil
	}

	return collection
}
