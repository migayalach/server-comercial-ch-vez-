package database

import (
	"context"

	"github.com/redis/go-redis/v9"
)

var Redis *redis.Client

var Ctx = context.Background()

func ConnectRedis() {
	Redis = redis.NewClient(&redis.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	if err := Redis.Ping(Ctx).Err(); err != nil {
		panic(err)
	}
}
