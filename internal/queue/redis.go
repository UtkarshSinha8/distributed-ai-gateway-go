package queue

import (
	"context"
	"encoding/json"
	"fmt"

	"ai-gateway/internal/models"

	"github.com/redis/go-redis/v9"
)

var Ctx = context.Background()

var RedisClient *redis.Client

func InitRedis() {
	RedisClient = redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
	})

	_, err := RedisClient.Ping(Ctx).Result()
	if err != nil {
		panic(err)
	}

	fmt.Println("Redis connected successfully")
}

func PushJob(job models.Job) error {
	jobJSON, err := json.Marshal(job)
	if err != nil {
		return err
	}

	err = RedisClient.LPush(
		Ctx,
		"jobs",
		jobJSON,
	).Err()

	if err != nil {
		return err
	}

	fmt.Println("Job pushed to Redis queue")

	return nil
}
