package promise

import (
	"context"
	"math/rand"
	"sync"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"go.uber.org/zap"
)

// Routine contains the information of a routine.
type Routine struct {
	// Name is the name of the routine.
	Name string
	// Operation is the operation to be executed.
	Operation func(ctx context.Context, log logit.Logger)
	// NoWait indicates to not add the routine to the wait group.
	NoWait bool
	// Timeout is the timeout of the routine.
	//
	// The default value is 5 minute.
	//
	// NOTE: it is ignored if NoWait is true.
	Timeout time.Duration
	// OnCancelled is the function to be executed when the routine is cancelled.
	OnCancelled func(ctx context.Context, log logit.Logger)
	// RandomDelayMax can be set to add a random delay
	// in the range of 0 to RandomDelayMax before executing the routine.
	//
	// No delay is added if RandomDelayMax is 0.
	RandomDelayMax time.Duration
}

// ExecuteRoutine executes a routine and recovers from panic.
// It also adds the routine to the wait group if NoWait is false.
// The routine is cancelled if it exceeds the timeout specified.
func ExecuteRoutine(ctx context.Context, routine Routine, log logit.Logger) {
	go GetExecutableRoutine(ctx, routine, log)()
}

// GetExecutableRoutine returns a routine that can be executed with panic safety and graceful shutdown.
func GetExecutableRoutine(c context.Context, routine Routine, log logit.Logger) func() {
	return func() {
		func(wtGroup *sync.WaitGroup) {
			log := log.Named("routine")

			ctx := context.WithValue(context.WithValue(
				context.WithValue(
					context.WithValue(
						context.Background(), ContextKey("request-start-time"), time.Now(),
					), ContextKey("x-ws-request-id"), c.Value("x-ws-request-id"),
				), ContextKey("x-user"), c.Value("x-user"),
			), ContextKey("x-request-id"), c.Value("x-request-id"))

			if !routine.NoWait {
				RoutineWaitGroup.Add(1)
			}

			defer func() {
				if r := recover(); r != nil {
					log.Error(ctx, "routine parent panicked",
						zap.String("routine-name", routine.Name),
						zap.Any("panic", r))
				}
			}()

			var timer *time.Timer

			if !routine.NoWait {
				if routine.Timeout > 0 {
					timer = time.NewTimer(routine.Timeout)
				} else {
					timer = time.NewTimer(5 * time.Minute)
				}

				defer timer.Stop()
			}

			c := make(chan int)

			go func(ctx context.Context, log logit.Logger) {
				defer func() {
					if r := recover(); r != nil {
						log.Error(ctx, "routine panicked",
							zap.String("routine-name", routine.Name),
							zap.Any("panic", r))
						c <- 1
					}
				}()

				if routine.RandomDelayMax > 0 {
					delay := time.Duration(
						rand.Int63n(int64(routine.RandomDelayMax))) //nolint:gosec // no need for secure random
					time.Sleep(delay)
					log.Info(ctx, "routine delayed",
						zap.String("routine-name", routine.Name),
						zap.Any("random-delay", delay),
						zap.Any("random-delay-max", routine.RandomDelayMax))
				}

				routine.Operation(ctx, log)
				c <- 1
			}(ctx, log)

			if !routine.NoWait {
				select {
				case <-timer.C:
					log.Error(ctx, "routine timed out", zap.String("routine-name", routine.Name))

					if routine.OnCancelled != nil {
						routine.OnCancelled(ctx, log)
					}
				case <-c:
				}
			} else {
				<-c
			}

			if !routine.NoWait {
				wtGroup.Done()
			}
		}(RoutineWaitGroup)
	}
}
