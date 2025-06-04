package promise

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

func newTestLoggerAndObserver() (logit.Logger, *observer.ObservedLogs) {
	core, logs := observer.New(zap.InfoLevel)
	logger := logit.New(zap.New(core), logit.Options{})
	return logger, logs
}

func TestExecuteRoutine_Success(t *testing.T) {
	logger, logs := newTestLoggerAndObserver()

	var wg sync.WaitGroup
	wg.Add(1)

	ExecuteRoutine(context.Background(), Routine{
		Name: "test-routine",
		Operation: func(ctx context.Context, log logit.Logger) {
			defer wg.Done()
			log.Info(ctx, "operation completed")
		},
	}, logger)

	wg.Wait()

	require.Equal(t, 1, logs.FilterMessage("operation completed").Len())
}

func TestExecuteRoutine_PanicRecovery(t *testing.T) {
	logger, logs := newTestLoggerAndObserver()

	ExecuteRoutine(context.Background(), Routine{
		Name: "panic-routine",
		Operation: func(_ context.Context, _ logit.Logger) {
			panic("simulated panic")
		},
	}, logger)

	// Wait for goroutine to complete
	time.Sleep(100 * time.Millisecond)

	require.Equal(t, 1, logs.FilterMessage("routine panicked").Len())
}

func TestExecuteRoutine_Timeout(t *testing.T) {
	logger, logs := newTestLoggerAndObserver()

	var cleanupCalled bool

	ExecuteRoutine(context.Background(), Routine{
		Name:    "timeout-routine",
		Timeout: 50 * time.Millisecond,
		Operation: func(ctx context.Context, _ logit.Logger) {
			select {
			case <-time.After(1 * time.Second):
			case <-ctx.Done():
			}
		},
		OnCancelled: func(ctx context.Context, log logit.Logger) {
			cleanupCalled = true
			log.Info(ctx, "cleanup completed")
		},
	}, logger)

	time.Sleep(200 * time.Millisecond)

	require.True(t, cleanupCalled)
	require.Equal(t, 1, logs.FilterMessage("routine timed out").Len())
	require.Equal(t, 1, logs.FilterMessage("starting timed out cleanup").Len())  // Adjusted for new log message
	require.Equal(t, 1, logs.FilterMessage("timed out cleanup completed").Len()) // Adjusted for new log message
}

func TestPushJob_RetrySuccess(t *testing.T) {
	logger, logs := newTestLoggerAndObserver()

	var attempts int
	params := RetryParams{
		InitialInterval: 10 * time.Millisecond,
		MaxInterval:     100 * time.Millisecond,
		MaxElapsedTime:  1 * time.Second,
	}

	PushJob(context.Background(), logger, params, Job[string]{
		Name: "retry-job",
		Operation: func(_ context.Context) (string, error) {
			attempts++
			if attempts < 3 {
				return "", errors.New("transient error")
			}
			return "success", nil
		},
		OnSuccess: func(ctx context.Context, result string) error {
			logger.Info(ctx, "job succeeded", zap.String("result", result))
			return nil
		},
	})

	require.Eventually(t, func() bool {
		return logs.FilterMessage("job succeeded").Len() > 0
	}, 1*time.Second, 50*time.Millisecond)

	require.Equal(t, 3, attempts)
}

func TestPushJobWithRetryLimit_MaxAttempts(t *testing.T) {
	logger, logs := newTestLoggerAndObserver()

	var attempts int
	maxAttempts := 3

	params := RetryParams{
		InitialInterval: 10 * time.Millisecond,
		MaxInterval:     100 * time.Millisecond,
		MaxElapsedTime:  1 * time.Second,
	}

	PushJobWithRetryLimit(context.Background(), logger, params, Job[any]{
		Name: "limited-retry-job",
		Operation: func(_ context.Context) (any, error) {
			attempts++
			return nil, errors.New("permanent error")
		},
	}, maxAttempts)

	require.Eventually(t, func() bool {
		return logs.FilterMessage("job failed").Len() > 0
	}, 1*time.Second, 50*time.Millisecond)

	require.Equal(t, maxAttempts, attempts)
}

func TestContextCancellation(t *testing.T) {
	logger, logs := newTestLoggerAndObserver()

	ctx, cancel := context.WithCancel(context.Background())
	var cleanupCalled bool

	ExecuteRoutine(ctx, Routine{
		Name: "cancellation-routine",
		Operation: func(ctx context.Context, _ logit.Logger) {
			<-ctx.Done()
		},
		OnCancelled: func(ctx context.Context, log logit.Logger) {
			cleanupCalled = true
			log.Info(ctx, "context cancelled cleanup") // Generic message from new handler
		},
	}, logger)

	cancel()
	time.Sleep(100 * time.Millisecond)

	require.True(t, cleanupCalled)
	require.Equal(t, 1, logs.FilterMessage("routine context cancelled").Len())           // Original error log
	require.Equal(t, 1, logs.FilterMessage("starting context cancelled cleanup").Len())  // Log before OnCancelled
	require.Equal(t, 1, logs.FilterMessage("context cancelled cleanup completed").Len()) // Log after OnCancelled
}

func TestSetParams_Defaults(t *testing.T) {
	params := applyDefaultRetryParams(RetryParams{})

	require.Equal(t, 10*time.Second, params.InitialInterval)
	require.Equal(t, 0.1, params.RandomizationFactor)
	require.Equal(t, 5.0, params.Multiplier)
	require.Equal(t, 24*time.Hour, params.MaxInterval)
	require.Equal(t, 7*24*time.Hour, params.MaxElapsedTime)
}

func TestCleanupContext(t *testing.T) {
	logger, logs := newTestLoggerAndObserver()

	ctx := context.WithValue(context.Background(), ContextKey("request-id"), "12345")

	ExecuteRoutine(ctx, Routine{
		Name:    "cleanup-context-test",
		Timeout: 1 * time.Millisecond,
		Operation: func(_ context.Context, _ logit.Logger) {
			time.Sleep(100 * time.Millisecond)
		},
		OnCancelled: func(ctx context.Context, log logit.Logger) {
			// Verify context values are preserved
			val := ctx.Value(ContextKey("request-id"))
			log.Info(ctx, "cleanup started", zap.Any("request-id", val))

			// Verify cleanup context has new timeout
			select {
			case <-time.After(50 * time.Millisecond):
				log.Info(ctx, "cleanup finished")
			case <-ctx.Done():
				t.Error("cleanup context timed out too soon")
			}
		},
	}, logger)

	time.Sleep(200 * time.Millisecond)

	require.Equal(t, 1, logs.FilterMessage("cleanup started").Len())
	require.Equal(t, "12345", logs.FilterMessage("cleanup started").All()[0].ContextMap()["request-id"])
	require.Equal(t, 1, logs.FilterMessage("cleanup finished").Len())
}

func TestRandomDelay(t *testing.T) {
	logger, logs := newTestLoggerAndObserver()

	ExecuteRoutine(context.Background(), Routine{
		Name:           "delayed-routine",
		RandomDelayMax: 100 * time.Millisecond,
		Operation: func(ctx context.Context, log logit.Logger) {
			log.Info(ctx, "operation executed")
		},
	}, logger)

	require.Eventually(t, func() bool {
		return logs.FilterMessage("routine delayed").Len() > 0
	}, 200*time.Millisecond, 10*time.Millisecond)
}
