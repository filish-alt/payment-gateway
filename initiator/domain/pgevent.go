package domain

// import (
// 	"context"
// 	"paymentgateway/internal/constant"
// 	"paymentgateway/platform/pgevent"

// 	"dev.azure.com/2f-capital/go-packages/logit.git"
// 	"go.uber.org/zap"
// )

// func InitPgListner(connStr string, module Module, log logit.Logger) {
// 	ctx := context.Background()
// 	eventListener, err := pgevent.NewPGEventListener(
// 		connStr, log)
// 	if err != nil {
// 		log.Fatal(ctx, "error initiating pg listner", zap.Error(err))
// 	}
// 	go InitPgEvent(log, eventListener, module)
// }
// func InitPgEvent(log logit.Logger, eventListener *pgevent.PGEventListener,
// 	module Module) {
// 	ctx := context.Background()
// 	// Define the events to register
// 	events := []pgevent.Event{
// 		{
// 			Name:        string(constant.CallbackInsert),
// 			HandlerFunc: module.Callback.CallBackHandler,
// 		},
// 	}

// 	// Register all events
// 	if err := eventListener.RegisterEvents(ctx, events); err != nil {
// 		log.Fatal(ctx, "Failed to register events", zap.Error(err))
// 	}

// 	// Start listening for events
// 	if err := eventListener.StartListening(ctx); err != nil {
// 		log.Fatal(ctx, "Failed to start event listener", zap.Error(err))
// 	}

// }
