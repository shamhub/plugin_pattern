package dbclient

import (
	"context"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type DBClient struct {
	MongoDBClient
	RedisDBClient
}

type MongoDBClient interface {
	Aggregate(context.Context, interface{},
		...*options.AggregateOptions) (*mongo.Cursor, error)
	Client() *mongo.Client
	Collection(string, ...*options.CollectionOptions) *mongo.Collection
	CreateCollection(context.Context, string,
		...*options.CreateCollectionOptions) error
	CreateView(context.Context, string, string, interface{},
		...*options.CreateViewOptions) error
	Drop(context.Context) error
	ListCollectioNames(context.Context, interface{}, ...*options.ListCollectionsOptions) ([]string, error)
	ListCollectionSpecifications(context.Context, interface{},
		...*options.ListCollectionsOptions) (*mongo.Cursor, error)
}

type RedisDBClient interface {
	Get(context.Context, string) (interface{}, error)
	Set(context.Context, string, int) error
	IsSet() bool
}
