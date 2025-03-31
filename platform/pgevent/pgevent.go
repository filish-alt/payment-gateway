package pgevent

// import (
// 	"context"
// 	"fmt"

// 	"dev.azure.com/2f-capital/go-packages/logit.git"
// 	"github.com/lib/pq"
// 	"go.uber.org/zap"
// )

// // Event represents a single PostgreSQL event configuration.
// type Event struct {
// 	Name        string                  // Name of the event/channel
// 	HandlerFunc func(data string) error // Handler function to process the event
// }

// // PGEventListener handles listening and dispatching PostgreSQL events.
// type PGEventListener struct {
// 	connStr  string
// 	listener *pq.Listener
// 	events   map[string]Event // Map to store event handlers
// 	log      logit.Logger
// }

// // NewPGEventListener initializes a new PGEventListener.
// func NewPGEventListener(connStr string, log logit.Logger) (*PGEventListener, error) {
// 	listener := pq.NewListener(connStr, 10, 90, nil)
// 	if listener == nil {
// 		return nil, fmt.Errorf("unable to connect to PGEventListener")
// 	}
// 	return &PGEventListener{
// 		connStr:  connStr,
// 		events:   make(map[string]Event),
// 		listener: listener,
// 		log:      log,
// 	}, nil
// }

// // RegisterEvents registers multiple events with their handlers.
// func (pg *PGEventListener) RegisterEvents(ctx context.Context, events []Event) error {
// 	for _, event := range events {
// 		// Listen to the event name (channel)
// 		if err := pg.listener.Listen(event.Name); err != nil {
// 			return fmt.Errorf("failed to listen to channel %s: %v", event.Name, err)
// 		}
// 		// Store the event in the map
// 		pg.events[event.Name] = event
// 		pg.log.Info(ctx, "event registered succcefully", zap.String("registered event", event.Name))
// 	}
// 	return nil
// }

// // StartListening starts the listening loop for PostgreSQL events.
// func (pg *PGEventListener) StartListening(ctx context.Context) error {
// 	fmt.Println("Starting PostgreSQL event listener...")
// 	for notification := range pg.listener.Notify {
// 		if notification == nil {
// 			continue
// 		}

// 		// Retrieve event by channel name
// 		event, exists := pg.events[notification.Channel]
// 		if !exists {
// 			pg.log.Fatal(ctx, "No handler registered for channel",
// 				zap.String("notification-channel", notification.Channel))
// 			continue
// 		}

// 		// Invoke the handler
// 		if err := event.HandlerFunc(notification.Extra); err != nil {
// 			pg.log.Fatal(ctx, "Error handling event for channel",
// 				zap.Any("notification-channel", notification.Channel), zap.Error(err))
// 		}
// 	}
// 	return nil
// }
