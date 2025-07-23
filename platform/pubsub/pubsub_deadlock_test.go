package pubsub

// import (
// 	"context"
// 	"fmt"
// 	"paymentgateway/internal/constant"
// 	"sync"
// 	"testing"
// 	"time"

// 	"dev.azure.com/2f-capital/go-packages/logit.git"
// 	"github.com/go-redsync/redsync/v4"
// 	"github.com/go-redsync/redsync/v4/redis/goredis/v9"
// 	"github.com/google/uuid"
// 	goredislib "github.com/redis/go-redis/v9"
// 	"github.com/stretchr/testify/assert"
// 	"github.com/stretchr/testify/require"
// 	"go.uber.org/zap"
// )

// // TestDeadlockPrevention tests that the double-check pattern after lock acquisition prevents deadlocks
// func TestDeadlockPrevention(t *testing.T) {
// 	// Setup Redis client
// 	client := goredislib.NewClient(&goredislib.Options{
// 		Addr:     "localhost:6379",
// 		Password: "", // no password
// 		DB:       0,  // default DB
// 	})

// 	pool := goredis.NewPool(client)
// 	rs := redsync.New(pool)

// 	// Test Redis connection
// 	ctx := context.Background()
// 	_, err := client.Ping(ctx).Result()
// 	require.NoError(t, err, "Redis connection failed - make sure Redis is running")

// 	// Clean up any existing locks/keys
// 	defer client.FlushDB(ctx)

// 	// Create a mock logger
// 	logger := logit.New(zap.NewNop(), logit.Options{})

// 	// Create 10 pubsub instances to simulate high concurrency
// 	numServers := 10
// 	var pubsubInstances []*pubsub
// 	subscribers := []string{string(constant.PubSubRedisKeyExpired)}

// 	for i := 0; i < numServers; i++ {
// 		serverID := uuid.New()
// 		ps := NewPubSub(client, logger, serverID, subscribers, rs).(*pubsub)
// 		pubsubInstances = append(pubsubInstances, ps)
// 	}

// 	// Track which servers processed messages
// 	var processedMessages []string
// 	var mu sync.Mutex

// 	// Mock handler that records processing
// 	for i, ps := range pubsubInstances {
// 		serverIndex := i
// 		ps.RegisterHandler(func(ctx context.Context, data []byte) {
// 			mu.Lock()
// 			defer mu.Unlock()
// 			processedMessages = append(processedMessages, fmt.Sprintf("server-%d", serverIndex))

// 			// Simulate some processing time to increase race condition chances
// 			time.Sleep(10 * time.Millisecond)
// 		}, "test_event")
// 	}

// 	// Give time for subscriptions to be established
// 	time.Sleep(200 * time.Millisecond)

// 	// Create a single expired key that all servers will try to process
// 	expiredKey := "test_event:stress_test_data"

// 	// Use WaitGroup to synchronize all server attempts
// 	var wg sync.WaitGroup
// 	wg.Add(numServers)

// 	// Simulate all servers receiving the same key expiration simultaneously
// 	for i, ps := range pubsubInstances {
// 		go func(index int, pubsubInstance *pubsub) {
// 			defer wg.Done()

// 			msg := &goredislib.Message{
// 				Channel: string(constant.PubSubRedisKeyExpired),
// 				Payload: expiredKey,
// 			}

// 			pubsubInstance.handleMessage(msg)
// 		}(i, ps)
// 	}

// 	// Wait for all attempts to complete
// 	wg.Wait()

// 	// Give additional time for async processing
// 	time.Sleep(500 * time.Millisecond)

// 	// Verify that only one server processed the message
// 	mu.Lock()
// 	defer mu.Unlock()

// 	assert.Equal(t, 1, len(processedMessages),
// 		"Expected exactly one server to process the message, but got %d: %v",
// 		len(processedMessages), processedMessages)

// 	if len(processedMessages) == 1 {
// 		t.Logf("SUCCESS: Only %s processed the message under high concurrency", processedMessages[0])
// 	}

// 	// Verify no locks remain (deadlock prevention)
// 	lockPattern := "lock:*"
// 	lockKeys, err := client.Keys(ctx, lockPattern).Result()
// 	require.NoError(t, err)
// 	assert.Empty(t, lockKeys, "No locks should remain after processing")

// 	// Verify processed key exists and has proper TTL
// 	processedPattern := "processed:*"
// 	processedKeys, err := client.Keys(ctx, processedPattern).Result()
// 	require.NoError(t, err)
// 	assert.Equal(t, 1, len(processedKeys), "Exactly one processed key should exist")

// 	if len(processedKeys) == 1 {
// 		ttl, err := client.TTL(ctx, processedKeys[0]).Result()
// 		require.NoError(t, err)
// 		assert.Greater(t, ttl, time.Duration(0), "Processed key should have TTL set")
// 		t.Logf("Processed key TTL: %v", ttl)
// 	}

// 	// Cleanup
// 	for _, ps := range pubsubInstances {
// 		ps.Shutdown()
// 	}
// }

// // TestRapidFireMessages tests handling of many messages in rapid succession
// func TestRapidFireMessages(t *testing.T) {
// 	client := goredislib.NewClient(&goredislib.Options{
// 		Addr: "localhost:6379",
// 		DB:   0,
// 	})

// 	pool := goredis.NewPool(client)
// 	rs := redsync.New(pool)

// 	ctx := context.Background()
// 	_, err := client.Ping(ctx).Result()
// 	require.NoError(t, err)

// 	defer client.FlushDB(ctx)

// 	logger := logit.New(zap.NewNop(), logit.Options{})
// 	subscribers := []string{string(constant.PubSubRedisKeyExpired)}

// 	// Create 3 pubsub instances
// 	pubsub1 := NewPubSub(client, logger, uuid.New(), subscribers, rs).(*pubsub)
// 	pubsub2 := NewPubSub(client, logger, uuid.New(), subscribers, rs).(*pubsub)
// 	pubsub3 := NewPubSub(client, logger, uuid.New(), subscribers, rs).(*pubsub)

// 	var processedCount int
// 	var mu sync.Mutex

// 	// Register handlers
// 	for _, ps := range []*pubsub{pubsub1, pubsub2, pubsub3} {
// 		ps.RegisterHandler(func(ctx context.Context, data []byte) {
// 			mu.Lock()
// 			processedCount++
// 			mu.Unlock()
// 		}, "rapid_test")
// 	}

// 	time.Sleep(100 * time.Millisecond)

// 	// Send 50 different messages rapidly
// 	numMessages := 50
// 	var wg sync.WaitGroup

// 	for i := 0; i < numMessages; i++ {
// 		wg.Add(3) // All 3 servers will try to process each message

// 		expiredKey := fmt.Sprintf("rapid_test:message_%d", i)

// 		// Each server attempts to process the message
// 		for _, ps := range []*pubsub{pubsub1, pubsub2, pubsub3} {
// 			go func(pubsubInstance *pubsub, key string) {
// 				defer wg.Done()

// 				msg := &goredislib.Message{
// 					Channel: string(constant.PubSubRedisKeyExpired),
// 					Payload: key,
// 				}

// 				pubsubInstance.handleMessage(msg)
// 			}(ps, expiredKey)
// 		}
// 	}

// 	wg.Wait()
// 	time.Sleep(200 * time.Millisecond)

// 	// Each message should be processed exactly once
// 	mu.Lock()
// 	finalCount := processedCount
// 	mu.Unlock()

// 	assert.Equal(t, numMessages, finalCount,
// 		"Expected %d messages to be processed, but got %d", numMessages, finalCount)

// 	t.Logf("Successfully processed %d messages with no duplicates or deadlocks", finalCount)

// 	// Cleanup
// 	pubsub1.Shutdown()
// 	pubsub2.Shutdown()
// 	pubsub3.Shutdown()
// }
