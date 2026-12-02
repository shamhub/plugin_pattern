package mongodb

import (
	"context"

	"github.com/dummy/pkg/config"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type MongoDBClient struct {
	client *mongo.Client
	*mongo.Database
	config *mongoConfig
}

func NewDBClient(envConfig config.Config) *MongoDBClient {
	return nil
}

func (client *MongoDBClient) Aggregate(context.Context, interface{},
	...*options.AggregateOptions) (*mongo.Cursor, error) {
	return nil, nil
}

func (client *MongoDBClient) Client() *mongo.Client {
	return nil
}

func (client *MongoDBClient) Collection(string, ...*options.CollectionOptions) *mongo.Collection {
	return nil
}

func (client *MongoDBClient) CreateCollection(context.Context, string,
	...*options.CreateCollectionOptions) error {
	return nil
}

func (client *MongoDBClient) CreateView(context.Context, string, string, interface{},
	...*options.CreateViewOptions) error {
	return nil
}

func (client *MongoDBClient) Drop(context.Context) error {
	return nil
}

func (client *MongoDBClient) ListCollectioNames(context.Context, interface{}, ...*options.ListCollectionsOptions) ([]string, error) {
	return nil, nil
}

func (client *MongoDBClient) ListCollectionSpecifications(context.Context, interface{},
	...*options.ListCollectionsOptions) (*mongo.Cursor, error) {
	return nil, nil
}
