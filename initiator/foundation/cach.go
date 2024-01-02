package foundation

import (
	"context"
	"paymentgateway/internal/constant/errors"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/go-redis/redis/v8"
	"github.com/spf13/viper"
)

func InitRedis(log logit.Logger) *redis.Client {
	//url := "redis://user:password@localhost:6379/0?protocol=3"
	url := viper.GetString("redis.redis_url")
	opts, err := redis.ParseURL(url)
	if err != nil {
		panic(err)
	}
	client := redis.NewClient(opts)

	// Ping the Redis server to check the connection
	_, err = client.Ping(context.Background()).Result()
	if err != nil {
		errors.ErrInternalServerError.Wrap(err, "unable to connect to Redis server")
		log.Fatal(context.Background(), "unable to connect to Redis server")
		return nil
	}
	return client
}
