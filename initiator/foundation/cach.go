package foundation

import (
	"context"
	"paymentgateway/internal/constant/state"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	goredislib "github.com/redis/go-redis/v9"

	"github.com/go-redsync/redsync/v4"
	"github.com/go-redsync/redsync/v4/redis/goredis/v9"
	"go.uber.org/zap"
)

func InitRedis(log logit.Logger, config state.RedisConfig) (*goredislib.Client, *redsync.Redsync) {
	//url := "redis://user:password@localhost:6379/0?protocol=3"
	ctx := context.Background()

	opts, err := goredislib.ParseURL(config.RedisURL)
	if err != nil {
		log.Fatal(ctx, "unable to parse redis url",
			zap.Error(err))

		return nil, nil
	}

	client := goredislib.NewClient(opts)

	// Ping the Redis server to check the connection
	_, err = client.Ping(ctx).Result()
	if err != nil {
		log.Fatal(ctx, "unable to connect to Redis server",
			zap.Error(err))

		return nil, nil
	}
	// Enable keyspace notifications for expired events
	err = client.ConfigSet(ctx, "notify-keyspace-events", "Ex").Err()
	if err != nil {
		log.Error(ctx, "failed to set notify-keyspace-events", zap.Error(err))
	} else {
		log.Info(ctx, "Keyspace notifications for expiration enabled")
	}
	// ⭐ Redsync setup from your existing Redis client
	pool := goredis.NewPool(client)
	rs := redsync.New(pool)

	return client, rs
}
