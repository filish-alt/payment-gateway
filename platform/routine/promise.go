package promise

import (
	"context"
	"crypto/rand"
	"fmt"
	"sync"
	"sync/atomic"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/cenkalti/backoff/v4"
	"go.uber.org/zap"
)

// Global worker pool instance and mutex for safe initialization
var (
	globalWorkerPool *workerPool
	initPoolOnce     sync.Once
)

type workerPool struct {
	sem chan struct{}
}

// InitializeGlobalWorkerPool creates the global worker pool (safe for concurrent calls)
func InitializeGlobalWorkerPool(maxWorkers int) {
	initPoolOnce.Do(func() {
		if maxWorkers > 0 {
			globalWorkerPool = &workerPool{
				sem: make(chan struct{}, maxWorkers),
			}
		}
	})
}

type ContextKey string

// Routine encapsulates a named, cancellable piece of work that can be run under concurrency control.
type Routine struct {
	Name           string
	Operation      func(ctx context.Context, log logit.Logger)
	NoWait         bool          // if true, do not enforce a timeout
	Timeout        time.Duration // maximum time this routine is allowed to run (if NoWait == false)
	OnCancelled    func(ctx context.Context, log logit.Logger)
	RandomDelayMax time.Duration // if >0, injects a random startup delay of up to this duration
}

// RetryParams holds parameters for exponential-backoff retries.
type RetryParams struct {
	InitialInterval     time.Duration
	RandomizationFactor float64
	Multiplier          float64
	MaxInterval         time.Duration
	MaxElapsedTime      time.Duration
}

// Job[T] is a generic type representing a unit of work that returns a T and may be retried.
type Job[T any] struct {
	Name      string
	Operation func(ctx context.Context) (T, error)       // the actual work
	OnSuccess func(ctx context.Context, result T) error  // called after a successful Operation
	OnRetry   func(ctx context.Context, err error)       // called before each retry
	OnFailure func(ctx context.Context, err error) error // called if all retries fail
}

// ExecuteRoutine runs a Routine, subject to the global worker-pool concurrency limit (if initialized).
func ExecuteRoutine(ctx context.Context, routine Routine, log logit.Logger) {
	if globalWorkerPool != nil {
		globalWorkerPool.executeRoutine(ctx, routine, log)
	} else {
		go newRoutineRunnerFunc(ctx, routine, log)()
	}
}

// executeRoutine enqueues the routine into the worker pool semaphore.
func (wp *workerPool) executeRoutine(ctx context.Context, routine Routine, log logit.Logger) {
	select {
	case wp.sem <- struct{}{}: // Acquire semaphore slot
		go func() {
			defer func() { <-wp.sem }() // Release slot when done

			newRoutineRunnerFunc(ctx, routine, log)()
		}()
	case <-ctx.Done():
		log.Error(ctx, "context cancelled before routine could start",
			zap.String("routine-name", routine.Name))
	}
}

func newRoutineRunnerFunc(parentCtx context.Context, routine Routine, log logit.Logger) func() {
	return func() {
		log = log.Named(fmt.Sprintf("routine.%s", routine.Name))

		var timeoutCh <-chan time.Time

		if !routine.NoWait {
			timeout := routine.Timeout
			if timeout <= 0 {
				timeout = 5 * time.Minute
			}

			timer := time.NewTimer(timeout)
			defer timer.Stop()

			timeoutCh = timer.C
		}

		done := make(chan struct{})
		panicCh := make(chan interface{}, 1)

		go executeOperation(parentCtx, routine, log, done, panicCh)

		select {
		case <-done:
		case p := <-panicCh:
			log.Error(parentCtx, "routine panicked",
				zap.String("routine-name", routine.Name),
				zap.Any("panic", p))
		case <-timeoutCh:
			handleRoutineTermination(parentCtx, routine, log, "timed out", context.DeadlineExceeded)
		case <-parentCtx.Done():
			err := parentCtx.Err()
			switch err {
			case context.Canceled:
				handleRoutineTermination(parentCtx, routine, log, "context cancelled", err)
			case context.DeadlineExceeded:
				handleRoutineTermination(parentCtx, routine, log, "timed out", err)
			default:
				handleRoutineTermination(parentCtx, routine, log, "context done", err)
			}
		}
	}
}

func executeOperation(
	ctx context.Context,
	routine Routine,
	log logit.Logger,
	done chan<- struct{},
	panicCh chan<- interface{},
) {
	defer func() {
		if r := recover(); r != nil {
			panicCh <- r
		}

		close(done)
	}()

	if routine.RandomDelayMax > 0 {
		b := make([]byte, 8)
		_, err := rand.Read(b)

		var delay time.Duration

		if err == nil {
			n := int64(b[0])<<56 | int64(b[1])<<48 | int64(b[2])<<40 | int64(b[3])<<32 |
				int64(b[4])<<24 | int64(b[5])<<16 | int64(b[6])<<8 | int64(b[7])
			if n < 0 {
				n = -n
			}

			delay = time.Duration(n % int64(routine.RandomDelayMax))
		} else {
			delay = 0
		}

		select {
		case <-time.After(delay):
			log.Info(ctx, "routine delayed",
				zap.String("routine-name", routine.Name),
				zap.Duration("delay", delay))
		case <-ctx.Done():
			return
		}
	}

	routine.Operation(ctx, log)
}

func handleRoutineTermination(ctx context.Context, routine Routine, log logit.Logger, reason string, err error) {
	log.Error(ctx, fmt.Sprintf("routine %s", reason),
		zap.String("routine-name", routine.Name),
		zap.Error(err))

	if routine.OnCancelled != nil {
		cleanupCtx := context.WithoutCancel(ctx)

		cleanupCtx, cancel := context.WithTimeout(cleanupCtx, 30*time.Second)
		defer cancel()

		log.Info(cleanupCtx, fmt.Sprintf("starting %s cleanup", reason),
			zap.String("routine-name", routine.Name))

		func() {
			defer func() {
				if r := recover(); r != nil {
					log.Error(cleanupCtx, "OnCancelled panicked",
						zap.String("routine-name", routine.Name),
						zap.Any("panic", r))
				}
			}()

			routine.OnCancelled(cleanupCtx, log)
		}()

		log.Info(cleanupCtx, fmt.Sprintf("%s cleanup completed", reason),
			zap.String("routine-name", routine.Name))
	}
}

func applyDefaultRetryParams(params RetryParams) RetryParams {
	if params.InitialInterval == 0 {
		params.InitialInterval = 10 * time.Second
	}

	if params.RandomizationFactor == 0 {
		params.RandomizationFactor = 0.1
	}

	if params.Multiplier == 0 {
		params.Multiplier = 5
	}

	if params.MaxInterval == 0 {
		params.MaxInterval = 24 * time.Hour
	}

	if params.MaxElapsedTime == 0 {
		params.MaxElapsedTime = 7 * 24 * time.Hour
	}

	return params
}

func PushJob[T any](ctx context.Context, log logit.Logger, params RetryParams, job Job[T]) {
	params = applyDefaultRetryParams(params)
	operation := createRetryOperation(ctx, params, job)
	ExecuteRoutine(ctx, buildJobRoutine(job, operation), log)
}

func PushJobWithRetryLimit[T any](
	ctx context.Context,
	log logit.Logger,
	params RetryParams,
	job Job[T],
	maxAttempts int32,
) {
	if maxAttempts < 1 {
		maxAttempts = 1
	}

	params = applyDefaultRetryParams(params)
	operation := createLimitedRetryOperation(ctx, params, job, maxAttempts)
	ExecuteRoutine(ctx, buildJobRoutine(job, operation), log)
}

func buildJobRoutine[T any](job Job[T], operation func(context.Context, logit.Logger)) Routine {
	return Routine{
		Name: job.Name,
		OnCancelled: func(ctx context.Context, log logit.Logger) {
			if job.OnFailure != nil {
				cleanupCtx := context.WithoutCancel(ctx)

				err := job.OnFailure(cleanupCtx, context.DeadlineExceeded)
				if err != nil {
					log.Error(cleanupCtx, "cleanup error",
						zap.String("job-name", job.Name),
						zap.Error(err))
				}
			}
		},
		Operation: operation,
	}
}

func createRetryOperation[T any](
	parentCtx context.Context,
	params RetryParams,
	job Job[T],
) func(context.Context, logit.Logger) {
	return func(ctx context.Context, log logit.Logger) {
		eb := newExponentialBackoff(params)

		ctx, cancel := context.WithTimeout(parentCtx, params.MaxElapsedTime)
		defer cancel()

		operation := func(ctx context.Context) error {
			result, err := job.Operation(ctx)
			if err != nil {
				return err
			}

			if job.OnSuccess != nil {
				return job.OnSuccess(ctx, result)
			}

			return nil
		}

		notify := func(err error, delay time.Duration) {
			if job.OnRetry != nil {
				job.OnRetry(ctx, err)
			}

			log.Warn(ctx, "retrying job",
				zap.String("job-name", job.Name),
				zap.Error(err),
				zap.Duration("delay", delay))
		}

		err := backoff.RetryNotify(
			wrapOperation(ctx, operation),
			eb,
			notify,
		)
		handleFinalJobState(ctx, log, job, err)
	}
}

func createLimitedRetryOperation[T any](
	parentCtx context.Context,
	params RetryParams,
	job Job[T],
	maxAttempts int32,
) func(context.Context, logit.Logger) {
	return func(ctx context.Context, log logit.Logger) {
		eb := newExponentialBackoff(params)

		attempt := int32(0)

		ctx, cancel := context.WithTimeout(parentCtx, params.MaxElapsedTime)
		defer cancel()

		operation := func(ctx context.Context) error {
			if atomic.LoadInt32(&attempt) >= maxAttempts {
				return backoff.Permanent(fmt.Errorf("maximum attempts reached (%d)", maxAttempts))
			}

			result, err := job.Operation(ctx)
			if err != nil {
				return err
			}

			if job.OnSuccess != nil {
				return job.OnSuccess(ctx, result)
			}

			return nil
		}

		notify := func(err error, delay time.Duration) {
			current := atomic.AddInt32(&attempt, 1)

			if job.OnRetry != nil {
				job.OnRetry(ctx, err)
			}

			log.Warn(ctx, "retrying job",
				zap.String("job-name", job.Name),
				zap.Error(err),
				zap.Duration("delay", delay),
				zap.Int32("attempt", current),
				zap.Int32("max_attempts", maxAttempts))
		}

		limitedOp := func() error {
			if attempt >= maxAttempts {
				return backoff.Permanent(fmt.Errorf("maximum attempts reached (%d)", maxAttempts))
			}

			if err := ctx.Err(); err != nil {
				return backoff.Permanent(err)
			}

			return operation(ctx)
		}

		err := backoff.RetryNotify(limitedOp, eb, notify)
		handleFinalJobState(ctx, log, job, err)
	}
}

func newExponentialBackoff(params RetryParams) *backoff.ExponentialBackOff {
	eb := backoff.NewExponentialBackOff()
	eb.InitialInterval = params.InitialInterval
	eb.RandomizationFactor = params.RandomizationFactor
	eb.Multiplier = params.Multiplier
	eb.MaxInterval = params.MaxInterval
	eb.MaxElapsedTime = params.MaxElapsedTime
	eb.Reset()

	return eb
}

func wrapOperation(
	ctx context.Context,
	operation func(context.Context) error,
) func() error {
	return func() error {
		if err := ctx.Err(); err != nil {
			return backoff.Permanent(err)
		}

		return operation(ctx)
	}
}

func handleFinalJobState[T any](ctx context.Context, log logit.Logger, job Job[T], err error) {
	if err != nil {
		log.Error(ctx, "job failed",
			zap.String("job-name", job.Name),
			zap.Error(err))

		if job.OnFailure != nil {
			cleanupCtx := context.WithoutCancel(ctx)
			if err := job.OnFailure(cleanupCtx, err); err != nil {
				log.Error(cleanupCtx, "failure handler error",
					zap.String("job-name", job.Name),
					zap.Error(err))
			}
		}
	} else {
		log.Info(ctx, "job succeeded",
			zap.String("job-name", job.Name))
	}
}
