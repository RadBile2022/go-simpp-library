package infrastructure

import (
	"context"
	"log"
	"log/slog"

	"github.com/redis/go-redis/v9"
)

type Redis interface {
	GetClient() *redis.Client
	Close() error
}

func NewRedis(connection string) Redis {
	opts, err := redis.ParseURL(connection)
	if err != nil {
		log.Fatal("Failed to parsing redis connection: ", err)
	}
	client := redis.NewClient(opts)
	_, err = client.Ping(context.Background()).Result()
	if err != nil {
		log.Fatal("Error when pinging to redis: ", err)
	}
	log.Println("Connection to Redis established successfully...")
	return &redisW{
		client: client,
	}
}

type redisW struct {
	client *redis.Client
}

func (infra *redisW) GetClient() *redis.Client {
	return infra.client
}

func (infra *redisW) Close() error {
	slog.Info("Closing redis connection...")
	return infra.client.Close()
}
