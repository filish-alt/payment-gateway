package pubsub

import (
	"context"
	"encoding/json"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	"strings"
	"sync"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/go-redsync/redsync/v4"
	"github.com/google/uuid"
	goredislib "github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type pubsub struct {
	client          *goredislib.Client
	logger          logit.Logger
	serverID        uuid.UUID
	mu              sync.RWMutex
	subscribers     []string
	responseHandler map[string]dto.ResponseHandler
	wg              sync.WaitGroup
	done            chan struct{}
	redSync         *redsync.Redsync
	// Configurable TTL for processed keys cleanup
	processedKeyTTL time.Duration
}

func NewPubSub(client *goredislib.Client, logger logit.Logger,
	serverID uuid.UUID, subscribers []string,
	rs *redsync.Redsync) platform.PubSub {
	return NewPubSubWithOptions(client, logger, serverID, subscribers, rs,
		PubSubOptions{})
}

// PubSubOptions allows customization of PubSub behavior
type PubSubOptions struct {
	// ProcessedKeyTTL sets how long processed keys are kept in Redis to prevent reprocessing
	// Default: 1 hour. Set to 0 to use default.
	ProcessedKeyTTL time.Duration
}

// NewPubSubWithOptions creates a new PubSub instance with custom options
func NewPubSubWithOptions(client *goredislib.Client, logger logit.Logger,
	serverID uuid.UUID, subscribers []string,
	rs *redsync.Redsync, options PubSubOptions) platform.PubSub {
	// Set default TTL if not specified
	processedKeyTTL := options.ProcessedKeyTTL
	if processedKeyTTL == 0 {
		processedKeyTTL = 10 * time.Minute // Default: 1 hour
	}

	ps := &pubsub{
		client:          client,
		logger:          logger,
		serverID:        serverID,
		subscribers:     subscribers,
		responseHandler: make(map[string]dto.ResponseHandler),
		done:            make(chan struct{}),
		redSync:         rs,
		processedKeyTTL: processedKeyTTL,
	}

	ps.startPubSub()

	return ps
}

func (p *pubsub) RouteEvent(ctx context.Context, msg dto.PubSubEvent) {
	p.mu.RLock()
	defer p.mu.RUnlock()

	if handler, ok := p.responseHandler[msg.Type]; ok {
		handler(ctx, msg.Data)
	} else {
		err := errors.ErrRedisPubSubNoHandler.Wrap(
			fmt.Errorf("handler not found for event type: %s", msg.Type),
			"unroutable event",
		)
		p.logger.Error(ctx, "unable to route event",
			zap.Error(err),
			zap.String("event_type", msg.Type),
		)
	}
}

func (p *pubsub) SendMessage(ctx context.Context, eventMessage dto.PubSubEvent) (int64, error) {
	message, err := json.Marshal(eventMessage)
	if err != nil {
		err = errors.ErrRedisPubSubMarshalFailed.Wrap(err, "failed to marshal event message")
		p.logger.Error(ctx, "marshal error",
			zap.Error(err),
			zap.Any("event", eventMessage),
		)

		return 0, err
	}

	count, err := p.client.Publish(ctx, eventMessage.Type, message).Result()
	if err != nil {
		err = errors.ErrRedisPubSubPublishFailed.Wrap(err, "failed to publish message")
		p.logger.Error(ctx, "publish error",
			zap.Error(err),
			zap.String("channel", eventMessage.Type),
		)

		return 0, err
	}

	return count, nil
}

func (p *pubsub) startPubSub() {
	p.wg.Add(len(p.subscribers))

	for _, channel := range p.subscribers {
		go func(ch string) {
			defer p.wg.Done()

			sub := p.client.Subscribe(context.Background(), ch)
			defer sub.Close()

			msgChan := sub.Channel()

			for {
				select {
				case msg := <-msgChan:
					p.handleMessage(msg)
				case <-p.done:
					return
				}
			}
		}(channel)
	}
}

func (p *pubsub) handleMessage(msg *goredislib.Message) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Route based on channel type
	switch msg.Channel {
	case string(constant.PubSubRedisKeyExpired):
		// Apply distributed locking and process expired key event
		mutex, lockKey := p.applyDistributedLock(ctx, msg)
		if mutex != nil {
			defer p.releaseLock(ctx, mutex, lockKey)
			p.processExpiredKeyEvent(ctx, msg.Payload)
		}
	case string(constant.PubSubCallbackNotify):
		// Apply distributed locking and process callback notification
		mutex, lockKey := p.applyDistributedLock(ctx, msg)
		if mutex != nil {
			defer p.releaseLock(ctx, mutex, lockKey)
			p.processCallbackNotifyEvent(ctx, msg.Payload)
		}
	default:
		// Handle other message types (no locking needed)
		var event dto.PubSubEvent
		if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
			err := errors.ErrRedisPubSubBadPayload.Wrap(err, "failed to unmarshal message")
			p.logger.Error(ctx, "unmarshal error",
				zap.Error(err),
				zap.String("channel", msg.Channel),
			)

			return
		}

		p.RouteEvent(ctx, event)
	}
}

// applyDistributedLock handles the locking logic for expired key messages
// Returns mutex and lockKey if processing should continue, nil values if processing should be skipped
func (p *pubsub) applyDistributedLock(ctx context.Context, msg *goredislib.Message) (*redsync.Mutex, string) {
	expiredKey := msg.Payload
	lockKey := fmt.Sprintf("pubsub:lock:%s", expiredKey)
	processedKey := fmt.Sprintf("pubsub:processed:%s:%s", expiredKey, p.serverID.String()[:8])

	// Quick check if key already processed
	if p.isKeyAlreadyProcessed(ctx, expiredKey, processedKey) {
		return nil, ""
	}

	// Attempt to acquire distributed lock
	mutex := p.createDistributedMutex(lockKey)
	if !p.acquireDistributedLock(ctx, mutex, expiredKey, msg.Channel) {
		return nil, ""
	}

	// Double-check and mark as processed
	if p.doubleCheckAndMarkProcessed(ctx, expiredKey, processedKey,
		msg.Channel, mutex, lockKey) {
		return nil, ""
	}

	// Log processing start
	p.logger.Info(ctx, "processing key with distributed lock",
		zap.String("key", msg.Payload),
		zap.String("channel", msg.Channel),
		zap.String("server_id", p.serverID.String()),
	)

	return mutex, lockKey // Return mutex for later release
}

func (p *pubsub) RegisterHandler(handler dto.ResponseHandler, eventType string) {
	p.mu.Lock()
	defer p.mu.Unlock()

	p.responseHandler[eventType] = handler
}

func (p *pubsub) GetServerID() uuid.UUID {
	return p.serverID
}

func (p *pubsub) Shutdown() {
	close(p.done) // Signal all subscribers to stop
	p.wg.Wait()   // Wait for all goroutines to finish
}

// GetProcessedKeyTTL returns the configured TTL for processed keys
func (p *pubsub) GetProcessedKeyTTL() time.Duration {
	return p.processedKeyTTL
}

// GetProcessedKeysPattern returns the Redis pattern for processed keys managed by this pubsub instance
func (p *pubsub) GetProcessedKeysPattern() string {
	return "pubsub:processed:*"
}

// CleanupProcessedKeys manually removes all processed keys (useful for testing/debugging)
// WARNING: This removes ALL processed keys, potentially allowing reprocessing of recently processed items
func (p *pubsub) CleanupProcessedKeys(ctx context.Context) error {
	pattern := p.GetProcessedKeysPattern()

	keys, err := p.client.Keys(ctx, pattern).Result()
	if err != nil {
		return fmt.Errorf("failed to list processed keys: %w", err)
	}

	if len(keys) == 0 {
		return nil // No keys to clean
	}

	deletedCount, err := p.client.Del(ctx, keys...).Result()
	if err != nil {
		return fmt.Errorf("failed to delete processed keys: %w", err)
	}

	p.logger.Info(ctx, "cleaned up processed keys",
		zap.Int64("deleted_count", deletedCount),
		zap.Int("found_count", len(keys)),
		zap.String("server_id", p.serverID.String()),
	)

	return nil
}

// processExpiredKeyEvent processes the actual expired key event and routes it to handlers
func (p *pubsub) processExpiredKeyEvent(ctx context.Context, expiredKey string) {
	eventPtr, err := extractEventTypeAndData(expiredKey)
	if err != nil {
		err = errors.ErrRedisPubSubBadPayload.Wrap(err, "failed to build an event from expired redis key")
		p.logger.Warn(ctx, "failed to build an event from expired redis key",
			zap.Error(err), zap.String("key", expiredKey))

		return
	}

	if eventPtr.Type == "ephemeral" {
		p.logger.Debug(ctx, "bypassing ephemeral key expiration",
			zap.String("key", expiredKey))
		return
	}

	p.RouteEvent(ctx, *eventPtr)
}

// processCallbackNotifyEvent processes callback notification events and routes them to handlers
func (p *pubsub) processCallbackNotifyEvent(ctx context.Context, payload string) {
	// Try to parse as JSON event (standard PubSubEvent format)
	var event dto.PubSubEvent
	if err := json.Unmarshal([]byte(payload), &event); err != nil {
		// If JSON parsing fails, try to extract event type and data from key format
		eventPtr, extractErr := extractEventTypeAndData(payload)
		if extractErr != nil {
			err = errors.ErrRedisPubSubBadPayload.Wrap(err, "failed to unmarshal callback notification payload")
			p.logger.Error(ctx, "failed to process callback notification",
				zap.Error(err),
				zap.String("payload", payload),
				zap.String("server_id", p.serverID.String()))

			return
		}

		event = *eventPtr
	}

	p.logger.Debug(ctx, "processing callback notification event",
		zap.String("event_type", event.Type),
		zap.String("payload", payload),
		zap.String("server_id", p.serverID.String()),
	)

	p.RouteEvent(ctx, event)
}

// isKeyAlreadyProcessed checks if the key has already been processed
func (p *pubsub) isKeyAlreadyProcessed(ctx context.Context, expiredKey, processedKey string) bool {
	alreadyProcessed, err := p.client.Exists(ctx, processedKey).Result()
	if err != nil {
		p.logger.Error(ctx, "failed to check if key already processed",
			zap.String("key", expiredKey),
			zap.Error(err))
		// Continue processing in case of Redis error
		return false
	}

	if alreadyProcessed > 0 {
		p.logger.Info(ctx, "key already processed by another server, skipping",
			zap.String("key", expiredKey),
			zap.String("server_id", p.serverID.String()),
		)

		return true
	}

	return false
}

// createDistributedMutex creates a new distributed mutex with appropriate configuration
func (p *pubsub) createDistributedMutex(lockKey string) *redsync.Mutex {
	return p.redSync.NewMutex(lockKey,
		redsync.WithExpiry(1*time.Minute), // Longer expiry to prevent other servers from processing
		redsync.WithTries(1),              // Only try once to fail fast
		redsync.WithRetryDelay(50*time.Millisecond),
	)
}

// acquireDistributedLock attempts to acquire the distributed lock
func (p *pubsub) acquireDistributedLock(ctx context.Context, mutex *redsync.Mutex,
	expiredKey, channel string) bool {
	if err := mutex.LockContext(ctx); err != nil {
		p.logger.Info(ctx, "failed to acquire lock, key likely being processed by another server",
			zap.String("key", expiredKey),
			zap.String("channel", channel),
			zap.String("server_id", p.serverID.String()),
			zap.Error(err),
		)

		return false
	}

	return true
}

// doubleCheckAndMarkProcessed performs double-check after lock acquisition and marks key as processed
func (p *pubsub) doubleCheckAndMarkProcessed(ctx context.Context, expiredKey, processedKey,
	channel string, mutex *redsync.Mutex, lockKey string) bool {
	// Double-check if processed after acquiring lock (race condition protection)
	alreadyProcessed, err := p.client.Exists(ctx, processedKey).Result()
	if err != nil {
		p.logger.Error(ctx, "failed to double-check if key already processed",
			zap.String("key", expiredKey),
			zap.Error(err))
	} else if alreadyProcessed > 0 {
		p.logger.Info(ctx, "key was processed by another server while acquiring lock, skipping",
			zap.String("key", expiredKey),
			zap.String("channel", channel),
			zap.String("server_id", p.serverID.String()),
		)

		// Release lock early since we're not processing
		p.releaseLockEarly(ctx, mutex, lockKey)

		return true
	}

	// Mark the key as processed
	p.markKeyAsProcessed(ctx, expiredKey, processedKey)

	return false
}

// markKeyAsProcessed marks the key as processed with TTL
func (p *pubsub) markKeyAsProcessed(ctx context.Context, expiredKey, processedKey string) {
	// Store processing timestamp and server info for debugging
	processedValue := fmt.Sprintf("%s|%d", p.serverID.String(), time.Now().Unix())
	if err := p.client.Set(ctx, processedKey, processedValue, p.processedKeyTTL).Err(); err != nil {
		p.logger.Error(ctx, "failed to mark key as processed",
			zap.String("key", expiredKey),
			zap.Error(err))
		// Continue processing even if we can't mark it
	} else {
		p.logger.Info(ctx, "marked key as processed",
			zap.String("key", expiredKey),
			zap.String("processed_key", processedKey),
			zap.String("server_id", p.serverID.String()),
		)
	}
}

// releaseLockEarly releases the lock early when processing is skipped
func (p *pubsub) releaseLockEarly(ctx context.Context, mutex *redsync.Mutex, lockKey string) {
	if ok, unlockErr := mutex.UnlockContext(ctx); !ok || unlockErr != nil {
		p.logger.Error(ctx, "failed to release lock after finding key already processed",
			zap.String("key", lockKey),
			zap.String("server_id", p.serverID.String()),
			zap.Error(unlockErr))
	}
}

// releaseLock releases the distributed lock after processing completes
func (p *pubsub) releaseLock(ctx context.Context, mutex *redsync.Mutex, lockKey string) {
	if ok, err := mutex.UnlockContext(ctx); !ok || err != nil {
		p.logger.Error(ctx, "failed to release lock after processing",
			zap.String("key", lockKey),
			zap.String("server_id", p.serverID.String()),
			zap.Error(err))
	} else {
		p.logger.Info(ctx, "successfully released lock after processing",
			zap.String("key", lockKey),
			zap.String("server_id", p.serverID.String()),
		)
	}
}

func extractEventTypeAndData(key string) (event *dto.PubSubEvent, err error) {
	value := strings.Split(key, string(constant.SplitterColon))
	if len(value) != 2 {
		err := fmt.Errorf("redis key does not have expected format")
		return nil, err
	}

	return &dto.PubSubEvent{
		Type: value[0],
		Data: []byte(value[1]),
	}, nil
}
