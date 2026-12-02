package redisdb

import (
	"context"

	"github.com/dummy/pkg/config"
)

type RedisDBClient struct {
}

func NewDBClient(envConfig config.Config) *RedisDBClient {
	return nil
}

func (client *RedisDBClient) Get(context.Context, string) (interface{}, error) {
	return nil, nil
}
func (client *RedisDBClient) Set(context.Context, string, int) error {
	return nil
}

func (client *RedisDBClient) IsSet() bool {
	return false
}
