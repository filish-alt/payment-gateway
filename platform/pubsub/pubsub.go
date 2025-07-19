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
	processedKeyTTL time.Duration
}

func NewPubSub(client *goredislib.Client, logger logit.Logger,
	serverID uuid.UUID, subscribers []string,
	rs *redsync.Redsync) platform.PubSub {
	ps := &pubsub{
		client:          client,
		logger:          logger,
		serverID:        serverID,
		subscribers:     subscribers,
		responseHandler: make(map[string]dto.ResponseHandler),
		done:            make(chan struct{}),
		redSync:         rs,
		processedKeyTTL: 30 * time.Second,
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

// handleMessage is the main entry point for processing messages from subscribed channels.
func (p *pubsub) handleMessage(msg *goredislib.Message) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Separate logic for channels that need distributed locking.
	isLockingChannel := msg.Channel == string(constant.PubSubRedisKeyExpired) ||
		msg.Channel == string(constant.PubSubCallbackNotify)
	if !isLockingChannel {
		p.handleGenericMessage(ctx, msg)
		return
	}

	// Handle messages that require locking.
	p.handleLockedMessage(ctx, msg)
}

// handleLockedMessage processes messages that require a distributed lock before handling.
// This includes key expiration events and callback notifications.
func (p *pubsub) handleLockedMessage(ctx context.Context, msg *goredislib.Message) {
	expiredKey := msg.Payload
	lockKey := fmt.Sprintf("lock:%s", expiredKey)
	processedKey := fmt.Sprintf("processed:%s", expiredKey)

	mutex := p.redSync.NewMutex(lockKey,
		redsync.WithExpiry(p.processedKeyTTL),
		redsync.WithTries(3),
		redsync.WithRetryDelay(100*time.Millisecond),
	)

	if err := mutex.LockContext(ctx); err != nil {
		p.logger.Info(ctx, "lock already acquired by another server, skipping",
			zap.String("key", expiredKey),
			zap.String("channel", msg.Channel),
		)

		return
	}

	defer func() {
		if ok, err := mutex.UnlockContext(ctx); !ok || err != nil {
			p.logger.Error(ctx, "failed to release lock",
				zap.String("key", lockKey), zap.Error(err))
		}
	}()

	// Double-check if already processed after getting lock.
	alreadyProcessed, err := p.client.Exists(ctx, processedKey).Result()
	if err != nil {
		p.logger.Error(ctx, "failed to double-check if key is already processed",
			zap.String("key", expiredKey),
			zap.Error(err))

		return
	}

	if alreadyProcessed == 1 {
		p.logger.Info(ctx, "key already processed by another server after lock acquisition, skipping",
			zap.String("key", expiredKey))
		return
	}

	// Mark the key as processed with TTL.
	if err := p.client.Set(ctx, processedKey, p.serverID.String(), p.processedKeyTTL).Err(); err != nil {
		p.logger.Error(ctx, "failed to mark key as processed",
			zap.String("key", expiredKey),
			zap.Error(err))
		// Continue processing even if we can't mark it.
	}

	p.logger.Info(ctx, "processing key expiration",
		zap.String("key", msg.Payload),
		zap.String("channel", msg.Channel),
	)

	// After locking and marking, route the event based on the channel.
	if msg.Channel == string(constant.PubSubRedisKeyExpired) {
		p.processExpiredKeyEvent(ctx, msg)
	} else {
		// For PubSubCallbackNotify, and potentially others in the future.
		p.handleGenericMessage(ctx, msg)
	}
}

// processExpiredKeyEvent handles the logic for a key expiration event after a lock has been acquired.
func (p *pubsub) processExpiredKeyEvent(ctx context.Context, msg *goredislib.Message) {
	eventPtr, err := extractEventTypeAndData(msg.Payload)
	if err != nil {
		err = errors.ErrRedisPubSubBadPayload.Wrap(err, "failed to build an event from expired redis key")
		p.logger.Warn(ctx, "failed to build an event from expired redis key",
			zap.Error(err), zap.String("key", msg.Payload))

		return
	}

	if eventPtr.Type == "ephemeral" {
		p.logger.Debug(ctx, "bypassing ephemeral key expiration",
			zap.String("key", msg.Payload))
		return
	}

	// Run event routing in a separate goroutine to avoid deadlocks.
	go p.RouteEvent(context.Background(), *eventPtr)
}

// handleGenericMessage unmarshals and routes a standard pub/sub message.
func (p *pubsub) handleGenericMessage(ctx context.Context, msg *goredislib.Message) {
	var event dto.PubSubEvent
	if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
		err = errors.ErrRedisPubSubBadPayload.Wrap(err, "failed to unmarshal message")
		p.logger.Error(ctx, "unmarshal error",
			zap.Error(err),
			zap.String("channel", msg.Channel),
		)

		return
	}

	// Run event routing in a separate goroutine to avoid deadlocks.
	go p.RouteEvent(context.Background(), event)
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
