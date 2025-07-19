package pubsub

// import (
// 	"context"
// 	"fmt"
// 	"paymentgateway/internal/constant"
// 	"paymentgateway/internal/constant/model/dto"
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

// // TestDistributedLockingMultipleServers tests that when multiple servers try to process the same
// // expired key message, only one server actually processes it due to the distributed lock
// func TestDistributedLockingMultipleServers(t *testing.T) {
// 	// Setup Redis client (adjust connection details as needed)
// 	client := goredislib.NewClient(&goredislib.Options{
// 		Addr:     "localhost:6379",
// 		Password: "", // no password
// 		DB:       0,  // default DB
// 	})
// 	// ⭐️ Redsync setup from your existing Redis client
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

// 	// Create 3 different server instances with different IDs
// 	serverID1 := uuid.New()
// 	serverID2 := uuid.New()
// 	serverID3 := uuid.New()

// 	subscribers := []string{string(constant.PubSubRedisKeyExpired)}

// 	// Track which servers processed messages
// 	var processedBy []uuid.UUID

// 	var mu sync.Mutex

// 	// Mock handler that records which server processed the message
// 	mockHandler := func(serverID uuid.UUID) dto.ResponseHandler {
// 		return func(ctx context.Context, data []byte) {
// 			mu.Lock()
// 			defer mu.Unlock()

// 			processedBy = append(processedBy, serverID)

// 			// Simulate some processing time
// 			time.Sleep(100 * time.Millisecond)
// 		}
// 	}

// 	// Create 3 pubsub instances (representing 3 servers)
// 	pubsub1 := NewPubSub(client, logger, serverID1, subscribers, rs)
// 	pubsub2 := NewPubSub(client, logger, serverID2, subscribers, rs)
// 	pubsub3 := NewPubSub(client, logger, serverID3, subscribers, rs)

// 	// Register handlers for each server that will track processing
// 	eventType := "test_event"
// 	pubsub1.RegisterHandler(mockHandler(serverID1), eventType)
// 	pubsub2.RegisterHandler(mockHandler(serverID2), eventType)
// 	pubsub3.RegisterHandler(mockHandler(serverID3), eventType)

// 	// Give time for subscriptions to be established
// 	time.Sleep(100 * time.Millisecond)

// 	// Create a test key that would represent an expired Redis key
// 	// Format: eventType:eventData (based on extractEventTypeAndData function)
// 	expiredKey := fmt.Sprintf("%s:test_data", eventType)

// 	// Use WaitGroup to synchronize the test
// 	var wg sync.WaitGroup

// 	wg.Add(3)

// 	// Simulate all 3 servers receiving the same key expiration message simultaneously
// 	go func() {
// 		defer wg.Done()

// 		msg := &goredislib.Message{
// 			Channel: string(constant.PubSubRedisKeyExpired),
// 			Payload: expiredKey,
// 		}

// 		pubsub1, ok := pubsub1.(*pubsub)
// 		if !ok {
// 			t.Errorf("failed to cast pubsub1 to *pubsub")
// 			return
// 		}

// 		pubsub1.handleMessage(msg)
// 	}()

// 	go func() {
// 		defer wg.Done()

// 		msg := &goredislib.Message{
// 			Channel: string(constant.PubSubRedisKeyExpired),
// 			Payload: expiredKey,
// 		}

// 		pubsub2, ok := pubsub2.(*pubsub)
// 		if !ok {
// 			t.Errorf("failed to cast pubsub2 to *pubsub")
// 			return
// 		}

// 		pubsub2.handleMessage(msg)
// 	}()

// 	go func() {
// 		defer wg.Done()

// 		msg := &goredislib.Message{
// 			Channel: string(constant.PubSubRedisKeyExpired),
// 			Payload: expiredKey,
// 		}

// 		pubsub3, ok := pubsub3.(*pubsub)
// 		if !ok {
// 			t.Errorf("failed to cast pubsub3 to *pubsub")
// 			return
// 		}

// 		pubsub3.handleMessage(msg)
// 	}()

// 	// Wait for all goroutines to complete
// 	wg.Wait()

// 	// Give a bit more time for async processing
// 	time.Sleep(200 * time.Millisecond)

// 	// Verify that only one server processed the message
// 	mu.Lock()
// 	defer mu.Unlock()

// 	assert.Equal(t, 1, len(processedBy),
// 		"Expected exactly one server to process the message, but got %d", len(processedBy))

// 	if len(processedBy) == 1 {
// 		t.Logf("Success: Only server %s processed the message", processedBy[0])
// 	} else {
// 		t.Logf("Failure: Servers that processed the message: %v", processedBy)
// 	}

// 	// Verify the lock was created and cleaned up
// 	lockKey := fmt.Sprintf("lock:%s", expiredKey)
// 	lockExists, err := client.Exists(ctx, lockKey).Result()
// 	require.NoError(t, err)
// 	assert.Equal(t, int64(0), lockExists, "Lock should be cleaned up after processing")

// 	// Cleanup
// 	pubsub1.Shutdown()
// 	pubsub2.Shutdown()
// 	pubsub3.Shutdown()
// }

// // TestDistributedLockingSequentialProcessing tests that when messages arrive sequentially,
// // each one gets processed by potentially different servers
// func TestDistributedLockingSequentialProcessing(t *testing.T) {
// 	// Setup Redis client
// 	client := goredislib.NewClient(&goredislib.Options{
// 		Addr:     "localhost:6379",
// 		Password: "", // no password
// 		DB:       0,  // default DB
// 	})
// 	// ⭐️ Redsync setup from your existing Redis client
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

// 	// Create 2 different server instances
// 	serverID1 := uuid.New()
// 	serverID2 := uuid.New()

// 	subscribers := []string{string(constant.PubSubRedisKeyExpired)}

// 	// Track which servers processed messages
// 	var processedMessages []struct {
// 		serverID uuid.UUID
// 		message  string
// 	}

// 	var mu sync.Mutex

// 	// Mock handler that records which server processed which message
// 	mockHandler := func(serverID uuid.UUID) dto.ResponseHandler {
// 		return func(ctx context.Context, data []byte) {
// 			mu.Lock()
// 			defer mu.Unlock()

// 			processedMessages = append(processedMessages, struct {
// 				serverID uuid.UUID
// 				message  string
// 			}{
// 				serverID: serverID,
// 				message:  string(data),
// 			})
// 		}
// 	}

// 	// Create 2 pubsub instances
// 	pubsub1 := NewPubSub(client, logger, serverID1, subscribers, rs)
// 	pubsub2 := NewPubSub(client, logger, serverID2, subscribers, rs)

// 	// Register handlers
// 	eventType := "test_event"
// 	pubsub1.RegisterHandler(mockHandler(serverID1), eventType)
// 	pubsub2.RegisterHandler(mockHandler(serverID2), eventType)

// 	// Give time for subscriptions to be established
// 	time.Sleep(100 * time.Millisecond)

// 	// Process multiple messages sequentially
// 	for i := 0; i < 3; i++ {
// 		expiredKey := fmt.Sprintf("%s:test_data_%d", eventType, i)

// 		// Process message with server 1
// 		msg := &goredislib.Message{
// 			Channel: string(constant.PubSubRedisKeyExpired),
// 			Payload: expiredKey,
// 		}

// 		pubsub1, ok := pubsub1.(*pubsub)
// 		if !ok {
// 			t.Errorf("failed to cast pubsub1 to *pubsub")
// 			return
// 		}

// 		pubsub1.handleMessage(msg)

// 		// Small delay to ensure sequential processing
// 		time.Sleep(50 * time.Millisecond)
// 	}

// 	// Give time for processing
// 	time.Sleep(200 * time.Millisecond)

// 	// Verify that all messages were processed
// 	mu.Lock()
// 	defer mu.Unlock()

// 	assert.Equal(t, 3, len(processedMessages), "Expected 3 messages to be processed")

// 	for i, processed := range processedMessages {
// 		expectedData := fmt.Sprintf("test_data_%d", i)
// 		assert.Equal(t, expectedData, processed.message, "Message %d should contain correct data", i)
// 		t.Logf("Message %d processed by server %s: %s", i, processed.serverID, processed.message)
// 	}

// 	// Cleanup
// 	pubsub1.Shutdown()
// 	pubsub2.Shutdown()
// }

// // TestDistributedLockingWithNonExpiredMessages tests that regular pub/sub messages
// // (not key expiration) don't use the locking mechanism
// func TestDistributedLockingWithNonExpiredMessages(t *testing.T) {
// 	// Setup Redis client
// 	client := goredislib.NewClient(&goredislib.Options{
// 		Addr:     "localhost:6379",
// 		Password: "", // no password
// 		DB:       0,  // default DB
// 	})
// 	// ⭐️ Redsync setup from your existing Redis client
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

// 	// Create 2 different server instances
// 	serverID1 := uuid.New()
// 	serverID2 := uuid.New()

// 	subscribers := []string{"test_channel"}

// 	// Track which servers processed messages
// 	var processedBy []uuid.UUID

// 	var mu sync.Mutex

// 	// Mock handler that records which server processed the message
// 	mockHandler := func(serverID uuid.UUID) dto.ResponseHandler {
// 		return func(ctx context.Context, data []byte) {
// 			mu.Lock()
// 			defer mu.Unlock()

// 			processedBy = append(processedBy, serverID)
// 		}
// 	}

// 	// Create 2 pubsub instances
// 	pubsub1 := NewPubSub(client, logger, serverID1, subscribers, rs)
// 	pubsub2 := NewPubSub(client, logger, serverID2, subscribers, rs)

// 	// Register handlers
// 	eventType := "test_event"
// 	pubsub1.RegisterHandler(mockHandler(serverID1), eventType)
// 	pubsub2.RegisterHandler(mockHandler(serverID2), eventType)

// 	// Give time for subscriptions to be established
// 	time.Sleep(100 * time.Millisecond)

// 	// Use WaitGroup to synchronize the test
// 	var wg sync.WaitGroup

// 	wg.Add(2)

// 	// Simulate both servers receiving the same regular message
// 	go func() {
// 		defer wg.Done()

// 		msg := &goredislib.Message{
// 			Channel: "test_channel",
// 			Payload: `{"type":"test_event","data":"dGVzdF9kYXRh"}`, // base64 encoded "test_data"
// 		}

// 		pubsub1, ok := pubsub1.(*pubsub)
// 		if !ok {
// 			t.Errorf("failed to cast pubsub1 to *pubsub")
// 			return
// 		}

// 		pubsub1.handleMessage(msg)
// 	}()

// 	go func() {
// 		defer wg.Done()

// 		msg := &goredislib.Message{
// 			Channel: "test_channel",
// 			Payload: `{"type":"test_event","data":"dGVzdF9kYXRh"}`, // base64 encoded "test_data"
// 		}

// 		pubsub2, ok := pubsub2.(*pubsub)
// 		if !ok {
// 			t.Errorf("failed to cast pubsub2 to *pubsub")
// 			return
// 		}

// 		pubsub2.handleMessage(msg)
// 	}()

// 	// Wait for all goroutines to complete
// 	wg.Wait()

// 	// Give a bit more time for async processing
// 	time.Sleep(200 * time.Millisecond)

// 	// Verify that BOTH servers processed the message (no locking for regular messages)
// 	mu.Lock()
// 	defer mu.Unlock()

// 	assert.Equal(t, 2, len(processedBy),
// 		"Expected both servers to process regular pub/sub messages, but got %d", len(processedBy))

// 	t.Logf("Success: Both servers processed the regular message: %v", processedBy)

// 	// Cleanup
// 	pubsub1.Shutdown()
// 	pubsub2.Shutdown()
// }
//
