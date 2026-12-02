package db

import (
	"github.com/dummy/internal/dbclient"
	"github.com/dummy/pkg/config"
)

func InitializeDBClient(envConfig config.Config) *dbclient.DBClient {

	dbConfigValue := envConfig.Get("DATASTORE_TYPE")
	dbClient := dbclient.Initialize(envConfig, dbConfigValue)
	return dbClient
}
