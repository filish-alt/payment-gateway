package pubsub

import (
	"context"
	"encoding/json"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"sync"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type Event struct {
	Type string `json:"type"`
	Data []byte `json:"data"`
}
type responseHandler func(ctx context.Context, response []byte)
type PubSub interface {
	SendMessage(ctx context.Context, eventMessage Event) (int64, error)
	RegisterHandler(handler responseHandler, eventType string)
	GetServerID() uuid.UUID
}
type pubsub struct {
	client          *redis.Client
	logger          logit.Logger
	serverID        uuid.UUID
	mute            sync.Mutex
	subscribers     []string
	responseHandler map[string]responseHandler
}

func NewSubPub(client *redis.Client, logger logit.Logger,
	serverID uuid.UUID, subscribers []string) PubSub {
	pubsub := &pubsub{
		client:          client,
		logger:          logger,
		serverID:        serverID,
		mute:            sync.Mutex{},
		subscribers:     subscribers,
		responseHandler: make(map[string]responseHandler),
	}

	pubsub.startPubSub()
	return pubsub

}

func (p *pubsub) RouteEvent(ctx context.Context, msg Event) {

	if handler, ok := p.responseHandler[msg.Type]; ok {
		handler(ctx, msg.Data)
	} else {
		err := fmt.Errorf("unable to find route")
		err = errors.ErrRedisPubSubUnableToGetRoute.Wrap(err, "unable to find route")
		p.logger.Error(context.Background(), "unable to find route", zap.Error(err), zap.Any("route", msg.Type))

	}
}

// send message to  servers which subscribed to the server
func (p *pubsub) SendMessage(ctx context.Context, eventMessage Event) (int64, error) {
	message, err := json.Marshal(eventMessage)
	if err != nil {
		err = errors.ErrRedisPubSubUnableToGetRoute.Wrap(err, "unable to  publish payload")
		p.logger.Error(context.Background(), "unable to publish payload", zap.Error(err), zap.Any("event", eventMessage))
		return 0, err
	}
	count, err := p.client.Publish(ctx, eventMessage.Type, message).Result()
	if err != nil {
		err = errors.ErrRedisPubSubUnableToGetRoute.Wrap(err, "unable to  publish payload")
		p.logger.Error(context.Background(), "unable to publish payload", zap.Error(err), zap.Any("event", eventMessage))
		return 0, err
	}
	return count, nil

}

// send other servers payload to the handler
func (p *pubsub) startPubSub() {
	for i := range p.subscribers {
		sub := p.client.Subscribe(context.Background(), p.subscribers[i])
		promise.ExecuteRoutine(context.WithValue(
			context.WithValue(
				context.Background(), promise.ContextKey("request-start-time"), time.Now(),
			),
			promise.ContextKey("x-request-id"),
			uuid.NewString()), promise.Routine{
			Name: "redis-handle-response-from-servers",
			Operation: func(_ context.Context, _ logit.Logger) {
				p.handleSubscription(context.Background(), sub)
			},
			NoWait: true,
		}, p.logger)
	}
}

func (p *pubsub) handleSubscription(ctx context.Context, sub *redis.PubSub) {
	var event Event
	for {

		msg, err := sub.ReceiveMessage(ctx)
		if err != nil {
			err = errors.ErrReadError.Wrap(err, "unable read message from redis database")
			p.logger.Warn(context.Background(), "unable read message from redis database",
				zap.Error(err))
			continue
		}

		if msg.Channel == string(constant.PubSubRedisKeyExpired) {
			event = Event{
				Type: string(constant.PubSubRedisKeyExpired),
				Data: []byte(msg.Payload),
			}
		} else {
			err = json.Unmarshal([]byte(msg.Payload), &event)
			if err != nil {
				err = errors.ErrRedisPubSubBadEvent.Wrap(err, "unable to unmarshal event")
				p.logger.Error(context.Background(), "unable to unmarshal event ", zap.Error(err), zap.Any("event", event))
			}
		}
		fmt.Println("event", event.Type, string(event.Data))
		p.RouteEvent(ctx, event)

	}

}

func (p *pubsub) RegisterHandler(handler responseHandler, eventType string) {
	p.responseHandler[eventType] = handler
}

func (p *pubsub) GetServerID() uuid.UUID {
	return p.serverID
}
