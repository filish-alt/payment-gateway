package pubsub

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"sync"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/go-redsync/redsync/v4"
	"github.com/go-redsync/redsync/v4/redis/goredis/v9"
	"github.com/google/uuid"
	goredislib "github.com/redis/go-redis/v9"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func TestProcessedKeyTTLConfiguration(t *testing.T) {
	// Setup Redis client
	client := goredislib.NewClient(&goredislib.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	// Redsync setup
	pool := goredis.NewPool(client)
	rs := redsync.New(pool)

	// Test Redis connection
	ctx := context.Background()
	_, err := client.Ping(ctx).Result()
	require.NoError(t, err, "Redis connection failed - make sure Redis is running")

	// Clean up any existing locks/keys
	defer client.FlushDB(ctx)

	// Create a mock logger
	logger := logit.New(zap.NewNop(), logit.Options{})

	serverID := uuid.New()
	subscribers := []string{string(constant.PubSubRedisKeyExpired)}

	t.Run("DefaultTTL", func(t *testing.T) {
		// Test default TTL (1 hour)
		pubsubInstance := NewPubSub(client, logger, serverID, subscribers, rs)

		// Cast to access internal methods
		ps, ok := pubsubInstance.(*pubsub)
		require.True(t, ok, "Failed to cast to internal pubsub type")

		assert.Equal(t, 1*time.Hour, ps.GetProcessedKeyTTL())

		ps.Shutdown()
	})

	t.Run("CustomTTL", func(t *testing.T) {
		// Test custom TTL (5 minutes)
		customTTL := 5 * time.Minute
		pubsubInstance := NewPubSubWithOptions(client, logger, serverID, subscribers, rs, PubSubOptions{
			ProcessedKeyTTL: customTTL,
		})

		// Cast to access internal methods
		ps, ok := pubsubInstance.(*pubsub)
		require.True(t, ok, "Failed to cast to internal pubsub type")

		assert.Equal(t, customTTL, ps.GetProcessedKeyTTL())

		ps.Shutdown()
	})

	t.Run("ProcessedKeyPersistence", func(t *testing.T) {
		// Test that processed keys persist and prevent reprocessing
		customTTL := 30 * time.Second // Short TTL for testing
		pubsubInstance := NewPubSubWithOptions(client, logger, serverID, subscribers, rs, PubSubOptions{
			ProcessedKeyTTL: customTTL,
		})

		ps, ok := pubsubInstance.(*pubsub)
		require.True(t, ok, "Failed to cast to internal pubsub type")

		var processedBy []uuid.UUID

		var mu sync.Mutex

		// Mock handler
		mockHandler := func(serverID uuid.UUID) dto.ResponseHandler {
			return func(ctx context.Context, data []byte) {
				mu.Lock()
				processedBy = append(processedBy, serverID)
				mu.Unlock()
			}
		}

		eventType := "test_event"
		ps.RegisterHandler(mockHandler(serverID), eventType)

		expiredKey := fmt.Sprintf("%s:test_data", eventType)
		msg := &goredislib.Message{
			Channel: string(constant.PubSubRedisKeyExpired),
			Payload: expiredKey,
		}

		// First processing
		ps.handleMessage(msg)
		time.Sleep(100 * time.Millisecond) // Wait for processing

		mu.Lock()
		firstProcessCount := len(processedBy)
		mu.Unlock()

		assert.Equal(t, 1, firstProcessCount, "First processing should succeed")

		// Second processing (should be skipped)
		ps.handleMessage(msg)
		time.Sleep(100 * time.Millisecond) // Wait for processing

		mu.Lock()
		secondProcessCount := len(processedBy)
		mu.Unlock()

		assert.Equal(t, 1, secondProcessCount, "Second processing should be skipped")

		// Verify processed key exists in Redis
		processedKey := fmt.Sprintf("pubsub:processed:%s:%s", expiredKey, ps.serverID.String()[:8])
		exists, err := client.Exists(ctx, processedKey).Result()
		require.NoError(t, err)
		assert.Equal(t, int64(1), exists, "Processed key should exist in Redis")

		// Verify TTL is set correctly
		ttl, err := client.TTL(ctx, processedKey).Result()
		require.NoError(t, err)
		assert.True(t, ttl > 0 && ttl <= customTTL, "TTL should be set and within expected range")

		ps.Shutdown()
	})

	t.Run("ProcessedKeyCleanup", func(t *testing.T) {
		// Test manual cleanup functionality
		pubsubInstance := NewPubSubWithOptions(client, logger, serverID, subscribers, rs, PubSubOptions{
			ProcessedKeyTTL: 1 * time.Hour,
		})

		ps, ok := pubsubInstance.(*pubsub)
		require.True(t, ok, "Failed to cast to internal pubsub type")

		// Create some processed keys manually
		testKeys := []string{
			"pubsub:processed:event1:test_data:12345678",
			"pubsub:processed:event2:test_data:12345678",
			"pubsub:processed:event3:test_data:12345678",
		}

		for _, key := range testKeys {
			err := client.Set(ctx, key, "test_value", time.Hour).Err()
			require.NoError(t, err)
		}

		// Verify keys exist
		pattern := ps.GetProcessedKeysPattern()
		keys, err := client.Keys(ctx, pattern).Result()
		require.NoError(t, err)
		assert.GreaterOrEqual(t, len(keys), len(testKeys), "Test keys should exist")

		// Test cleanup
		err = ps.CleanupProcessedKeys(ctx)
		require.NoError(t, err)

		// Verify keys are removed
		keys, err = client.Keys(ctx, pattern).Result()
		require.NoError(t, err)
		assert.Equal(t, 0, len(keys), "All processed keys should be cleaned up")

		ps.Shutdown()
	})
}

func TestProcessedKeyNamingConvention(t *testing.T) {
	// Setup Redis client
	client := goredislib.NewClient(&goredislib.Options{
		Addr:     "localhost:6379",
		Password: "",
		DB:       0,
	})

	// Test Redis connection
	ctx := context.Background()
	_, err := client.Ping(ctx).Result()
	require.NoError(t, err, "Redis connection failed - make sure Redis is running")

	// Clean up
	defer client.FlushDB(ctx)

	// Verify the key naming prevents conflicts with other systems
	pool := goredis.NewPool(client)
	rs := redsync.New(pool)
	logger := logit.New(zap.NewNop(), logit.Options{})

	serverID := uuid.New()
	subscribers := []string{string(constant.PubSubRedisKeyExpired)}

	pubsubInstance := NewPubSub(client, logger, serverID, subscribers, rs)
	ps, ok := pubsubInstance.(*pubsub)
	require.True(t, ok)

	// Test pattern
	pattern := ps.GetProcessedKeysPattern()
	assert.Equal(t, "pubsub:processed:*", pattern, "Pattern should be properly namespaced")

	// Test actual key format by processing a message
	var processedBy []uuid.UUID

	var mu sync.Mutex

	mockHandler := func(serverID uuid.UUID) dto.ResponseHandler {
		return func(ctx context.Context, data []byte) {
			mu.Lock()
			processedBy = append(processedBy, serverID)
			mu.Unlock()
		}
	}

	eventType := "test_event"
	ps.RegisterHandler(mockHandler(serverID), eventType)

	expiredKey := fmt.Sprintf("%s:test_data", eventType)
	msg := &goredislib.Message{
		Channel: string(constant.PubSubRedisKeyExpired),
		Payload: expiredKey,
	}

	ps.handleMessage(msg)
	time.Sleep(100 * time.Millisecond)

	// Check the actual key format created
	keys, err := client.Keys(ctx, pattern).Result()
	require.NoError(t, err)
	require.Len(t, keys, 1, "Should have exactly one processed key")

	expectedKeyPrefix := fmt.Sprintf("pubsub:processed:%s:", expiredKey)
	assert.True(t, len(keys[0]) > len(expectedKeyPrefix), "Key should be longer than prefix")
	assert.True(t, keys[0][:len(expectedKeyPrefix)] == expectedKeyPrefix,
		"Key should start with proper prefix: got %s, expected prefix %s", keys[0], expectedKeyPrefix)

	// Verify server ID is included in the key (last 8 characters)
	expectedSuffix := serverID.String()[:8]
	assert.True(t, keys[0][len(keys[0])-8:] == expectedSuffix,
		"Key should end with server ID prefix: got %s, expected %s", keys[0][len(keys[0])-8:], expectedSuffix)

	ps.Shutdown()
}
