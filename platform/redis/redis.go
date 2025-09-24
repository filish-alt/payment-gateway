package redis

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// CacheService is a generic Redis cache service that can be used by different modules
type CacheService[T any] struct {
	client     *redis.Client
	defaultTTL time.Duration
}

// NewCacheService creates a new CacheService instance for a specific module
func NewCacheService[T any](rdb *redis.Client, ttl time.Duration) *CacheService[T] {
	return &CacheService[T]{
		client:     rdb,
		defaultTTL: ttl,
	}
}

// Get retrieves an item from cache
func (c *CacheService[T]) Get(ctx context.Context, key string) (*T, error) {
	data, err := c.client.Get(ctx, key).Result()
	if err != nil {
		if err == redis.Nil {
			return nil, nil //nolint:nilnil
		}

		return nil, fmt.Errorf("failed to get item from cache: %w", err)
	}

	var item T
	if err := json.Unmarshal([]byte(data), &item); err != nil {
		return nil, fmt.Errorf("failed to unmarshal cached item: %w", err)
	}

	return &item, nil
}

// Set stores an item in cache and tracks the key
func (c *CacheService[T]) Set(ctx context.Context, key string, item *T) error {
	data, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("failed to marshal item: %w", err)
	}

	if err := c.client.Set(ctx, key, data, c.defaultTTL).Err(); err != nil {
		return fmt.Errorf("failed to cache item: %w", err)
	}

	return nil
}

// Delete removes an item from cache
func (c *CacheService[T]) Delete(ctx context.Context, key ...string) error {
	if err := c.client.Unlink(ctx, key...).Err(); err != nil {
		return fmt.Errorf("failed to delete item from cache: %w", err)
	}

	return nil
}

// GetClient returns the underlying Redis client
func (c *CacheService[T]) GetClient() *redis.Client {
	return c.client
}

// SetTTL sets an item in cache with custom TTL
func (c *CacheService[T]) SetTTL(ctx context.Context, key string, item *T, ttl time.Duration) error {
	data, err := json.Marshal(item)
	if err != nil {
		return fmt.Errorf("failed to marshal item: %w", err)
	}

	if err := c.client.Set(ctx, key, data, ttl).Err(); err != nil {
		return fmt.Errorf("failed to cache item: %w", err)
	}

	return nil
}

// InvalidateByPattern deletes keys matching the pattern
func (c *CacheService[T]) InvalidateByPattern(ctx context.Context, pattern string) error {
	const batchSize = 100

	var (
		keys     []string
		firstErr error
		cursor   uint64
	)

	for {
		var err error

		keys, cursor, err = c.client.Scan(ctx, cursor, pattern, batchSize).Result()
		if err != nil {
			return fmt.Errorf("failed to scan keys: %w", err)
		}

		if len(keys) > 0 {
			if err := c.client.Unlink(ctx, keys...).Err(); err != nil && firstErr == nil {
				firstErr = fmt.Errorf("failed to unlink keys: %w", err)
			}
		}

		if cursor == 0 {
			break
		}
	}

	return firstErr
}

// InvalidateAll deletes all keys for this cache service (all with the keyPrefix)
func (c *CacheService[T]) InvalidateAll(ctx context.Context) error {
	return c.InvalidateByPattern(ctx, "*")
}

// SetNX sets a key only if it doesn't exist (atomic operation)
func (c *CacheService[T]) SetNX(ctx context.Context, key string, value interface{}, ttl time.Duration) (bool, error) {
	result, err := c.client.SetNX(ctx, key, value, ttl).Result()
	if err != nil {
		return false, fmt.Errorf("failed to set key with SetNX: %w", err)
	}

	return result, nil
}
