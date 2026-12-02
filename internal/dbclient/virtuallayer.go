package dbclient

import (
	"github.com/dummy/internal/dbclient/mongodb"
	"github.com/dummy/internal/dbclient/redisdb"
	"github.com/dummy/pkg/config"
)

func Initialize(envConfig config.Config, dbConfigValue string) *DBClient {

	var mongoDBClient MongoDBClient
	var redisDBClient RedisDBClient

	if dbConfigValue == "mongodb" {
		mongoDBClient = mongodb.NewDBClient(envConfig)
	} else if dbConfigValue == "redisdb" {
		redisDBClient = redisdb.NewDBClient(envConfig)
	}

	return &DBClient{
		MongoDBClient: mongoDBClient,
		RedisDBClient: redisDBClient,
	}
}
