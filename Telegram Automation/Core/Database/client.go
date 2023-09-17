package database

import (
	utils "Telegram/Core/Utils"
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

const (
	CollectionName = "slot"
	DatabaseName   = "slots"
	ApiUrl         = "mongodb+srv://aransservices1:Ew9UwKV9Ir6qHJ6n@cluster0.yy8enx1.mongodb.net/?retryWrites=true&w=majority"
)

type Database struct {
	Client     *mongo.Client
	Db         *mongo.Database
	Collection string
}

func NewDatabase(name string) *Database {
	client, err := CreateNewMongoClient()

	if err != nil {
		utils.LogPanic(err.Error())
	}

	client.Db = client.CreateNewMongoDB(name)

	client.SetCollections(CollectionName)

	return client
}

func CreateNewMongoClient() (*Database, error) {
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	clientOptions := options.Client().ApplyURI(ApiUrl).SetServerAPIOptions(serverAPI)

	client, err := mongo.Connect(context.Background(), clientOptions)

	if err != nil {
		return nil, err
	}

	if err = client.Ping(context.Background(), nil); err != nil {
		return nil, err
	}

	return &Database{Client: client}, nil
}

func (c *Database) CreateNewMongoDB(name string) *mongo.Database {
	database := c.Client.Database(name)

	return database
}

func (c *Database) Close() {
	c.Client.Disconnect(context.Background())
}
