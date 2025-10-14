package promise

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
	"go.uber.org/zap/zaptest/observer"
)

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
	}, 5*time.Second, 50*time.Millisecond)

	require.Equal(t, 3, attempts)
}

func TestPushJobWithRetryLimit_MaxAttempts(t *testing.T) {
	logger, logs := newTestLoggerAndObserver()

	var attempts int32

	maxAttempts := int32(3)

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

func TestContextCancel(t *testing.T) {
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

// TestWorkerPoolInitialization tests different scenarios of worker pool initialization
func TestWorkerPoolInitialization(t *testing.T) {
	tests := []struct {
		name          string
		workerCount   int
		expectedState bool
	}{
		{
			name:          "Initialize with single worker",
			workerCount:   1,
			expectedState: true,
		},
		{
			name:          "Initialize with multiple workers",
			workerCount:   5,
			expectedState: true,
		},
		{
			name:          "Initialize with zero workers",
			workerCount:   0,
			expectedState: false,
		},
		{
			name:          "Initialize with negative workers",
			workerCount:   -1,
			expectedState: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset global worker pool before each test
			globalWorkerPool = nil
			initPoolOnce = sync.Once{}

			// Initialize the worker pool
			InitializeGlobalWorkerPool(tt.workerCount)

			// Verify pool state
			if tt.expectedState {
				require.NotNil(t, globalWorkerPool, "worker pool should be initialized")
				require.NotNil(t, globalWorkerPool.sem, "semaphore should be initialized")
				require.Equal(t, tt.workerCount, cap(globalWorkerPool.sem), "semaphore should have correct capacity")
			} else {
				require.Nil(t, globalWorkerPool, "worker pool should not be initialized")
			}
		})
	}
}

// TestDoubleInitialization verifies that multiple initialization calls don't reset the pool
func TestDoubleInitialization(t *testing.T) {
	// Reset global worker pool
	globalWorkerPool = nil
	initPoolOnce = sync.Once{}

	// First initialization
	InitializeGlobalWorkerPool(3)
	require.NotNil(t, globalWorkerPool)
	require.Equal(t, 3, cap(globalWorkerPool.sem))

	// Try to reinitialize with different count
	InitializeGlobalWorkerPool(10)
	require.Equal(t, 3, cap(globalWorkerPool.sem), "worker count should not change on second initialization")
}

// TestConcurrentWorkerPoolExecution tests that the worker pool correctly handles concurrent execution
func TestConcurrentWorkerPoolExecution(t *testing.T) {
	// Reset and initialize pool with 2 workers
	globalWorkerPool = nil
	initPoolOnce = sync.Once{}

	InitializeGlobalWorkerPool(2)

	var (
		activeWorkers int32
		maxWorkers    int32
		wg            sync.WaitGroup
		logger, _     = newTestLoggerAndObserver()
	)

	// Launch 5 routines that should be executed by 2 workers
	numRoutines := 5
	wg.Add(numRoutines)

	for i := 0; i < numRoutines; i++ {
		ExecuteRoutine(context.Background(), Routine{
			Name: fmt.Sprintf("concurrent-routine-%d", i),
			Operation: func(_ context.Context, _ logit.Logger) {
				defer wg.Done()
				// Track active workers
				current := atomic.AddInt32(&activeWorkers, 1)
				if current > atomic.LoadInt32(&maxWorkers) {
					atomic.StoreInt32(&maxWorkers, current)
				}
				// Simulate work
				time.Sleep(100 * time.Millisecond)
				atomic.AddInt32(&activeWorkers, -1)
			},
		}, logger)
	}

	wg.Wait()

	// Verify that we never exceeded the worker limit
	require.LessOrEqual(t, maxWorkers, int32(2), "should never exceed worker limit")
}

// TestWorkerPoolSaturation tests behavior when worker pool is at capacity
func TestWorkerPoolSaturation(t *testing.T) {
	// Reset and initialize pool with 1 worker
	globalWorkerPool = nil
	initPoolOnce = sync.Once{}

	InitializeGlobalWorkerPool(1)

	var (
		executionOrder []int
		mutex          sync.Mutex
		wg             sync.WaitGroup
		logger, _      = newTestLoggerAndObserver()
	)

	// Create a long-running task that blocks the worker
	wg.Add(3)

	blockingDone := make(chan struct{})

	// First task blocks the worker
	ExecuteRoutine(context.Background(), Routine{
		Name: "blocking-routine",
		Operation: func(_ context.Context, _ logit.Logger) {
			mutex.Lock()

			executionOrder = append(executionOrder, 1)

			mutex.Unlock()

			// Block the worker
			time.Sleep(300 * time.Millisecond)
			close(blockingDone)
			wg.Done()
		},
	}, logger)

	// Give time for the first task to start
	time.Sleep(50 * time.Millisecond)

	// Second task should queue
	ExecuteRoutine(context.Background(), Routine{
		Name: "queued-routine-1",
		Operation: func(_ context.Context, _ logit.Logger) {
			mutex.Lock()

			executionOrder = append(executionOrder, 2)

			mutex.Unlock()
			wg.Done()
		},
	}, logger)

	// Third task should also queue
	ExecuteRoutine(context.Background(), Routine{
		Name: "queued-routine-2",
		Operation: func(_ context.Context, _ logit.Logger) {
			mutex.Lock()

			executionOrder = append(executionOrder, 3)

			mutex.Unlock()
			wg.Done()
		},
	}, logger)

	// Wait for all routines to complete
	wg.Wait()

	// Verify execution order
	require.Equal(t, []int{1, 2, 3}, executionOrder, "tasks should execute in the order they were queued")
}

// TestRoutineSuccess tests successful routine execution
func TestRoutineSuccess(t *testing.T) {
	logger, logs := newTestLoggerAndObserver()

	var wg sync.WaitGroup

	wg.Add(1)

	ExecuteRoutine(context.Background(), Routine{
		Name: "success-routine",
		Operation: func(ctx context.Context, log logit.Logger) {
			defer wg.Done()

			log.Info(ctx, "operation completed successfully")
		},
	}, logger)

	wg.Wait()

	// Verify logs
	require.Equal(t, 1, logs.FilterMessage("operation completed successfully").Len())
}

// TestRoutineTimeout tests routine timeout handling
func TestRoutineTimeout(t *testing.T) {
	logger, logs := newTestLoggerAndObserver()

	var (
		cleanupCalled bool
		wg            sync.WaitGroup
	)

	wg.Add(1)

	ExecuteRoutine(context.Background(), Routine{
		Name:    "timeout-routine",
		Timeout: 50 * time.Millisecond,
		Operation: func(ctx context.Context, log logit.Logger) {
			defer wg.Done()
			// Simulate long operation
			select {
			case <-time.After(500 * time.Millisecond):
				log.Info(ctx, "this should not be logged")
			case <-ctx.Done():
				log.Info(ctx, "routine was cancelled")
			}
		},
		OnCancelled: func(ctx context.Context, log logit.Logger) {
			cleanupCalled = true

			log.Info(ctx, "cleanup after timeout")
		},
	}, logger)

	wg.Wait()
	time.Sleep(100 * time.Millisecond) // Allow cleanup to complete

	// Verify logs and cleanup
	require.Equal(t, 1, logs.FilterMessage("routine timed out").Len())
	require.True(t, cleanupCalled, "cleanup handler should have been called")
	require.Equal(t, 1, logs.FilterMessage("cleanup after timeout").Len())
}

// TestRoutinePanicRecovery tests panic recovery in routines
func TestRoutinePanicRecovery(t *testing.T) {
	logger, logs := newTestLoggerAndObserver()

	// Fire off the routine. It will panic immediately.
	ExecuteRoutine(context.Background(), Routine{
		Name: "panic-routine",
		Operation: func(_ context.Context, _ logit.Logger) {
			panic("simulated panic")
		},
	}, logger)

	require.Eventually(t, func() bool {
		return logs.FilterMessage("routine panicked").Len() == 1
	}, 100*time.Millisecond, 10*time.Millisecond, "expected exactly one 'routine panicked' log entry")

	// Now that we know the log is in, grab it and assert on the panic value.
	entry := logs.FilterMessage("routine panicked").All()[0]
	require.Equal(t, "simulated panic", entry.ContextMap()["panic"])
}

// TestContextCancellation tests context cancellation
func TestContextCancellation(t *testing.T) {
	logger, logs := newTestLoggerAndObserver()

	ctx, cancel := context.WithCancel(context.Background())

	var (
		cleanupCalled bool
		routineDone   = make(chan struct{})
	)

	ExecuteRoutine(ctx, Routine{
		Name: "cancellable-routine",
		Operation: func(ctx context.Context, log logit.Logger) {
			defer close(routineDone)

			select {
			case <-time.After(1 * time.Second):
				log.Info(ctx, "routine completed")
			case <-ctx.Done():
				log.Info(ctx, "routine was cancelled")
			}
		},
		OnCancelled: func(ctx context.Context, log logit.Logger) {
			cleanupCalled = true

			log.Info(ctx, "cleanup after cancellation")
		},
	}, logger)

	// Cancel the context after a short delay
	time.Sleep(50 * time.Millisecond)
	cancel()

	// Wait for routine to complete
	<-routineDone
	time.Sleep(50 * time.Millisecond) // Allow cleanup to complete

	// Verify cancellation was handled
	require.Equal(t, 1, logs.FilterMessage("routine context cancelled").Len())
	require.True(t, cleanupCalled, "cleanup handler should have been called")
	require.Equal(t, 1, logs.FilterMessage("cleanup after cancellation").Len())
}

// TestNoWaitRoutine tests routines with NoWait option
func TestNoWaitRoutine(t *testing.T) {
	logger, logs := newTestLoggerAndObserver()

	var executed bool

	var wg sync.WaitGroup

	wg.Add(1)

	ExecuteRoutine(context.Background(), Routine{
		Name:   "no-wait-routine",
		NoWait: true,
		Operation: func(ctx context.Context, log logit.Logger) {
			defer wg.Done()
			// Long operation
			time.Sleep(300 * time.Millisecond)

			executed = true

			log.Info(ctx, "no-wait operation completed")
		},
	}, logger)

	wg.Wait()

	// Verify the operation completed despite being longer than the default timeout
	require.True(t, executed, "routine should have executed to completion")
	require.Equal(t, 1, logs.FilterMessage("no-wait operation completed").Len())
}

// TestOnCancelledPanic tests that panics in cleanup handlers are caught
func TestOnCancelledPanic(t *testing.T) {
	logger, logs := newTestLoggerAndObserver()

	ctx, cancel := context.WithCancel(context.Background())

	var wg sync.WaitGroup

	wg.Add(1)

	ExecuteRoutine(ctx, Routine{
		Name: "cleanup-panic-routine",
		Operation: func(ctx context.Context, _ logit.Logger) {
			defer wg.Done()

			<-ctx.Done()
		},
		OnCancelled: func(_ context.Context, _ logit.Logger) {
			panic("cleanup panic")
		},
	}, logger)

	// Cancel the context after a short delay
	time.Sleep(50 * time.Millisecond)
	cancel()

	wg.Wait()
	time.Sleep(50 * time.Millisecond) // Allow cleanup to complete

	// Verify the panic in cleanup was caught
	require.Equal(t, 1, logs.FilterMessage("OnCancelled panicked").Len())
	panicLog := logs.FilterMessage("OnCancelled panicked").All()[0]
	require.Equal(t, "cleanup panic", panicLog.ContextMap()["panic"])
}

// Helper function for testing
func newTestLoggerAndObserver() (logit.Logger, *observer.ObservedLogs) {
	core, logs := observer.New(zap.InfoLevel)
	logger := logit.New(zap.New(core), logit.Options{})

	return logger, logs
}
