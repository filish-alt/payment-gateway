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
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type pubsub struct {
	client          *redis.Client
	logger          logit.Logger
	serverID        uuid.UUID
	mu              sync.RWMutex
	subscribers     []string
	responseHandler map[string]dto.ResponseHandler
	wg              sync.WaitGroup
	done            chan struct{}
}

func NewPubSub(client *redis.Client, logger logit.Logger,
	serverID uuid.UUID, subscribers []string) platform.PubSub {
	ps := &pubsub{
		client:          client,
		logger:          logger,
		serverID:        serverID,
		subscribers:     subscribers,
		responseHandler: make(map[string]dto.ResponseHandler),
		done:            make(chan struct{}),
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

func (p *pubsub) handleMessage(msg *redis.Message) {
	// Create fresh context with timeout for each message
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if msg.Channel == string(constant.PubSubRedisKeyExpired) || msg.Channel == string(constant.PubSubCallbackNotify) {
		// Handle key expiration with distributed lock
		expiredKey := msg.Payload
		lockKey := fmt.Sprintf("lock:%s", expiredKey)

		// Attempt to acquire a distributed lock
		acquired, err := p.client.SetNX(ctx, lockKey, p.serverID.String(), 30*time.Second).Result()
		if err != nil {
			p.logger.Error(ctx, "failed to acquire lock",
				zap.Error(err),
				zap.String("key", expiredKey),
				zap.String("channel", msg.Channel),
			)

			return
		}

		if !acquired {
			p.logger.Info(ctx, "lock already acquired by another server, skipping",
				zap.String("key", expiredKey),
				zap.String("channel", msg.Channel),
			)

			return
		}

		// Lock acquired, ensure it’s released after processing
		defer func() {
			if err := p.client.Del(ctx, lockKey).Err(); err != nil {
				p.logger.Error(ctx, "failed to release lock",
					zap.Error(err), zap.String("key", lockKey),
				)
			}
		}()
		p.logger.Info(ctx, "processing key expiration",
			zap.String("key", msg.Payload),
			zap.String("channel", msg.Channel),
		)
	}

	if msg.Channel == string(constant.PubSubRedisKeyExpired) {
		// Create event for key expiration
		eventPtr, err := extractEventTypeAndData(msg.Payload)
		if err != nil {
			err = errors.ErrRedisPubSubBadPayload.Wrap(err, "failed to build an event from expired redis key")
			p.logger.Warn(ctx, "failed to build an event from expired redis key",
				zap.Error(err), zap.String("key", msg.Payload))

			return
		}
		// Skip if this is ephemeral
		if eventPtr.Type == "ephemeral" {
			p.logger.Debug(ctx, "bypassing ephemeral key expiration",
				zap.String("key", msg.Payload))
			return
		}

		p.RouteEvent(ctx, *eventPtr)
	} else {
		// Handle non-expiration messages (unchanged)
		var event dto.PubSubEvent
		if err := json.Unmarshal([]byte(msg.Payload), &event); err != nil {
			err = errors.ErrRedisPubSubBadPayload.Wrap(err, "failed to unmarshal message")
			p.logger.Error(ctx, "unmarshal error",
				zap.Error(err),
				zap.String("channel", msg.Channel),
			)

			return
		}

		p.RouteEvent(ctx, event)
	}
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
